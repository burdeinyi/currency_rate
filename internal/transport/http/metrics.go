package transport

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type metrics struct{ requests, failures atomic.Uint64 }

func (m *metrics) serveHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w, "currency_rate_http_requests_total %d\ncurrency_rate_http_failures_total %d\n", m.requests.Load(), m.failures.Load())
}
