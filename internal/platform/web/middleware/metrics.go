package middleware

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
)

type metricKey struct {
	method string
	route  string
	status int
}

type metricValue struct {
	count    uint64
	duration time.Duration
}

type Metrics struct {
	inFlight atomic.Int64
	mu       sync.RWMutex
	requests map[metricKey]metricValue
}

func NewMetrics() *Metrics {
	return &Metrics{requests: map[metricKey]metricValue{}}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		m.inFlight.Add(1)
		defer m.inFlight.Add(-1)
		started := time.Now()
		writer := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(writer, r)

		route := chi.RouteContext(r.Context()).RoutePattern()
		if route == "" {
			route = "unmatched"
		}
		key := metricKey{method: r.Method, route: route, status: writer.status}
		m.mu.Lock()
		value := m.requests[key]
		value.count++
		value.duration += time.Since(started)
		m.requests[key] = value
		m.mu.Unlock()
	})
}

func (m *Metrics) Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w, "# TYPE nebula_http_requests_in_flight gauge\nnebula_http_requests_in_flight %d\n", m.inFlight.Load())

	m.mu.RLock()
	keys := make([]metricKey, 0, len(m.requests))
	for key := range m.requests {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].method+keys[i].route+fmt.Sprint(keys[i].status) < keys[j].method+keys[j].route+fmt.Sprint(keys[j].status)
	})
	for _, key := range keys {
		value := m.requests[key]
		labels := fmt.Sprintf("method=\"%s\",route=\"%s\",status=\"%d\"", escapeMetric(key.method), escapeMetric(key.route), key.status)
		_, _ = fmt.Fprintf(w, "nebula_http_requests_total{%s} %d\n", labels, value.count)
		_, _ = fmt.Fprintf(w, "nebula_http_request_duration_seconds_sum{%s} %.6f\n", labels, value.duration.Seconds())
	}
	m.mu.RUnlock()
}

func escapeMetric(value string) string {
	return strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n").Replace(value)
}
