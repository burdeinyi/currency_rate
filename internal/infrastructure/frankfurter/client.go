package frankfurter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/burdeinyi/currency_rate/internal/application"
	"github.com/burdeinyi/currency_rate/internal/domain"
)

const providerName = "Frankfurter"

var ErrUnsupported = errors.New("currency pair is not supported by the rate provider")

type Config struct {
	BaseURL string
	Timeout time.Duration
}
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(config Config) *Client {
	return &Client{baseURL: strings.TrimRight(config.BaseURL, "/"), httpClient: &http.Client{Timeout: config.Timeout}}
}

func (c *Client) Rate(ctx context.Context, base, quote domain.Currency, at *time.Time) (application.RateQuote, error) {
	path := fmt.Sprintf("/v2/rate/%s/%s", url.PathEscape(string(base)), url.PathEscape(string(quote)))
	if at != nil {
		path += "?date=" + url.QueryEscape(at.UTC().Format(time.DateOnly))
	}
	var payload struct {
		Date  string      `json:"date"`
		Base  string      `json:"base"`
		Quote string      `json:"quote"`
		Rate  json.Number `json:"rate"`
	}
	if err := c.getJSON(ctx, path, &payload); err != nil {
		return application.RateQuote{}, err
	}
	rate, ok := new(big.Rat).SetString(payload.Rate.String())
	if !ok || rate.Sign() <= 0 {
		return application.RateQuote{}, fmt.Errorf("invalid rate returned by %s", providerName)
	}
	date, err := time.Parse(time.DateOnly, payload.Date)
	if err != nil {
		return application.RateQuote{}, fmt.Errorf("invalid rate date returned by %s: %w", providerName, err)
	}
	return application.RateQuote{Base: domain.Currency(payload.Base), Quote: domain.Currency(payload.Quote), Rate: rate, ObservedAt: date.UTC(), Provider: providerName}, nil
}

func (c *Client) Currencies(ctx context.Context) ([]application.CurrencyInfo, error) {
	var payload []struct {
		ISOCode string `json:"iso_code"`
		Name    string `json:"name"`
		Symbol  string `json:"symbol"`
	}
	if err := c.getJSON(ctx, "/v2/currencies", &payload); err != nil {
		return nil, err
	}
	result := make([]application.CurrencyInfo, 0, len(payload))
	for _, item := range payload {
		result = append(result, application.CurrencyInfo{Code: domain.Currency(item.ISOCode), Name: item.Name, Symbol: item.Symbol})
	}
	return result, nil
}

func (c *Client) getJSON(ctx context.Context, path string, target any) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
		if err != nil {
			return err
		}
		request.Header.Set("Accept", "application/json")
		response, err := c.httpClient.Do(request)
		if err == nil {
			body, readErr := io.ReadAll(io.LimitReader(response.Body, 1<<20))
			response.Body.Close()
			if readErr != nil {
				err = readErr
			} else if response.StatusCode == http.StatusUnprocessableEntity {
				return ErrUnsupported
			} else if response.StatusCode >= 400 && response.StatusCode < 500 {
				return fmt.Errorf("%s returned HTTP %d", providerName, response.StatusCode)
			} else if response.StatusCode >= 500 {
				err = fmt.Errorf("%s returned HTTP %d", providerName, response.StatusCode)
			} else {
				decoder := json.NewDecoder(strings.NewReader(string(body)))
				decoder.UseNumber()
				if decodeErr := decoder.Decode(target); decodeErr != nil {
					return fmt.Errorf("decode %s response: %w", providerName, decodeErr)
				}
				return nil
			}
		}
		lastErr = err
		if attempt < 2 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt+1) * 100 * time.Millisecond):
			}
		}
	}
	return fmt.Errorf("retrieve current exchange rate: %w", lastErr)
}
