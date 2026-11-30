package shop

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"ai-inventory-assistant/api/internal/db/gen"
)

type productSeed struct {
	name    string
	onHand  int64
	minimum int64
}

type moveSeed struct {
	product  string
	date     string
	quantity int64
}

var productSeeds = []productSeed{
	{name: "Rice", onHand: 40, minimum: 10},
	{name: "Cooking oil", onHand: 4, minimum: 6},
	{name: "Sugar", onHand: 6, minimum: 12},
	{name: "Biscuits", onHand: 0, minimum: 8},
	{name: "Soap", onHand: 12, minimum: 4},
	{name: "Lentils", onHand: 18, minimum: 6},
	{name: "Salt", onHand: 15, minimum: 5},
}

var receiptSeeds = []moveSeed{
	{product: "Rice", date: "2026-11-02", quantity: 60},
	{product: "Cooking oil", date: "2026-11-03", quantity: 15},
	{product: "Sugar", date: "2026-11-04", quantity: 33},
	{product: "Biscuits", date: "2026-11-05", quantity: 18},
	{product: "Soap", date: "2026-11-06", quantity: 12},
	{product: "Lentils", date: "2026-11-08", quantity: 28},
	{product: "Salt", date: "2026-11-09", quantity: 23},
}

var saleSeeds = []moveSeed{
	{product: "Biscuits", date: "2026-11-10", quantity: 8},
	{product: "Rice", date: "2026-11-16", quantity: 6},
	{product: "Cooking oil", date: "2026-11-18", quantity: 4},
	{product: "Sugar", date: "2026-11-20", quantity: 6},
	{product: "Biscuits", date: "2026-11-20", quantity: 6},
	{product: "Rice", date: "2026-11-23", quantity: 2},
	{product: "Sugar", date: "2026-11-24", quantity: 3},
	{product: "Lentils", date: "2026-11-25", quantity: 2},
	{product: "Cooking oil", date: "2026-11-25", quantity: 1},
	{product: "Salt", date: "2026-11-26", quantity: 2},
	{product: "Sugar", date: "2026-11-26", quantity: 3},
	{product: "Rice", date: "2026-11-27", quantity: 4},
	{product: "Biscuits", date: "2026-11-27", quantity: 1},
	{product: "Lentils", date: "2026-11-28", quantity: 3},
	{product: "Cooking oil", date: "2026-11-28", quantity: 2},
	{product: "Sugar", date: "2026-11-28", quantity: 3},
	{product: "Rice", date: "2026-11-29", quantity: 8},
	{product: "Sugar", date: "2026-11-29", quantity: 12},
	{product: "Lentils", date: "2026-11-29", quantity: 5},
	{product: "Salt", date: "2026-11-29", quantity: 6},
	{product: "Cooking oil", date: "2026-11-29", quantity: 4},
	{product: "Biscuits", date: "2026-11-29", quantity: 3},
}

func Seed(ctx context.Context, sqlDB *sql.DB) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := gen.New(tx)
	n, err := q.CountProducts(ctx)
	if err != nil {
		return fmt.Errorf("count products: %w", err)
	}
	if n > 0 {
		return nil
	}

	ids := make(map[string]int64, len(productSeeds))
	for _, product := range productSeeds {
		id, err := q.InsertProduct(ctx, gen.InsertProductParams{
			Name:            product.name,
			NameKey:         nameKey(product.name),
			QuantityOnHand:  product.onHand,
			MinimumQuantity: product.minimum,
		})
		if err != nil {
			return fmt.Errorf("insert product: %w", err)
		}
		ids[product.name] = id
	}
	for _, receipt := range receiptSeeds {
		if err := q.InsertReceipt(ctx, gen.InsertReceiptParams{
			ProductID:  ids[receipt.product],
			ReceivedOn: receipt.date,
			Quantity:   receipt.quantity,
		}); err != nil {
			return fmt.Errorf("insert receipt: %w", err)
		}
	}
	for _, sale := range saleSeeds {
		if err := q.InsertSale(ctx, gen.InsertSaleParams{
			ProductID: ids[sale.product],
			SoldOn:    sale.date,
			Quantity:  sale.quantity,
		}); err != nil {
			return fmt.Errorf("insert sale: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	return nil
}

func nameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
