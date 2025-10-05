package metrics

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	HTTPRequestsTotal   *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
}

var (
	instance *Metrics
	once     sync.Once
)

func New() *Metrics {
	once.Do(func() {
		instance = &Metrics{
			HTTPRequestsTotal: prometheus.NewCounterVec(
				prometheus.CounterOpts{
					Name: "http_requests_total",
					Help: "Total number of HTTP requests",
				},
				[]string{"path", "method", "status"},
			),
			HTTPRequestDuration: prometheus.NewHistogramVec(
				prometheus.HistogramOpts{
					Name:    "http_request_duration_seconds",
					Help:    "Histogram of HTTP request durations",
					Buckets: prometheus.DefBuckets,
				},
				[]string{"path", "method"},
			),
		}

		safeRegister(instance.HTTPRequestsTotal)
		safeRegister(instance.HTTPRequestDuration)
	})

	return instance
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(rw, r)

		duration := time.Since(start).Seconds()
		m.HTTPRequestsTotal.WithLabelValues(r.URL.Path, r.Method, http.StatusText(rw.Status())).Inc()
		m.HTTPRequestDuration.WithLabelValues(r.URL.Path, r.Method).Observe(duration)
	})
}

func Handler() http.Handler {
	return promhttp.Handler()
}

func safeRegister(c prometheus.Collector) {
	if err := prometheus.Register(c); err != nil {
		var are prometheus.AlreadyRegisteredError
		if errors.As(err, &are) {
			_ = are.ExistingCollector
		}
	}
}
