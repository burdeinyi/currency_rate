package application

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/burdeinyi/currency_rate/internal/domain"
)

type RateQuote struct {
	Base, Quote domain.Currency
	Rate        *big.Rat
	ObservedAt  time.Time
	Provider    string
}

type RateProvider interface {
	Rate(context.Context, domain.Currency, domain.Currency, *time.Time) (RateQuote, error)
	Currencies(context.Context) ([]CurrencyInfo, error)
}

type CurrencyInfo struct {
	Code   domain.Currency `json:"code"`
	Name   string          `json:"name"`
	Symbol string          `json:"symbol,omitempty"`
}

type ConversionRequest struct {
	Amount string
	From   domain.Currency
	To     domain.Currency
	Date   *time.Time
}

type Conversion struct {
	Amount      string          `json:"amount"`
	From        domain.Currency `json:"from"`
	To          domain.Currency `json:"to"`
	Converted   string          `json:"converted_amount"`
	Rate        string          `json:"rate"`
	RateDate    string          `json:"rate_date"`
	Provider    string          `json:"provider"`
	RetrievedAt time.Time       `json:"retrieved_at"`
}

type ConversionService struct{ provider RateProvider }

func NewConversionService(provider RateProvider) *ConversionService {
	return &ConversionService{provider: provider}
}

func (s *ConversionService) Convert(ctx context.Context, request ConversionRequest) (Conversion, error) {
	amount, ok := new(big.Rat).SetString(request.Amount)
	if !ok || amount.Sign() < 0 {
		return Conversion{}, fmt.Errorf("amount must be a non-negative decimal number")
	}
	if request.From == request.To {
		rateDate := time.Now().UTC()
		if request.Date != nil {
			rateDate = request.Date.UTC()
		}
		return Conversion{Amount: decimal(amount), From: request.From, To: request.To, Converted: decimal(amount), Rate: "1", RateDate: rateDate.Format(time.DateOnly), Provider: "identity", RetrievedAt: time.Now().UTC()}, nil
	}
	quote, err := s.provider.Rate(ctx, request.From, request.To, request.Date)
	if err != nil {
		return Conversion{}, err
	}
	return Conversion{Amount: decimal(amount), From: quote.Base, To: quote.Quote, Converted: decimal(new(big.Rat).Mul(amount, quote.Rate)), Rate: decimal(quote.Rate), RateDate: quote.ObservedAt.Format(time.DateOnly), Provider: quote.Provider, RetrievedAt: time.Now().UTC()}, nil
}

type BatchConversion struct {
	To         domain.Currency `json:"to"`
	Conversion *Conversion     `json:"conversion,omitempty"`
	Error      string          `json:"error,omitempty"`
}

// ConvertBatch converts a single amount to multiple currencies concurrently.
// A caller is expected to impose a target-count limit before invoking it.
func (s *ConversionService) ConvertBatch(ctx context.Context, request ConversionRequest, targets []domain.Currency) []BatchConversion {
	results := make([]BatchConversion, len(targets))
	done := make(chan struct{}, len(targets))
	for index, target := range targets {
		go func(index int, target domain.Currency) {
			conversion, err := s.Convert(ctx, ConversionRequest{Amount: request.Amount, From: request.From, To: target, Date: request.Date})
			results[index] = BatchConversion{To: target, Conversion: &conversion}
			if err != nil {
				results[index] = BatchConversion{To: target, Error: err.Error()}
			}
			done <- struct{}{}
		}(index, target)
	}
	for range targets {
		<-done
	}
	return results
}

func decimal(value *big.Rat) string {
	text := value.FloatString(12)
	text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	if text == "" || text == "-0" {
		return "0"
	}
	return text
}
