package httpx

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ai-inventory-assistant/api/internal/db"
	"ai-inventory-assistant/api/internal/logging"
	"ai-inventory-assistant/api/internal/shop"

	"github.com/labstack/echo/v5"
)

func TestPostMessageSuccess(t *testing.T) {
	e := messageEcho(t, shop.ToolOutOfStock, "")
	rec := postMessage(e, `{"text":" Which products are out of stock? ","prior_product_ids":[]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Reply      string  `json:"reply"`
		ProductIDs []int64 `json:"product_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Reply, "Biscuits has none left.") || len(got.ProductIDs) != 1 {
		t.Fatalf("body %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"product_ids":null`) {
		t.Fatalf("null ids %s", rec.Body.String())
	}
}

func TestPostMessageValidation(t *testing.T) {
	e := messageEcho(t, shop.ToolOutOfStock, "")
	cases := []string{
		`{}`,
		`{"text":"   "}`,
		`{"text":"hi","prior_product_ids":"no"}`,
		`{"text":"hi","extra":1}`,
		`{"text":"` + strings.Repeat("a", 501) + `"}`,
	}
	for _, body := range cases {
		rec := postMessage(e, body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		got := decodeError(t, rec.Body)
		if got.Code != codeValidation {
			t.Fatalf("code %s body %s", got.Code, rec.Body.String())
		}
	}
}

func TestPostMessageUnknownTool(t *testing.T) {
	e := messageEcho(t, "nope", "")
	rec := postMessage(e, `{"text":"What is the weather?"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Ask a stock question about this shop.") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestPostMessageProviderTimeout(t *testing.T) {
	sqlDB := openShopDB(t)
	svc := shop.New(sqlDB, func(context.Context, string) (shop.ToolCall, error) {
		return shop.ToolCall{}, &shop.CallError{
			Status:  http.StatusServiceUnavailable,
			Code:    codeTimeout,
			Message: "the model provider timed out",
			Details: []string{},
		}
	})
	e := testEcho(t)
	e.POST("/v1/messages", Messages(svc))
	rec := postMessage(e, `{"text":"Which products are out of stock?"}`)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	got := decodeError(t, rec.Body)
	if got.Code != codeTimeout {
		t.Fatalf("error %#v body %s", got, rec.Body.String())
	}
}

func TestPostMessageHidesInternalError(t *testing.T) {
	sqlDB := openShopDB(t)
	svc := shop.New(sqlDB, func(context.Context, string) (shop.ToolCall, error) {
		return shop.ToolCall{}, &hiddenError{text: "bearer secret-value"}
	})
	e := testEcho(t)
	e.POST("/v1/messages", Messages(svc))
	rec := postMessage(e, `{"text":"stock"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "secret-value") {
		t.Fatalf("body leaked %s", rec.Body.String())
	}
	got := decodeError(t, rec.Body)
	if got.Code != codeInternal {
		t.Fatalf("code %s", got.Code)
	}
}

type hiddenError struct{ text string }

func (e *hiddenError) Error() string { return e.text }

func messageEcho(t *testing.T, tool, product string) *echo.Echo {
	t.Helper()
	sqlDB := openShopDB(t)
	if err := shop.Seed(context.Background(), sqlDB); err != nil {
		t.Fatal(err)
	}
	svc := shop.New(sqlDB, func(context.Context, string) (shop.ToolCall, error) {
		return shop.ToolCall{Name: tool, ProductName: product}, nil
	})
	e, err := New(logging.New(), []string{"http://localhost:3000"}, Messages(svc))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func postMessage(e *echo.Echo, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func openShopDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := "file:" + filepath.Join(t.TempDir(), "shop.db")
	t.Setenv("DATABASE_URL", dsn)
	sqlDB, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatal(err)
	}
	return sqlDB
}
