package frankfurter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRatePassesHistoricalDate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("date") != "2025-12-31" {
			t.Errorf("date=%q", r.URL.Query().Get("date"))
		}
		_, _ = w.Write([]byte(`{"date":"2025-12-31","base":"USD","quote":"EUR","rate":0.9}`))
	}))
	defer server.Close()
	date := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	quote, err := NewClient(Config{BaseURL: server.URL, Timeout: time.Second}).Rate(context.Background(), "USD", "EUR", &date)
	if err != nil || quote.Rate.String() != "9/10" {
		t.Fatalf("quote=%+v err=%v", quote, err)
	}
}
