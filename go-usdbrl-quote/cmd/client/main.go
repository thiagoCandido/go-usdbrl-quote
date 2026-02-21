package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type serverResponse struct {
	Bid string `json:"bid"`
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8080/cotacao", nil)
	if err != nil {
		logger.Fatalf("request build error: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			logger.Printf("client context error: %v", err)
		} else {
			logger.Printf("client request error: %v", err)
		}
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		logger.Printf("server returned %d: %s", resp.StatusCode, string(body))
		os.Exit(1)
	}

	var data serverResponse
	if err := json.Unmarshal(body, &data); err != nil {
		logger.Fatalf("json parse error: %v", err)
	}
	if data.Bid == "" {
		logger.Fatalf("empty bid in response")
	}

	content := fmt.Sprintf("Dólar: %s", data.Bid)
	if err := os.WriteFile("cotacao.txt", []byte(content), 0644); err != nil {
		logger.Fatalf("write cotacao.txt error: %v", err)
	}

	fmt.Println(content)
}
