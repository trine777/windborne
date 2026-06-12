package gateway

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/windborne/backend/internal/shared/metrics"
)

// Metrics implements observability_spec §1.1 (gateway table). A nil
// *Metrics is a no-op so tests may omit it.
type Metrics struct {
	dashboardDegraded *prometheus.CounterVec
}

func NewMetrics(reg *metrics.Registry) *Metrics {
	m := newMetricsCollectors()
	reg.MustRegister(m.dashboardDegraded)
	return m
}

// NewMetricsForTest registers into a bare prometheus registry.
func NewMetricsForTest(reg *prometheus.Registry) *Metrics {
	m := newMetricsCollectors()
	reg.MustRegister(m.dashboardDegraded)
	return m
}

func newMetricsCollectors() *Metrics {
	return &Metrics{
		dashboardDegraded: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "me_dashboard_degraded_total",
			Help: "Dashboard aggregation pieces degraded, by downstream service.",
		}, []string{"svc"}),
	}
}

func (m *Metrics) DashboardDegraded(svc string) {
	if m == nil {
		return
	}
	m.dashboardDegraded.WithLabelValues(svc).Inc()
}
