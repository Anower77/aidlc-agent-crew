package shop

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ai-inventory-assistant/api/internal/db"
	"ai-inventory-assistant/api/internal/db/gen"
)

func TestSeedExampleShop(t *testing.T) {
	sqlDB := openTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := Seed(ctx, sqlDB); err != nil {
		t.Fatal(err)
	}
	if err := Seed(ctx, sqlDB); err != nil {
		t.Fatal(err)
	}

	q := gen.New(sqlDB)
	products, err := q.ListProducts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != len(productSeeds) {
		t.Fatalf("products %d", len(products))
	}
	for i, want := range productSeeds {
		got := products[i]
		if got.Name != want.name || got.NameKey != nameKey(want.name) || got.QuantityOnHand != want.onHand || got.MinimumQuantity != want.minimum {
			t.Fatalf("product %d got %+v", i, got)
		}
	}

	receipts, err := q.ListReceipts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(receipts) != len(receiptSeeds) {
		t.Fatalf("receipts %d", len(receipts))
	}
	for i, want := range receiptSeeds {
		got := receipts[i]
		if got.ReceivedOn != want.date || got.Quantity != want.quantity || got.ProductID != products[indexProduct(want.product)].ID {
			t.Fatalf("receipt %d got %+v", i, got)
		}
	}

	sales, err := q.ListSales(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sales) != len(saleSeeds) {
		t.Fatalf("sales %d", len(sales))
	}
	soapID := products[indexProduct("Soap")].ID
	for _, sale := range sales {
		if sale.ProductID == soapID {
			t.Fatal("soap has a sale")
		}
	}
	last := sales[len(sales)-1]
	if last.SoldOn != "2026-11-29" || last.Quantity != 3 {
		t.Fatalf("last sale %+v", last)
	}
}

func indexProduct(name string) int {
	for i, product := range productSeeds {
		if product.name == name {
			return i
		}
	}
	return -1
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := "file:" + filepath.Join(t.TempDir(), "shop.db")
	t.Setenv("DATABASE_URL", dsn)
	sqlDB, err := db.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatal(err)
	}
	return sqlDB
}
