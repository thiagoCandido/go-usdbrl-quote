package storage_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/example/go-usdbrl-quote/internal/storage"
)

func TestInsertQuote(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	if err := storage.EnsureSchema(db); err != nil {
		t.Fatalf("schema: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := storage.InsertQuote(ctx, db, storage.Quote{Bid: "5.0000"}); err != nil {
		t.Fatalf("insert: %v", err)
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM cotacoes").Scan(&count); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 row, got %d", count)
	}
}
