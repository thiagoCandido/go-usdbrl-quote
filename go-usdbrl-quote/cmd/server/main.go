package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"github.com/example/go-usdbrl-quote/internal/awesomeapi"
	"github.com/example/go-usdbrl-quote/internal/storage"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	db, err := sql.Open("sqlite", "./cotacoes.db")
	if err != nil {
		logger.Fatalf("db open error: %v", err)
	}
	defer db.Close()

	if err := storage.EnsureSchema(db); err != nil {
		logger.Fatalf("db schema error: %v", err)
	}

	httpClient := &http.Client{Timeout: 2 * time.Second}
	api := awesomeapi.New(httpClient)

	mux := http.NewServeMux()

	mux.HandleFunc("/cotacao", func(w http.ResponseWriter, r *http.Request) {
		// 1) Call external API with 200ms timeout
		apiCtx, cancelAPI := context.WithTimeout(r.Context(), 200*time.Millisecond)
		defer cancelAPI()

		quote, err := api.FetchUSDBRL(apiCtx)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(apiCtx.Err(), context.DeadlineExceeded) {
				logger.Printf("api context error: %v", err)
			} else {
				logger.Printf("api error: %v", err)
			}
			w.WriteHeader(http.StatusGatewayTimeout)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "failed to fetch quote"})
			return
		}

		// 2) Persist with 10ms timeout
		dbCtx, cancelDB := context.WithTimeout(r.Context(), 10*time.Millisecond)
		defer cancelDB()

		if err := storage.InsertQuote(dbCtx, db, storage.Quote{Bid: quote.Bid}); err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(dbCtx.Err(), context.DeadlineExceeded) {
				logger.Printf("db context error: %v", err)
			} else {
				logger.Printf("db insert error: %v", err)
			}
			// We still return the quote even if persistence fails.
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"bid": quote.Bid})
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := ":8080"
	logger.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		logger.Fatalf("server error: %v", err)
	}
}
