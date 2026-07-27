package transport

import (
	"context"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/burdeinyi/currency_rate/internal/application"
	"github.com/burdeinyi/currency_rate/internal/domain"
)

type testProvider struct{}

func (testProvider) Rate(_ context.Context, from, to domain.Currency, _ *time.Time) (application.RateQuote, error) {
	return application.RateQuote{Base: from, Quote: to, Rate: big.NewRat(9, 10), ObservedAt: time.Now(), Provider: "test"}, nil
}
func (testProvider) Currencies(context.Context) ([]application.CurrencyInfo, error) { return nil, nil }
func TestConvertAddsRequestID(t *testing.T) {
	p := testProvider{}
	h := NewHandler(application.NewConversionService(p), p, log.New(io.Discard, "", 0))
	r := httptest.NewRequest(http.MethodGet, "/v1/convert?amount=10&from=USD&to=EUR", nil)
	w := httptest.NewRecorder()
	h.Routes().ServeHTTP(w, r)
	if w.Code != http.StatusOK || w.Header().Get("X-Request-ID") == "" {
		t.Fatalf("status=%d request_id=%q", w.Code, w.Header().Get("X-Request-ID"))
	}
}
