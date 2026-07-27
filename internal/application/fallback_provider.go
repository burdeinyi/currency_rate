package application

import (
	"context"
	"fmt"
	"time"

	"github.com/burdeinyi/currency_rate/internal/domain"
)

// FallbackProvider tries the secondary source only when the primary fails.
type FallbackProvider struct{ Primary, Fallback RateProvider }

func (p FallbackProvider) Rate(ctx context.Context, from, to domain.Currency, date *time.Time) (RateQuote, error) {
	quote, err := p.Primary.Rate(ctx, from, to, date)
	if err == nil || p.Fallback == nil {
		return quote, err
	}
	fallbackQuote, fallbackErr := p.Fallback.Rate(ctx, from, to, date)
	if fallbackErr != nil {
		return RateQuote{}, fmt.Errorf("primary provider: %v; fallback provider: %w", err, fallbackErr)
	}
	return fallbackQuote, nil
}

func (p FallbackProvider) Currencies(ctx context.Context) ([]CurrencyInfo, error) {
	currencies, err := p.Primary.Currencies(ctx)
	if err == nil || p.Fallback == nil {
		return currencies, err
	}
	currencies, fallbackErr := p.Fallback.Currencies(ctx)
	if fallbackErr != nil {
		return nil, fmt.Errorf("primary provider: %v; fallback provider: %w", err, fallbackErr)
	}
	return currencies, nil
}
