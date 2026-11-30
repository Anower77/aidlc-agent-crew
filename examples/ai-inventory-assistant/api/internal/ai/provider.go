package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"ai-inventory-assistant/api/internal/config"
)

const (
	attemptTimeout = 15 * time.Second
	maxAttempts    = 2
	maxBodyBytes   = 1 << 20
)

type client struct {
	cfg     config.Config
	log     logger
	http    *http.Client
	timeout time.Duration
}

type logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout: attemptTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func (c *client) choose(ctx context.Context, question string) (ToolChoice, error) {
	var last error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		choice, err := c.once(ctx, question)
		if err == nil {
			if c.log != nil && choice.Name != "" {
				c.log.Info("tool chosen", "tool", choice.Name)
			}
			return choice, nil
		}
		last = err
		var providerErr *Error
		if !errors.As(err, &providerErr) || !providerErr.retry {
			return ToolChoice{}, err
		}
	}
	return ToolChoice{}, last
}

func (c *client) once(ctx context.Context, question string) (ToolChoice, error) {
	url, contractErr := c.endpoint()
	if contractErr != nil {
		return ToolChoice{}, contractErr
	}
	body, err := json.Marshal(chatRequest{
		Model: c.cfg.OpenRouterModel,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: question},
		},
		Tools:      stockTools(),
		ToolChoice: "auto",
	})
	if err != nil {
		return ToolChoice{}, errProvider(false)
	}

	timeout := c.timeout
	if timeout <= 0 {
		timeout = attemptTimeout
	}
	attemptCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(attemptCtx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return ToolChoice{}, errProvider(false)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.OpenRouterAPIKey)

	httpClient := c.http
	if httpClient == nil {
		httpClient = newHTTPClient()
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		if isTimeout(err) || isTimeout(attemptCtx.Err()) {
			return ToolChoice{}, errTimeout()
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return ToolChoice{}, errProvider(false)
		}
		return ToolChoice{}, errProvider(true)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil && c.log != nil {
			c.log.Error("response close", "error", err.Error())
		}
	}()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		if isTimeout(err) || isTimeout(attemptCtx.Err()) {
			return ToolChoice{}, errTimeout()
		}
		return ToolChoice{}, errProvider(true)
	}
	if resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusGatewayTimeout {
		return ToolChoice{}, errTimeout()
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			return ToolChoice{}, errProvider(true)
		}
		return ToolChoice{}, errProvider(false)
	}
	return interpret(payload)
}

func (c *client) endpoint() (string, *Error) {
	base := strings.TrimRight(strings.TrimSpace(c.cfg.OpenRouterBaseURL), "/")
	if base == "" || strings.TrimSpace(c.cfg.OpenRouterModel) == "" || strings.TrimSpace(c.cfg.OpenRouterAPIKey) == "" {
		return "", errProvider(false)
	}
	if strings.ContainsAny(c.cfg.OpenRouterAPIKey, "\r\n") {
		return "", errProvider(false)
	}
	return base + "/chat/completions", nil
}

func interpret(payload []byte) (ToolChoice, error) {
	var decoded chatResponse
	if err := json.Unmarshal(payload, &decoded); err != nil || len(decoded.Choices) == 0 {
		return ToolChoice{}, errProvider(false)
	}
	calls := decoded.Choices[0].Message.ToolCalls
	if len(calls) != 1 {
		return ToolChoice{}, nil
	}
	name := calls[0].Function.Name
	if !knownTool(name) {
		return ToolChoice{}, nil
	}
	if name != toolUnitsLeft {
		return ToolChoice{Name: name}, nil
	}
	product, ok := productName(calls[0].Function.Arguments)
	if !ok {
		return ToolChoice{}, nil
	}
	return ToolChoice{Name: toolUnitsLeft, ProductName: product}, nil
}

func productName(raw json.RawMessage) (string, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return "", false
	}
	if raw[0] == '"' {
		var encoded string
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return "", false
		}
		raw = bytes.TrimSpace([]byte(encoded))
		if len(raw) == 0 {
			return "", false
		}
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return "", false
	}
	name, ok := obj[argProductName].(string)
	if !ok {
		return "", false
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	return name, true
}

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

type chatRequest struct {
	Model      string        `json:"model"`
	Messages   []chatMessage `json:"messages"`
	Tools      []toolSpec    `json:"tools"`
	ToolChoice string        `json:"tool_choice"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			ToolCalls []struct {
				Function struct {
					Name      string          `json:"name"`
					Arguments json.RawMessage `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
}
