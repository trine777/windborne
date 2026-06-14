package entitlement

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/windborne/backend/internal/shared/metrics"
)

// Metrics implements observability_spec §1.5 (entitlement table).
// A nil *Metrics is a no-op, so unit tests can pass nil.
type Metrics struct {
	downloads       *prometheus.CounterVec
	grants          *prometheus.CounterVec
	signURLDuration prometheus.Histogram
	signURLErrors   *prometheus.CounterVec
	assetizations   prometheus.Counter
	removals        prometheus.Counter
}

func NewMetrics(reg *metrics.Registry) *Metrics {
	m := newMetricsCollectors()
	reg.MustRegister(m.downloads, m.grants, m.signURLDuration, m.signURLErrors, m.assetizations, m.removals)
	return m
}

// NewMetricsForTest registers into a bare prometheus registry.
func NewMetricsForTest(reg *prometheus.Registry) *Metrics {
	m := newMetricsCollectors()
	reg.MustRegister(m.downloads, m.grants, m.signURLDuration, m.signURLErrors, m.assetizations, m.removals)
	return m
}

func newMetricsCollectors() *Metrics {
	return &Metrics{
		downloads: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "asset_downloads_total",
			Help: "Buyer download outcomes (path=buyer; result=signed|pending_202|denied_403).",
		}, []string{"path", "result"}),
		grants: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "entitlement_grant_total",
			Help: "OrderFulfilled{kind=file} grant outcomes (granted|idempotent_noop).",
		}, []string{"result"}),
		signURLDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "entitlement_sign_url_duration_seconds",
			Help:    "SignGetURL object-store call duration.",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5},
		}),
		signURLErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "entitlement_sign_url_errors_total",
			Help: "Sign URL failures by code.",
		}, []string{"code"}),
		assetizations: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "entitlement_assetize_total",
			Help: "Skill→library assetize conversions (grant + asset_details upsert).",
		}),
		removals: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "entitlement_library_remove_total",
			Help: "Owner library soft-removes (removed_at stamped; grant retained).",
		}),
	}
}

func (m *Metrics) Download(result string) {
	if m == nil {
		return
	}
	m.downloads.WithLabelValues("buyer", result).Inc()
}

func (m *Metrics) Grant(result string) {
	if m == nil {
		return
	}
	m.grants.WithLabelValues(result).Inc()
}

func (m *Metrics) ObserveSignURL(d time.Duration) {
	if m == nil {
		return
	}
	m.signURLDuration.Observe(d.Seconds())
}

func (m *Metrics) SignURLError() {
	if m == nil {
		return
	}
	m.signURLErrors.WithLabelValues("object_store_unavailable").Inc()
}

func (m *Metrics) Assetize() {
	if m == nil {
		return
	}
	m.assetizations.Inc()
}

func (m *Metrics) LibraryRemove() {
	if m == nil {
		return
	}
	m.removals.Inc()
}
