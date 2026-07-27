package transport

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/burdeinyi/currency_rate/internal/application"
	"github.com/burdeinyi/currency_rate/internal/domain"
	"github.com/burdeinyi/currency_rate/internal/infrastructure/frankfurter"
)

type Handler struct {
	conversions *application.ConversionService
	rates       application.RateProvider
	logger      *log.Logger
	metrics     metrics
	requestID   atomic.Uint64
}

func NewHandler(conversions *application.ConversionService, rates application.RateProvider, logger *log.Logger) *Handler {
	return &Handler{conversions: conversions, rates: rates, logger: logger}
}
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.get(h.health))
	mux.HandleFunc("/readyz", h.get(h.ready))
	mux.HandleFunc("/metrics", h.get(h.metrics.serveHTTP))
	mux.HandleFunc("/v1/convert", h.get(h.convert))
	mux.HandleFunc("/v1/convert/batch", h.get(h.convertBatch))
	mux.HandleFunc("/v1/currencies", h.get(h.currencies))
	mux.HandleFunc("/openapi.yaml", h.get(h.openAPI))
	return h.recover(h.log(mux))
}
func (h *Handler) ready(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) get(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
			return
		}
		next(w, r)
	}
}
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "time": time.Now().UTC().Format(time.RFC3339)})
}
func (h *Handler) convert(w http.ResponseWriter, r *http.Request) {
	request, err := parseConversionRequest(r, r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	conversion, err := h.conversions.Convert(r.Context(), request)
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, frankfurter.ErrUnsupported) {
			status = http.StatusUnprocessableEntity
		}
		if err.Error() == "amount must be a non-negative decimal number" {
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, conversion)
}

func (h *Handler) convertBatch(w http.ResponseWriter, r *http.Request) {
	targets, err := parseTargets(r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	request, err := parseConversionRequest(r, string(targets[0]))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	results := h.conversions.ConvertBatch(r.Context(), request, targets)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"from": request.From, "amount": request.Amount, "requested_date": r.URL.Query().Get("date"), "results": results})
}

func parseConversionRequest(r *http.Request, target string) (application.ConversionRequest, error) {
	from, err := domain.ParseCurrency(r.URL.Query().Get("from"))
	if err != nil {
		return application.ConversionRequest{}, err
	}
	to, err := domain.ParseCurrency(target)
	if err != nil {
		return application.ConversionRequest{}, err
	}
	var date *time.Time
	if rawDate := r.URL.Query().Get("date"); rawDate != "" {
		parsed, err := time.Parse(time.DateOnly, rawDate)
		if err != nil {
			return application.ConversionRequest{}, errors.New("date must use YYYY-MM-DD format")
		}
		date = &parsed
	}
	return application.ConversionRequest{Amount: r.URL.Query().Get("amount"), From: from, To: to, Date: date}, nil
}

func parseTargets(raw string) ([]domain.Currency, error) {
	if raw == "" {
		return nil, errors.New("at least one target currency is required")
	}
	parts := strings.Split(raw, ",")
	if len(parts) > 50 {
		return nil, errors.New("at most 50 target currencies are allowed")
	}
	seen := make(map[domain.Currency]struct{}, len(parts))
	targets := make([]domain.Currency, 0, len(parts))
	for _, part := range parts {
		target, err := domain.ParseCurrency(part)
		if err != nil {
			return nil, err
		}
		if _, duplicate := seen[target]; !duplicate {
			seen[target] = struct{}{}
			targets = append(targets, target)
		}
	}
	return targets, nil
}
func (h *Handler) currencies(w http.ResponseWriter, r *http.Request) {
	currencies, err := h.rates.Currencies(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"currencies": currencies, "provider": "Frankfurter", "retrieved_at": time.Now().UTC()})
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
func (h *Handler) log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		id := h.requestID.Add(1)
		w.Header().Set("X-Request-ID", "req-"+strconv.FormatUint(id, 10))
		recorder := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		h.metrics.requests.Add(1)
		if recorder.status >= 500 {
			h.metrics.failures.Add(1)
		}
		h.logger.Printf("request_id=req-%d method=%s path=%s status=%d bytes=%d duration=%s", id, r.Method, r.URL.Path, recorder.status, recorder.bytes, time.Since(started))
	})
}

type responseRecorder struct {
	http.ResponseWriter
	status, bytes int
}

func (r *responseRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
func (r *responseRecorder) Write(data []byte) (int, error) {
	n, err := r.ResponseWriter.Write(data)
	r.bytes += n
	return n, err
}
func (h *Handler) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				h.logger.Printf("panic: %v", recovered)
				writeError(w, http.StatusInternalServerError, errors.New("internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
