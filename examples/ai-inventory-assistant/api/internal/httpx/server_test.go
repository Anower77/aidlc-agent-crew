package httpx

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ai-inventory-assistant/api/internal/logging"

	"github.com/labstack/echo/v5"
)

func testEcho(t *testing.T) *echo.Echo {
	t.Helper()
	e, err := New(logging.New(), []string{"http://localhost:3000"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func decodeError(t *testing.T, body io.Reader) errorDetail {
	t.Helper()
	var got errorBody
	if err := json.NewDecoder(body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Error.Details == nil {
		t.Fatal("details is null")
	}
	return got.Error
}

func TestHealth(t *testing.T) {
	e := testEcho(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "ok" {
		t.Fatalf("body %#v", got)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatalf("cors %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing request id")
	}
}

func TestHealthNotFound(t *testing.T) {
	e := testEcho(t)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	got := decodeError(t, rec.Body)
	if got.Code != codeNotFound || got.Message != "not found" {
		t.Fatalf("error %#v", got)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	e := testEcho(t)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/health", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	got := decodeError(t, rec.Body)
	if got.Code != codeMethod {
		t.Fatalf("code %s", got.Code)
	}
}

func TestBodyTooLarge(t *testing.T) {
	e := testEcho(t)
	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	req.ContentLength = maxBodyBytes + 1
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	got := decodeError(t, rec.Body)
	if got.Code != codeValidation || got.Message != "request body is too large" {
		t.Fatalf("error %#v", got)
	}
}

func TestPanicIsInternalError(t *testing.T) {
	e := testEcho(t)
	e.GET("/panic", func(c *echo.Context) error {
		panic("boom")
	})
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	got := decodeError(t, rec.Body)
	if got.Code != codeInternal || got.Message != "internal error" {
		t.Fatalf("error %#v", got)
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("body leaked panic: %s", rec.Body.String())
	}
}

func TestConcurrentHealth(t *testing.T) {
	e := testEcho(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
			if rec.Code != http.StatusOK {
				t.Errorf("status %d", rec.Code)
			}
		}()
	}
	wg.Wait()
}

func TestServeShutdown(t *testing.T) {
	e := testEcho(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	addrCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		errCh <- serve(ctx, e, "127.0.0.1:0", logging.New(), func(addr net.Addr) {
			addrCh <- addr.String()
		})
	}()

	var addr string
	select {
	case addr = <-addrCh:
	case err := <-errCh:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not listen")
	}

	resp, err := http.Get("http://" + addr + "/health")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d body %s", resp.StatusCode, body)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown hung")
	}

	client := &http.Client{Timeout: time.Second}
	if _, err := client.Get("http://" + addr + "/health"); err == nil {
		t.Fatal("expected closed server")
	}
}
