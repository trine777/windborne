package usecase

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/windborne/backend/internal/shared/metrics"
)

// Metrics implements observability_spec §1.3 (commerce domain metrics).
// A nil *Metrics is a no-op so unit tests need no registry.
type Metrics struct {
	placed             *prometheus.CounterVec
	paid               prometheus.Counter
	fulfilled          *prometheus.CounterVec
	expired            prometheus.Counter
	fulfillLag         prometheus.Histogram
	intentCreateErrors *prometheus.CounterVec
}

func NewMetrics(reg *metrics.Registry) *Metrics {
	m := &Metrics{
		placed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "orders_placed_total", Help: "Orders successfully placed.",
		}, []string{"kind"}),
		paid: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "orders_paid_total", Help: "Orders marked paid (first effect).",
		}),
		fulfilled: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "orders_fulfilled_total", Help: "Orders fulfilled by exit kind.",
		}, []string{"kind"}),
		expired: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "orders_expired_total", Help: "Orders expired (consumer + sweep).",
		}),
		fulfillLag: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "fulfill_lag_seconds",
			Help:    "fulfilled_at - paid_at.",
			Buckets: prometheus.DefBuckets,
		}),
		intentCreateErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "intent_create_errors_total", Help: "Payment CreateIntent failures by reason.",
		}, []string{"reason"}),
	}
	reg.MustRegister(m.placed, m.paid, m.fulfilled, m.expired, m.fulfillLag, m.intentCreateErrors)
	return m
}

func (m *Metrics) OrderPlaced(kind string) {
	if m != nil {
		m.placed.WithLabelValues(kind).Inc()
	}
}

func (m *Metrics) OrderPaid() {
	if m != nil {
		m.paid.Inc()
	}
}

func (m *Metrics) OrderFulfilled(exitKind string) {
	if m != nil {
		m.fulfilled.WithLabelValues(exitKind).Inc()
	}
}

func (m *Metrics) OrderExpired(count int) {
	if m != nil && count > 0 {
		m.expired.Add(float64(count))
	}
}

func (m *Metrics) ObserveFulfillLag(lag time.Duration) {
	if m != nil {
		m.fulfillLag.Observe(lag.Seconds())
	}
}

func (m *Metrics) IntentCreateError(reason string) {
	if m != nil {
		m.intentCreateErrors.WithLabelValues(reason).Inc()
	}
}
