package shop

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"ai-inventory-assistant/api/internal/db/gen"
)

const (
	askStock = "Ask a stock question about this shop."
	askWhich = "Which products do you mean?"
)

// Response is the POST /v1/messages success body.
type Response struct {
	Reply      string  `json:"reply"`
	ProductIDs []int64 `json:"product_ids"`
	Parts      []Part  `json:"parts"`
}

// Part is one block of the answer. Text and lines use different JSON fields.
type Part struct {
	Type  string
	Text  string
	Title string
	Rows  []Row
}

// Row is one line in a lines part. Detail is only used for On hand.
type Row struct {
	Label  string
	Value  string
	Detail string
}

// MarshalJSON writes the contract shape for one part.
func (p Part) MarshalJSON() ([]byte, error) {
	if p.Type == "text" {
		return json.Marshal(struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{Type: "text", Text: p.Text})
	}
	rows := make([]struct {
		Label  string `json:"label"`
		Value  string `json:"value"`
		Detail string `json:"detail,omitempty"`
	}, len(p.Rows))
	for i, row := range p.Rows {
		rows[i].Label = row.Label
		rows[i].Value = row.Value
		rows[i].Detail = row.Detail
	}
	return json.Marshal(struct {
		Type  string `json:"type"`
		Title string `json:"title"`
		Rows  any    `json:"rows"`
	}{Type: "lines", Title: p.Title, Rows: rows})
}

// Service answers a stock question by running the tool the model chose.
type Service struct {
	db     *sql.DB
	now    func() time.Time
	choose Chooser
}

// New builds the stock service. A nil chooser uses ModelChooser.
func New(db *sql.DB, choose Chooser) *Service {
	if choose == nil {
		choose = ModelChooser
	}
	return &Service{
		db:     db,
		choose: choose,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// Answer runs the chosen tool's checked-in query and builds the contract parts.
func (s *Service) Answer(ctx context.Context, text string, prior []int64) (Response, error) {
	call, err := s.choose(ctx, text)
	if err != nil {
		return Response{}, err
	}
	name := strings.TrimSpace(call.Name)
	if !knownTool(name) {
		return textResponse(askStock, nil), nil
	}
	if name == ToolUnitsLeft && strings.TrimSpace(call.ProductName) == "" {
		return textResponse(askStock, nil), nil
	}
	if name == ToolFollowUp && len(prior) == 0 {
		return textResponse(askWhich, nil), nil
	}

	switch name {
	case ToolOnHand:
		return s.goodsOnHand(ctx)
	case ToolReceived:
		return s.goodsReceived(ctx)
	case ToolSold:
		return s.goodsSold(ctx)
	case ToolOutOfStock:
		return s.outOfStock(ctx)
	case ToolRunningLow:
		return s.runningLow(ctx)
	case ToolRunOut:
		return s.runOut(ctx)
	case ToolTopSellers:
		return s.topSellers(ctx)
	case ToolUnitsLeft:
		return s.unitsLeft(ctx, call.ProductName)
	case ToolReorder:
		return s.reorder(ctx)
	case ToolFollowUp:
		return s.followUp(ctx, prior)
	default:
		return textResponse(askStock, nil), nil
	}
}

func knownTool(name string) bool {
	switch name {
	case ToolOnHand, ToolReceived, ToolSold, ToolOutOfStock, ToolRunningLow, ToolRunOut, ToolTopSellers, ToolUnitsLeft, ToolReorder, ToolFollowUp:
		return true
	default:
		return false
	}
}

func (s *Service) goodsOnHand(ctx context.Context) (Response, error) {
	products, err := s.products(ctx)
	if err != nil {
		return Response{}, err
	}
	rows := make([]Row, 0, len(products))
	ids := make([]int64, 0, len(products))
	for _, product := range products {
		rows = append(rows, Row{
			Label:  product.Name,
			Value:  strconv.FormatInt(product.QuantityOnHand, 10),
			Detail: "min " + strconv.FormatInt(product.MinimumQuantity, 10),
		})
		ids = append(ids, product.ID)
	}
	return done([]Part{
		{Type: "text", Text: "Here is the example shop. Questions are about this same shop."},
		{Type: "lines", Title: "On hand", Rows: rows},
	}, ids), nil
}

func (s *Service) goodsReceived(ctx context.Context) (Response, error) {
	products, receipts, err := s.productsAndReceipts(ctx)
	if err != nil {
		return Response{}, err
	}
	byID := indexProducts(products)
	ordered := append([]gen.Receipt(nil), receipts...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].ReceivedOn != ordered[j].ReceivedOn {
			return ordered[i].ReceivedOn < ordered[j].ReceivedOn
		}
		return ordered[i].ID < ordered[j].ID
	})
	rows := make([]Row, 0, len(ordered))
	var ids []int64
	seen := map[int64]bool{}
	for _, receipt := range ordered {
		product, ok := byID[receipt.ProductID]
		if !ok {
			return Response{}, fmt.Errorf("receipt %d missing product", receipt.ID)
		}
		label, err := moveLabel(product.Name, receipt.ReceivedOn)
		if err != nil {
			return Response{}, err
		}
		rows = append(rows, Row{Label: label, Value: strconv.FormatInt(receipt.Quantity, 10)})
		if !seen[product.ID] {
			seen[product.ID] = true
			ids = append(ids, product.ID)
		}
	}
	return done([]Part{{Type: "lines", Title: "Goods received", Rows: rows}}, ids), nil
}

func (s *Service) goodsSold(ctx context.Context) (Response, error) {
	products, sales, err := s.productsAndSales(ctx)
	if err != nil {
		return Response{}, err
	}
	start, end := s.window()
	byID := indexProducts(products)
	ordered := append([]gen.Sale(nil), sales...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].SoldOn != ordered[j].SoldOn {
			return ordered[i].SoldOn < ordered[j].SoldOn
		}
		return ordered[i].ID < ordered[j].ID
	})
	rows := make([]Row, 0, len(ordered))
	var ids []int64
	seen := map[int64]bool{}
	for _, sale := range ordered {
		product, ok := byID[sale.ProductID]
		if !ok {
			return Response{}, fmt.Errorf("sale %d missing product", sale.ID)
		}
		label, err := moveLabel(product.Name, sale.SoldOn)
		if err != nil {
			return Response{}, err
		}
		rows = append(rows, Row{Label: label, Value: strconv.FormatInt(sale.Quantity, 10)})
		if !seen[product.ID] {
			seen[product.ID] = true
			ids = append(ids, product.ID)
		}
	}
	text := "From " + formatWindow(start, end) + "."
	return done([]Part{
		{Type: "text", Text: text},
		{Type: "lines", Title: "Goods sold", Rows: rows},
	}, ids), nil
}

func (s *Service) outOfStock(ctx context.Context) (Response, error) {
	products, err := s.products(ctx)
	if err != nil {
		return Response{}, err
	}
	var names []string
	var ids []int64
	for _, product := range products {
		if product.QuantityOnHand == 0 {
			names = append(names, product.Name)
			ids = append(ids, product.ID)
		}
	}
	text := "No product is out of stock."
	if len(names) == 1 {
		text = names[0] + " has none left."
	} else if len(names) > 1 {
		text = joinNames(names) + " have none left."
	}
	return textResponse(text, ids), nil
}

func (s *Service) runningLow(ctx context.Context) (Response, error) {
	products, err := s.products(ctx)
	if err != nil {
		return Response{}, err
	}
	var sentences []string
	var ids []int64
	for _, product := range products {
		if product.QuantityOnHand > 0 && product.QuantityOnHand <= product.MinimumQuantity {
			sentences = append(sentences, fmt.Sprintf("%s has %d left.", product.Name, product.QuantityOnHand))
			ids = append(ids, product.ID)
		}
	}
	text := "No product is running low."
	if len(sentences) > 0 {
		text = strings.Join(sentences, " ")
	}
	return textResponse(text, ids), nil
}

func (s *Service) runOut(ctx context.Context) (Response, error) {
	listed, err := s.runOutProducts(ctx)
	if err != nil {
		return Response{}, err
	}
	if len(listed) == 0 {
		return textResponse("No product is estimated to run out within three days.", nil), nil
	}
	var sentences []string
	ids := make([]int64, 0, len(listed))
	for _, item := range listed {
		sentences = append(sentences, fmt.Sprintf("%s might run out in about %d days.", item.product.Name, nearestDays(item.days)))
		ids = append(ids, item.product.ID)
	}
	sentences = append(sentences, "This is an estimate from past sales.")
	return textResponse(strings.Join(sentences, " "), ids), nil
}

func (s *Service) topSellers(ctx context.Context) (Response, error) {
	ranked, start, end, err := s.rankedSales(ctx)
	if err != nil {
		return Response{}, err
	}
	if len(ranked) > 5 {
		ranked = ranked[:5]
	}
	rows := make([]Row, 0, len(ranked))
	ids := make([]int64, 0, len(ranked))
	for i, item := range ranked {
		rows = append(rows, Row{
			Label: fmt.Sprintf("%d. %s", i+1, item.product.Name),
			Value: strconv.FormatInt(item.units, 10) + " sold",
		})
		ids = append(ids, item.product.ID)
	}
	return done([]Part{
		{Type: "text", Text: "From " + formatWindow(start, end) + "."},
		{Type: "lines", Title: "Top sellers", Rows: rows},
	}, ids), nil
}

func (s *Service) unitsLeft(ctx context.Context, productName string) (Response, error) {
	products, err := s.products(ctx)
	if err != nil {
		return Response{}, err
	}
	product, ok := findProduct(products, productName)
	if !ok {
		return textResponse(strings.TrimSpace(productName)+" is not in the shop.", nil), nil
	}
	text := fmt.Sprintf("%s has %d units left.", product.Name, product.QuantityOnHand)
	return textResponse(text, []int64{product.ID}), nil
}

func (s *Service) reorder(ctx context.Context) (Response, error) {
	products, sales, err := s.productsAndSales(ctx)
	if err != nil {
		return Response{}, err
	}
	start, end := s.window()
	sold := unitsInWindow(sales, start, end)
	type rowItem struct {
		product gen.Product
		value   string
		days    float64
		runOut  bool
	}
	var zeros []rowItem
	var runs []rowItem
	var lows []rowItem
	for _, product := range products {
		if product.QuantityOnHand == 0 {
			zeros = append(zeros, rowItem{product: product, value: "None left"})
			continue
		}
		units := sold[product.ID]
		if days, ok := daysLeft(product.QuantityOnHand, units); ok && days <= 3 {
			runs = append(runs, rowItem{product: product, value: fmt.Sprintf("About %d days", nearestDays(days)), days: days, runOut: true})
			continue
		}
		if product.QuantityOnHand <= product.MinimumQuantity {
			lows = append(lows, rowItem{product: product, value: fmt.Sprintf("%d left", product.QuantityOnHand)})
		}
	}
	sort.Slice(zeros, func(i, j int) bool { return zeros[i].product.Name < zeros[j].product.Name })
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].days != runs[j].days {
			return runs[i].days < runs[j].days
		}
		return runs[i].product.Name < runs[j].product.Name
	})
	sort.Slice(lows, func(i, j int) bool {
		if lows[i].product.QuantityOnHand != lows[j].product.QuantityOnHand {
			return lows[i].product.QuantityOnHand < lows[j].product.QuantityOnHand
		}
		return lows[i].product.Name < lows[j].product.Name
	})
	ordered := append(append(zeros, runs...), lows...)
	rows := make([]Row, 0, len(ordered))
	ids := make([]int64, 0, len(ordered))
	var estimates []string
	for i, item := range ordered {
		rows = append(rows, Row{
			Label: fmt.Sprintf("%d. %s", i+1, item.product.Name),
			Value: item.value,
		})
		ids = append(ids, item.product.ID)
		if item.runOut {
			estimates = append(estimates, item.product.Name)
		}
	}
	text := "No row is a run-out estimate."
	if len(estimates) == 1 {
		text = estimates[0] + " is an estimate from past sales."
	} else if len(estimates) > 1 {
		text = joinNames(estimates) + " are estimates from past sales."
	}
	return done([]Part{
		{Type: "lines", Title: "Reorder", Rows: rows},
		{Type: "text", Text: text},
	}, ids), nil
}

func (s *Service) followUp(ctx context.Context, prior []int64) (Response, error) {
	products, err := s.products(ctx)
	if err != nil {
		return Response{}, err
	}
	byID := indexProducts(products)
	type hit struct {
		product gen.Product
	}
	var hits []hit
	for _, id := range prior {
		product, ok := byID[id]
		if !ok {
			continue
		}
		hits = append(hits, hit{product: product})
	}
	if len(hits) == 0 {
		return textResponse(askWhich, nil), nil
	}
	if len(hits) == 1 {
		product := hits[0].product
		text := fmt.Sprintf("%s has %d left.", product.Name, product.QuantityOnHand)
		return textResponse(text, []int64{product.ID}), nil
	}
	rows := make([]Row, 0, len(hits))
	ids := make([]int64, 0, len(hits))
	for _, item := range hits {
		rows = append(rows, Row{
			Label: item.product.Name,
			Value: strconv.FormatInt(item.product.QuantityOnHand, 10) + " left",
		})
		ids = append(ids, item.product.ID)
	}
	return done([]Part{{Type: "lines", Title: "Units left", Rows: rows}}, ids), nil
}

type pace struct {
	product gen.Product
	days    float64
}

func (s *Service) runOutProducts(ctx context.Context) ([]pace, error) {
	products, sales, err := s.productsAndSales(ctx)
	if err != nil {
		return nil, err
	}
	start, end := s.window()
	sold := unitsInWindow(sales, start, end)
	var listed []pace
	for _, product := range products {
		if product.QuantityOnHand == 0 {
			continue
		}
		days, ok := daysLeft(product.QuantityOnHand, sold[product.ID])
		if !ok || days > 3 {
			continue
		}
		listed = append(listed, pace{product: product, days: days})
	}
	sort.Slice(listed, func(i, j int) bool {
		if listed[i].days != listed[j].days {
			return listed[i].days < listed[j].days
		}
		return listed[i].product.Name < listed[j].product.Name
	})
	return listed, nil
}

type seller struct {
	product gen.Product
	units   int64
}

func (s *Service) rankedSales(ctx context.Context) ([]seller, time.Time, time.Time, error) {
	products, sales, err := s.productsAndSales(ctx)
	if err != nil {
		return nil, time.Time{}, time.Time{}, err
	}
	start, end := s.window()
	sold := unitsInWindow(sales, start, end)
	byID := indexProducts(products)
	ranked := make([]seller, 0, len(sold))
	for id, units := range sold {
		if units == 0 {
			continue
		}
		product, ok := byID[id]
		if !ok {
			continue
		}
		ranked = append(ranked, seller{product: product, units: units})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].units != ranked[j].units {
			return ranked[i].units > ranked[j].units
		}
		return ranked[i].product.Name < ranked[j].product.Name
	})
	return ranked, start, end, nil
}

func (s *Service) products(ctx context.Context) ([]gen.Product, error) {
	products, err := gen.New(s.db).ListProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	return products, nil
}

func (s *Service) productsAndReceipts(ctx context.Context) ([]gen.Product, []gen.Receipt, error) {
	q := gen.New(s.db)
	products, err := q.ListProducts(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list products: %w", err)
	}
	receipts, err := q.ListReceipts(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list receipts: %w", err)
	}
	return products, receipts, nil
}

func (s *Service) productsAndSales(ctx context.Context) ([]gen.Product, []gen.Sale, error) {
	q := gen.New(s.db)
	products, err := q.ListProducts(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list products: %w", err)
	}
	sales, err := q.ListSales(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list sales: %w", err)
	}
	return products, sales, nil
}

func (s *Service) window() (time.Time, time.Time) {
	end := utcDate(s.now())
	return end.AddDate(0, 0, -6), end
}

func unitsInWindow(sales []gen.Sale, start, end time.Time) map[int64]int64 {
	startKey := start.Format("2006-01-02")
	endKey := end.Format("2006-01-02")
	sold := map[int64]int64{}
	for _, sale := range sales {
		if sale.SoldOn < startKey || sale.SoldOn > endKey {
			continue
		}
		sold[sale.ProductID] += sale.Quantity
	}
	return sold
}

func daysLeft(onHand, sold int64) (float64, bool) {
	if onHand <= 0 || sold <= 0 {
		return 0, false
	}
	return float64(onHand) / (float64(sold) / 7), true
}

func nearestDays(days float64) int {
	return int(math.Round(days))
}

func indexProducts(products []gen.Product) map[int64]gen.Product {
	byID := make(map[int64]gen.Product, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}
	return byID
}

func findProduct(products []gen.Product, name string) (gen.Product, bool) {
	key := nameKey(name)
	if key == "" {
		return gen.Product{}, false
	}
	for _, product := range products {
		if product.NameKey == key {
			return product, true
		}
	}
	return gen.Product{}, false
}

func moveLabel(name, date string) (string, error) {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", fmt.Errorf("date %s: %w", date, err)
	}
	return name + " · " + parsed.Format("2 Jan"), nil
}

func formatWindow(start, end time.Time) string {
	if start.Year() == end.Year() && start.Month() == end.Month() {
		return fmt.Sprintf("%d–%d %s", start.Day(), end.Day(), end.Format("Jan"))
	}
	return start.Format("2 Jan") + "–" + end.Format("2 Jan")
}

func utcDate(now time.Time) time.Time {
	now = now.UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	default:
		return strings.Join(names[:len(names)-1], ", ") + ", and " + names[len(names)-1]
	}
}

func textResponse(text string, ids []int64) Response {
	return done([]Part{{Type: "text", Text: text}}, ids)
}

func done(parts []Part, ids []int64) Response {
	if ids == nil {
		ids = []int64{}
	}
	return Response{Reply: plain(parts), ProductIDs: ids, Parts: parts}
}

func plain(parts []Part) string {
	var b strings.Builder
	for i, part := range parts {
		if i > 0 {
			b.WriteByte('\n')
		}
		if part.Type == "text" {
			b.WriteString(part.Text)
			continue
		}
		if part.Title != "" {
			b.WriteString(part.Title)
			if len(part.Rows) > 0 {
				b.WriteByte('\n')
			}
		}
		for j, row := range part.Rows {
			if j > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(row.Label)
			if row.Detail != "" {
				b.WriteByte(' ')
				b.WriteString(row.Detail)
			}
			b.WriteByte(' ')
			b.WriteString(row.Value)
		}
	}
	return b.String()
}
