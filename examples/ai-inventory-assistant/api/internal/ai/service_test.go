package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ai-inventory-assistant/api/internal/config"
)

func testConfig(base, key string) config.Config {
	return config.Config{
		OpenRouterAPIKey:  key,
		OpenRouterModel:   "openrouter/free",
		OpenRouterBaseURL: base,
	}
}

func toolBody(name string, arguments any) []byte {
	payload := map[string]any{
		"choices": []any{
			map[string]any{
				"message": map[string]any{
					"tool_calls": []any{
						map[string]any{
							"function": map[string]any{
								"name":      name,
								"arguments": arguments,
							},
						},
					},
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return body
}

func writeJSON(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func TestChooseEachTool(t *testing.T) {
	cases := []struct {
		name    string
		args    any
		product string
	}{
		{name: toolGoodsOnHand},
		{name: toolGoodsReceived},
		{name: toolGoodsSold},
		{name: toolOutOfStock},
		{name: toolRunningLow},
		{name: toolRunOutInThreeDays},
		{name: toolTopSellers},
		{name: toolReorder},
		{name: toolFollowUp, args: map[string]any{argProductName: "ignored"}},
		{name: toolUnitsLeft, args: `{"product_name":" Sugar "}`, product: "Sugar"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := tc.args
			if args == nil {
				args = map[string]any{}
			}
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				writeJSON(w, toolBody(tc.name, args))
			}))
			t.Cleanup(srv.Close)

			choice, err := newClient(testConfig(srv.URL, "test-key"), nil).choose(context.Background(), "Which products are running low?")
			if err != nil {
				t.Fatal(err)
			}
			if choice.Name != tc.name || choice.ProductName != tc.product {
				t.Fatalf("choice %#v", choice)
			}
			if hits.Load() != 1 {
				t.Fatalf("hits %d", hits.Load())
			}
		})
	}
}

func TestChooseUnitsLeftObjectArgument(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, toolBody(toolUnitsLeft, map[string]string{argProductName: " Cooking oil "}))
	}))
	t.Cleanup(srv.Close)

	choice, err := newClient(testConfig(srv.URL, "test-key"), nil).choose(context.Background(), "how many are left")
	if err != nil {
		t.Fatal(err)
	}
	if choice.Name != toolUnitsLeft || choice.ProductName != "Cooking oil" {
		t.Fatalf("choice %#v", choice)
	}
}

func TestChooseNoTool(t *testing.T) {
	cases := []struct {
		name string
		body []byte
	}{
		{name: "prose", body: []byte(`{"choices":[{"message":{"content":"Six units"}}]}`)},
		{name: "unknown", body: toolBody("select_shop", map[string]any{"sql": "SELECT 1"})},
		{name: "two calls", body: []byte(`{"choices":[{"message":{"tool_calls":[{"function":{"name":"reorder","arguments":"{}"}},{"function":{"name":"follow_up","arguments":"{}"}}]}}]}`)},
		{name: "missing product", body: toolBody(toolUnitsLeft, map[string]any{})},
		{name: "blank product", body: toolBody(toolUnitsLeft, map[string]any{argProductName: "  "})},
		{name: "product not a string", body: toolBody(toolUnitsLeft, map[string]any{argProductName: 6})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				writeJSON(w, tc.body)
			}))
			t.Cleanup(srv.Close)

			choice, err := newClient(testConfig(srv.URL, "test-key"), nil).choose(context.Background(), "hello")
			if err != nil {
				t.Fatal(err)
			}
			if choice.Name != "" || choice.ProductName != "" {
				t.Fatalf("choice %#v", choice)
			}
			if hits.Load() != 1 {
				t.Fatalf("hits %d", hits.Load())
			}
		})
	}
}

func TestChooseTimeoutRetriesOnce(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		timer := time.NewTimer(300 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-r.Context().Done():
		case <-timer.C:
			w.WriteHeader(http.StatusGatewayTimeout)
		}
	}))
	t.Cleanup(srv.Close)

	c := newClient(testConfig(srv.URL, "test-key"), nil)
	c.timeout = 100 * time.Millisecond
	c.http.Timeout = 100 * time.Millisecond
	_, err := c.choose(context.Background(), "Which products are running low?")
	var providerErr *Error
	if !errors.As(err, &providerErr) {
		t.Fatal("expected provider error")
	}
	if providerErr.Code != CodeProviderTimeout || providerErr.Status != http.StatusServiceUnavailable {
		t.Fatalf("status %d code %s", providerErr.Status, providerErr.Code)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestChooseRetriesThenSucceeds(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		writeJSON(w, toolBody(toolOutOfStock, map[string]any{}))
	}))
	t.Cleanup(srv.Close)

	choice, err := newClient(testConfig(srv.URL, "test-key"), nil).choose(context.Background(), "what is out of stock")
	if err != nil {
		t.Fatal(err)
	}
	if choice.Name != toolOutOfStock || choice.ProductName != "" {
		t.Fatalf("choice %#v", choice)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestChooseProviderError(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)

	_, err := newClient(testConfig(srv.URL, "test-key"), nil).choose(context.Background(), "what is on hand")
	var providerErr *Error
	if !errors.As(err, &providerErr) {
		t.Fatal("expected provider error")
	}
	if providerErr.Code != CodeProviderError || providerErr.Status != http.StatusBadGateway {
		t.Fatalf("status %d code %s", providerErr.Status, providerErr.Code)
	}
	if len(providerErr.Details) != 0 {
		t.Fatalf("details %#v", providerErr.Details)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestChooseDoesNotRetryRejectedRequest(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := newClient(testConfig(srv.URL, "test-key"), nil).choose(context.Background(), "what is on hand")
	var providerErr *Error
	if !errors.As(err, &providerErr) || providerErr.Code != CodeProviderError {
		t.Fatal("expected provider error")
	}
	if hits.Load() != 1 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestChooseRejectsBrokenKeyWithoutCalling(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(srv.Close)

	_, err := newClient(testConfig(srv.URL, "bad\nkey"), nil).choose(context.Background(), "what is on hand")
	var providerErr *Error
	if !errors.As(err, &providerErr) || providerErr.Code != CodeProviderError || providerErr.Status != http.StatusBadGateway {
		t.Fatal("expected provider error")
	}
	if hits.Load() != 0 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestChooseRequestShape(t *testing.T) {
	const key = "test-key"
	const question = "Which products are running low?"
	var body []byte
	var auth string
	var path string
	var method string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		path = r.URL.Path
		auth = r.Header.Get("Authorization")
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body")
		}
		writeJSON(w, toolBody(toolRunningLow, map[string]any{}))
	}))
	t.Cleanup(srv.Close)

	choice, err := newClient(testConfig(srv.URL, key), nil).choose(context.Background(), question)
	if err != nil {
		t.Fatal(err)
	}
	if choice.Name != toolRunningLow {
		t.Fatalf("choice %#v", choice)
	}
	if method != http.MethodPost || path != "/chat/completions" {
		t.Fatalf("request %s %s", method, path)
	}
	if auth != "Bearer "+key {
		t.Fatal("authorization header")
	}
	if strings.Contains(string(body), key) {
		t.Fatal("request body contains the key")
	}

	var sent struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		Tools []struct {
			Type     string `json:"type"`
			Function struct {
				Name        string `json:"name"`
				Description string `json:"description"`
			} `json:"function"`
		} `json:"tools"`
		ToolChoice string `json:"tool_choice"`
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Model != "openrouter/free" || sent.ToolChoice != "auto" {
		t.Fatalf("model %q tool_choice %q", sent.Model, sent.ToolChoice)
	}
	if len(sent.Messages) != 2 || sent.Messages[0].Role != "system" || sent.Messages[0].Content != systemPrompt || sent.Messages[1].Role != "user" || sent.Messages[1].Content != question {
		t.Fatal("messages")
	}
	tools := stockTools()
	if len(sent.Tools) != len(tools) {
		t.Fatalf("tools %d", len(sent.Tools))
	}
	for i, tool := range tools {
		if sent.Tools[i].Type != "function" || sent.Tools[i].Function.Name != tool.Function.Name || sent.Tools[i].Function.Description != tool.Function.Description {
			t.Fatalf("tool %d %#v", i, sent.Tools[i])
		}
	}
	text := string(body)
	for _, forbidden := range []string{"quantity_on_hand", "prior_product_ids", "select_shop", "Rice", "CREATE TABLE"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("request contains %s", forbidden)
		}
	}
}

func TestChooseToolLoadsConfig(t *testing.T) {
	const key = "test-key"
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		writeJSON(w, toolBody(toolGoodsSold, map[string]any{}))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("DATABASE_URL", "file:test.db")
	t.Setenv("CORS_ORIGINS", "http://localhost:3000")
	t.Setenv("OPENROUTER_API_KEY", key)
	t.Setenv("OPENROUTER_MODEL", "openrouter/free")
	t.Setenv("OPENROUTER_BASE_URL", srv.URL)

	choice, err := ChooseTool(context.Background(), "what goods were sold")
	if err != nil {
		t.Fatal(err)
	}
	if choice.Name != toolGoodsSold || choice.ProductName != "" {
		t.Fatalf("choice %#v", choice)
	}
	if auth != "Bearer "+key {
		t.Fatal("authorization header")
	}
}
