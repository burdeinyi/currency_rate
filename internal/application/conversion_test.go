package application

import (
	"context"
	"errors"
	"github.com/burdeinyi/currency_rate/internal/domain"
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

type selectiveRates struct{}

func (selectiveRates) Rate(_ context.Context, from, to domain.Currency, _ *time.Time) (RateQuote, error) {
	if to == "GBP" {
		return RateQuote{}, errors.New("pair unavailable")
	}
	return RateQuote{Base: from, Quote: to, Rate: big.NewRat(1, 1), ObservedAt: time.Now(), Provider: "test"}, nil
}
func (selectiveRates) Currencies(context.Context) ([]CurrencyInfo, error) { return nil, nil }
func TestConvertBatchKeepsPartialFailures(t *testing.T) {
	results := NewConversionService(selectiveRates{}).ConvertBatch(context.Background(), ConversionRequest{Amount: "10", From: "USD"}, []domain.Currency{"EUR", "GBP"})
	if results[0].Conversion == nil || results[1].Error == "" {
		t.Fatalf("unexpected batch result: %#v", results)
	}
}
