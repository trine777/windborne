// Package metrics implements the shared cross-cutting metric set from
// observability_spec §1.0 on a per-service Prometheus registry. Domain
// metrics (§1.1-§1.6) are registered by each service via MustRegister.
package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Registry struct {
	Service string
	reg     *prometheus.Registry

	HTTPRequestsTotal       *prometheus.CounterVec
	HTTPRequestDuration     *prometheus.HistogramVec
	OutboxUnsentRows        *prometheus.GaugeVec
	OutboxOldestUnsentAge   *prometheus.GaugeVec
	DeadEventsTotal         *prometheus.GaugeVec
	IdempotentReplayTotal   *prometheus.CounterVec
	JobLastRunTimestampSecs *prometheus.GaugeVec
}

func NewRegistry(service string) *Registry {
	reg := prometheus.NewRegistry()
	r := &Registry{
		Service: service,
		reg:     reg,
		HTTPRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "HTTP requests by route and status.",
		}, []string{"service", "method", "endpoint", "status_code"}),
		HTTPRequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration by route.",
			Buckets: []float64{.01, .05, .1, .25, .5, 1, 2.5, 5, 10},
		}, []string{"service", "method", "endpoint"}),
		OutboxUnsentRows: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "outbox_unsent_rows",
			Help: "Unsent outbox rows.",
		}, []string{"service"}),
		OutboxOldestUnsentAge: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "outbox_oldest_unsent_age_seconds",
			Help: "Age of the oldest unsent outbox row.",
		}, []string{"service"}),
		DeadEventsTotal: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "dead_events_total",
			Help: "Dead events awaiting replay.",
		}, []string{"service", "event_type"}),
		IdempotentReplayTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "idempotent_replay_total",
			Help: "Idempotency-key replays returning a prior result.",
		}, []string{"service", "endpoint"}),
		JobLastRunTimestampSecs: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "job_last_run_timestamp_seconds",
			Help: "Unix timestamp of the last completed background job round.",
		}, []string{"service", "job"}),
	}
	reg.MustRegister(
		r.HTTPRequestsTotal, r.HTTPRequestDuration,
		r.OutboxUnsentRows, r.OutboxOldestUnsentAge, r.DeadEventsTotal,
		r.IdempotentReplayTotal, r.JobLastRunTimestampSecs,
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return r
}

// MustRegister adds service-domain collectors (observability_spec §1.1-§1.6).
func (r *Registry) MustRegister(cs ...prometheus.Collector) {
	r.reg.MustRegister(cs...)
}

func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.reg, promhttp.HandlerOpts{})
}

// JobRan marks a background job round complete (silent-death sentinel).
func (r *Registry) JobRan(job string) {
	r.JobLastRunTimestampSecs.WithLabelValues(r.Service, job).SetToCurrentTime()
}

// SetOutboxStats refreshes the outbox gauges after a relay tick.
func (r *Registry) SetOutboxStats(unsent int64, oldestAge time.Duration) {
	r.OutboxUnsentRows.WithLabelValues(r.Service).Set(float64(unsent))
	r.OutboxOldestUnsentAge.WithLabelValues(r.Service).Set(oldestAge.Seconds())
}

// Middleware instruments every route except /metrics and /healthz
// (observability_spec §1.0). endpoint label uses the route pattern
// matched by ServeMux to keep cardinality bounded.
func (r *Registry) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/metrics" || req.URL.Path == "/healthz" {
			next.ServeHTTP(w, req)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, req)
		endpoint := routePattern(req)
		r.HTTPRequestsTotal.WithLabelValues(r.Service, req.Method, endpoint, strconv.Itoa(rec.status)).Inc()
		r.HTTPRequestDuration.WithLabelValues(r.Service, req.Method, endpoint).Observe(time.Since(start).Seconds())
	})
}

func routePattern(req *http.Request) string {
	// Pattern is populated by net/http ServeMux after routing; fall back
	// to the raw path for unmatched (404) requests.
	if p := req.Pattern; p != "" {
		return p
	}
	return "unmatched"
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
