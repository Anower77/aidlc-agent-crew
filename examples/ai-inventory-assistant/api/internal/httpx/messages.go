package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"ai-inventory-assistant/api/internal/shop"

	"github.com/labstack/echo/v5"
)

const codeTimeout = "AI_PROVIDER_TIMEOUT"

// Messages handles POST /v1/messages.
func Messages(svc *shop.Service) echo.HandlerFunc {
	return func(c *echo.Context) error {
		text, prior, err := readMessage(c)
		if err != nil {
			return err
		}
		resp, err := svc.Answer(c.Request().Context(), text, prior)
		if err != nil {
			var callErr *shop.CallError
			if errors.As(err, &callErr) {
				return &statusError{
					status:  callErr.Status,
					code:    callErr.Code,
					message: callErr.Message,
					details: callErr.Details,
				}
			}
			return err
		}
		return c.JSON(http.StatusOK, resp)
	}
}

func readMessage(c *echo.Context) (string, []int64, error) {
	media := c.Request().Header.Get(echo.HeaderContentType)
	if !strings.Contains(strings.ToLower(media), "application/json") {
		return "", nil, validation("content type must be application/json")
	}
	dec := json.NewDecoder(c.Request().Body)
	dec.DisallowUnknownFields()
	var body struct {
		Text  *string         `json:"text"`
		Prior json.RawMessage `json:"prior_product_ids"`
	}
	if err := dec.Decode(&body); err != nil {
		return "", nil, validation("request breaks the contract")
	}
	var extra struct{}
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return "", nil, validation("request breaks the contract")
	}
	if body.Text == nil {
		return "", nil, validation("text is required")
	}
	text := strings.TrimSpace(*body.Text)
	if text == "" {
		return "", nil, validation("text is required")
	}
	if utf8.RuneCountInString(text) > 500 {
		return "", nil, validation("text must be 1 to 500 characters")
	}
	prior, err := parsePrior(body.Prior)
	if err != nil {
		return "", nil, validation("prior_product_ids must be an array of integers")
	}
	return text, prior, nil
}

func parsePrior(raw json.RawMessage) ([]int64, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return []int64{}, nil
	}
	if string(bytes.TrimSpace(raw)) == "null" {
		return nil, errors.New("null")
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(items))
	for _, item := range items {
		id, err := parseID(item)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func parseID(raw json.RawMessage) (int64, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var number json.Number
	if err := dec.Decode(&number); err != nil {
		return 0, err
	}
	var extra struct{}
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return 0, errors.New("trailing")
	}
	token := number.String()
	if token == "" || strings.ContainsAny(token, ".eE") {
		return 0, errors.New("not an integer")
	}
	return number.Int64()
}

func validation(message string) error {
	return &statusError{status: http.StatusBadRequest, code: codeValidation, message: message}
}
