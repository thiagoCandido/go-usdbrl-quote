package awesomeapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/example/go-usdbrl-quote/internal/awesomeapi"
)

func TestFetchUSDBRL_ParsesBid(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/json/last/USD-BRL", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"USDBRL":{"bid":"5.1234"}}`))
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			req.URL.Scheme = "http"
			req.URL.Host = ts.Listener.Addr().String()
			return http.DefaultTransport.RoundTrip(req)
		}),
	}

	api := awesomeapi.New(client)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	q, err := api.FetchUSDBRL(ctx)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if q.Bid != "5.1234" {
		t.Fatalf("expected bid 5.1234, got %q", q.Bid)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
