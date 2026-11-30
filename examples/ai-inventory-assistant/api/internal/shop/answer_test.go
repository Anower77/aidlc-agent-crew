package shop

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"ai-inventory-assistant/api/internal/ai"
	"ai-inventory-assistant/api/internal/db/gen"
)

func TestStockAnswersOn29Nov(t *testing.T) {
	svc := seededShop(t, fixed("goods_on_hand", ""), date29())
	ctx := context.Background()

	onHand, err := svc.Answer(ctx, "goods on hand", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(onHand.Parts) != 2 || onHand.Parts[1].Title != "On hand" || len(onHand.Parts[1].Rows) != 7 {
		t.Fatalf("on hand %#v", onHand.Parts)
	}
	if onHand.Parts[1].Rows[0].Label != "Rice" || onHand.Parts[1].Rows[0].Detail != "min 10" || onHand.Parts[1].Rows[0].Value != "40" {
		t.Fatalf("rice %#v", onHand.Parts[1].Rows[0])
	}
	if onHand.Parts[1].Rows[3].Label != "Biscuits" || onHand.Parts[1].Rows[3].Value != "0" {
		t.Fatalf("biscuits %#v", onHand.Parts[1].Rows[3])
	}
	if len(onHand.ProductIDs) != 7 || onHand.Reply == "" {
		t.Fatalf("ids %v reply %q", onHand.ProductIDs, onHand.Reply)
	}

	svc.choose = fixed(ToolReceived, "")
	received, err := svc.Answer(ctx, "received", nil)
	if err != nil {
		t.Fatal(err)
	}
	if received.Parts[0].Title != "Goods received" || received.Parts[0].Rows[0].Label != "Rice · 2 Nov" || received.Parts[0].Rows[0].Value != "60" {
		t.Fatalf("received %#v", received.Parts[0].Rows[0])
	}
	if len(received.ProductIDs) != 7 {
		t.Fatalf("received ids %v", received.ProductIDs)
	}

	svc.choose = fixed(ToolSold, "")
	sold, err := svc.Answer(ctx, "sold", nil)
	if err != nil {
		t.Fatal(err)
	}
	if sold.Parts[0].Text != "From 23–29 Nov." || sold.Parts[1].Title != "Goods sold" || len(sold.Parts[1].Rows) != len(saleSeeds) {
		t.Fatalf("sold text %q rows %d", sold.Parts[0].Text, len(sold.Parts[1].Rows))
	}
	last := sold.Parts[1].Rows[len(sold.Parts[1].Rows)-1]
	if last.Label != "Biscuits · 29 Nov" || last.Value != "3" {
		t.Fatalf("last sale %#v", last)
	}

	svc.choose = fixed(ToolOutOfStock, "")
	stock, err := svc.Answer(ctx, "out", nil)
	if err != nil {
		t.Fatal(err)
	}
	if stock.Parts[0].Text != "Biscuits has none left." || len(stock.ProductIDs) != 1 {
		t.Fatalf("out %#v", stock)
	}

	svc.choose = fixed(ToolRunningLow, "")
	low, err := svc.Answer(ctx, "low", nil)
	if err != nil {
		t.Fatal(err)
	}
	if low.Parts[0].Text != "Cooking oil has 4 left. Sugar has 6 left." {
		t.Fatalf("low %q", low.Parts[0].Text)
	}
	if strings.Contains(low.Parts[0].Text, "Biscuits") {
		t.Fatal("zero stock listed as running low")
	}

	svc.choose = fixed(ToolRunOut, "")
	runOut, err := svc.Answer(ctx, "run out", nil)
	if err != nil {
		t.Fatal(err)
	}
	if runOut.Parts[0].Text != "Sugar might run out in about 2 days. This is an estimate from past sales." {
		t.Fatalf("run out %q", runOut.Parts[0].Text)
	}

	svc.choose = fixed(ToolTopSellers, "")
	top, err := svc.Answer(ctx, "top", nil)
	if err != nil {
		t.Fatal(err)
	}
	wantTop := []string{"1. Sugar", "2. Rice", "3. Lentils", "4. Salt", "5. Cooking oil"}
	wantSold := []string{"21 sold", "14 sold", "10 sold", "8 sold", "7 sold"}
	if len(top.Parts) != 2 || len(top.Parts[1].Rows) != 5 {
		t.Fatalf("top %#v", top.Parts)
	}
	for i, row := range top.Parts[1].Rows {
		if row.Label != wantTop[i] || row.Value != wantSold[i] {
			t.Fatalf("rank %d %#v", i, row)
		}
	}

	svc.choose = fixed(ToolReorder, "")
	reorder, err := svc.Answer(ctx, "reorder", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(reorder.Parts[0].Rows) != 3 {
		t.Fatalf("reorder %#v", reorder.Parts[0].Rows)
	}
	if reorder.Parts[0].Rows[0].Label != "1. Biscuits" || reorder.Parts[0].Rows[0].Value != "None left" {
		t.Fatalf("first %#v", reorder.Parts[0].Rows[0])
	}
	if reorder.Parts[0].Rows[1].Label != "2. Sugar" || reorder.Parts[0].Rows[1].Value != "About 2 days" {
		t.Fatalf("second %#v", reorder.Parts[0].Rows[1])
	}
	if reorder.Parts[0].Rows[2].Label != "3. Cooking oil" || reorder.Parts[0].Rows[2].Value != "4 left" {
		t.Fatalf("third %#v", reorder.Parts[0].Rows[2])
	}
	if reorder.Parts[1].Text != "Sugar is an estimate from past sales." {
		t.Fatalf("estimate %q", reorder.Parts[1].Text)
	}

	products := listProducts(t, svc)
	svc.choose = fixed(ToolUnitsLeft, "Cooking Oil")
	left, err := svc.Answer(ctx, "left", nil)
	if err != nil {
		t.Fatal(err)
	}
	if left.Parts[0].Text != "Cooking oil has 4 units left." || len(left.ProductIDs) != 1 || left.ProductIDs[0] != products["Cooking oil"] {
		t.Fatalf("left %#v", left)
	}

	svc.choose = fixed(ToolUnitsLeft, "Milk powder")
	missing, err := svc.Answer(ctx, "milk", nil)
	if err != nil {
		t.Fatal(err)
	}
	if missing.Parts[0].Text != "Milk powder is not in the shop." || len(missing.ProductIDs) != 0 {
		t.Fatalf("missing %#v", missing)
	}

	svc.choose = fixed(ToolUnitsLeft, " ")
	noName, err := svc.Answer(ctx, "units", nil)
	if err != nil {
		t.Fatal(err)
	}
	if noName.Parts[0].Text != askStock {
		t.Fatalf("blank name %q", noName.Parts[0].Text)
	}

	svc.choose = fixed(ToolFollowUp, "")
	none, err := svc.Answer(ctx, "those", nil)
	if err != nil {
		t.Fatal(err)
	}
	if none.Parts[0].Text != askWhich || len(none.ProductIDs) != 0 {
		t.Fatalf("follow none %#v", none)
	}
	follow, err := svc.Answer(ctx, "those", []int64{products["Sugar"], products["Rice"], 999})
	if err != nil {
		t.Fatal(err)
	}
	if len(follow.Parts[0].Rows) != 2 || follow.Parts[0].Rows[0].Value != "6 left" || follow.Parts[0].Rows[1].Value != "40 left" {
		t.Fatalf("follow %#v", follow.Parts[0].Rows)
	}
	if len(follow.ProductIDs) != 2 || follow.ProductIDs[0] != products["Sugar"] || follow.ProductIDs[1] != products["Rice"] {
		t.Fatalf("follow ids %v", follow.ProductIDs)
	}

	svc.choose = fixed("not_a_tool", "")
	unknown, err := svc.Answer(ctx, "weather", nil)
	if err != nil {
		t.Fatal(err)
	}
	if unknown.Parts[0].Text != askStock || len(unknown.ProductIDs) != 0 {
		t.Fatalf("unknown %#v", unknown)
	}
}

func TestFollowUpWithoutIDsDoesNotQuery(t *testing.T) {
	svc := &Service{
		db:     nil,
		now:    func() time.Time { return date29() },
		choose: fixed(ToolFollowUp, ""),
	}
	resp, err := svc.Answer(context.Background(), "those", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Parts[0].Text != askWhich {
		t.Fatalf("text %q", resp.Parts[0].Text)
	}
}

func TestProviderErrorMapping(t *testing.T) {
	err := providerCallError(&ai.Error{
		Status:  http.StatusServiceUnavailable,
		Code:    "AI_PROVIDER_TIMEOUT",
		Message: "OpenRouter did not answer within 15 seconds",
		Details: []string{},
	})
	var call *CallError
	if !errors.As(err, &call) {
		t.Fatal(err)
	}
	if call.Status != http.StatusServiceUnavailable || call.Code != "AI_PROVIDER_TIMEOUT" {
		t.Fatalf("%+v", call)
	}
	if call.Message != "OpenRouter did not answer within 15 seconds" {
		t.Fatalf("message %q", call.Message)
	}
}

func seededShop(t *testing.T, choose Chooser, now time.Time) *Service {
	t.Helper()
	sqlDB := openTestDB(t)
	if err := Seed(context.Background(), sqlDB); err != nil {
		t.Fatal(err)
	}
	svc := New(sqlDB, choose)
	svc.now = func() time.Time { return now }
	return svc
}

func fixed(name, product string) Chooser {
	return func(context.Context, string) (ToolCall, error) {
		return ToolCall{Name: name, ProductName: product}, nil
	}
}

func date29() time.Time {
	return time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)
}

func listProducts(t *testing.T, svc *Service) map[string]int64 {
	t.Helper()
	products, err := gen.New(svc.db).ListProducts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]int64, len(products))
	for _, product := range products {
		out[product.Name] = product.ID
	}
	return out
}
