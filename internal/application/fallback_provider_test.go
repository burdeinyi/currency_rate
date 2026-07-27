package application

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/burdeinyi/currency_rate/internal/domain"
)

type failingProvider struct{}

func (failingProvider) Rate(context.Context, domain.Currency, domain.Currency, *time.Time) (RateQuote, error) {
	return RateQuote{}, errors.New("unavailable")
}
func (failingProvider) Currencies(context.Context) ([]CurrencyInfo, error) {
	return nil, errors.New("unavailable")
}

type successfulProvider struct{}

func (successfulProvider) Rate(context.Context, domain.Currency, domain.Currency, *time.Time) (RateQuote, error) {
	return RateQuote{Base: "USD", Quote: "EUR", Rate: big.NewRat(9, 10), ObservedAt: time.Now(), Provider: "fallback"}, nil
}
func (successfulProvider) Currencies(context.Context) ([]CurrencyInfo, error) {
	return []CurrencyInfo{{Code: "EUR", Name: "Euro"}}, nil
}
func TestFallbackProviderUsesSecondary(t *testing.T) {
	quote, err := (FallbackProvider{Primary: failingProvider{}, Fallback: successfulProvider{}}).Rate(context.Background(), "USD", "EUR", nil)
	if err != nil || quote.Provider != "fallback" {
		t.Fatalf("quote=%+v err=%v", quote, err)
	}
}
