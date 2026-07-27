package application

import (
	"context"
	"github.com/example/currency-rate/internal/domain"
	"math/big"
	"testing"
	"time"
)

type fakeRates struct{}

func (fakeRates) Rate(_ context.Context, _, _ domain.Currency, _ *time.Time) (RateQuote, error) {
	return RateQuote{Base: "USD", Quote: "EUR", Rate: big.NewRat(9, 10), ObservedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), Provider: "test"}, nil
}
func (fakeRates) Currencies(context.Context) ([]CurrencyInfo, error) { return nil, nil }
func TestConvertPreservesDecimalPrecision(t *testing.T) {
	result, err := NewConversionService(fakeRates{}).Convert(context.Background(), ConversionRequest{Amount: "12.50", From: "USD", To: "EUR"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Converted != "11.25" || result.Rate != "0.9" {
		t.Fatalf("unexpected conversion: %#v", result)
	}
}
