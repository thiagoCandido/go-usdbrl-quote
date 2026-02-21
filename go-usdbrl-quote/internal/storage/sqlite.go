package storage

import (
	"context"
	"database/sql"
	"time"
)

type Quote struct {
	Bid       string
	CreatedAt time.Time
}

func EnsureSchema(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS cotacoes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	bid TEXT NOT NULL,
	created_at DATETIME NOT NULL
);
`)
	return err
}

func InsertQuote(ctx context.Context, db *sql.DB, q Quote) error {
	if q.CreatedAt.IsZero() {
		q.CreatedAt = time.Now()
	}
	_, err := db.ExecContext(ctx,
		"INSERT INTO cotacoes (bid, created_at) VALUES (?, ?)",
		q.Bid, q.CreatedAt,
	)
	return err
}
