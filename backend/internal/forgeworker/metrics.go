package forgeworker

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/windborne/backend/internal/shared/metrics"
)

// Metrics is the forge-worker core subset of observability_spec §1.7.
type Metrics struct {
	phaseTotal        *prometheus.CounterVec
	phaseDuration     *prometheus.HistogramVec
	deepseekCostUSD   *prometheus.CounterVec
	deepseekTokens    *prometheus.CounterVec
	costPerForge      prometheus.Histogram
	tokensSpent       prometheus.Histogram
	billingAction     *prometheus.CounterVec
	tokenGateRejected *prometheus.CounterVec
	relayRequests     *prometheus.CounterVec
	relayInflight     *prometheus.GaugeVec
	relayKeySwitch    prometheus.Counter
	relaySemWait      prometheus.Histogram
}

func NewMetrics(reg *metrics.Registry) *Metrics {
	m := &Metrics{
		phaseTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_phase_total",
			Help: "Forge phases executed by node and result.",
		}, []string{"phase", "result"}),
		phaseDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "forge_phase_duration_seconds",
			Help:    "Forge phase wall time by node.",
			Buckets: []float64{1, 5, 15, 30, 60, 120, 300, 600},
		}, []string{"phase"}),
		deepseekCostUSD: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_deepseek_cost_usd_total",
			Help: "Cumulative DeepSeek spend in USD by phase.",
		}, []string{"phase"}),
		deepseekTokens: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_deepseek_tokens_total",
			Help: "Cumulative DeepSeek tokens by phase and direction.",
		}, []string{"phase", "direction"}),
		costPerForge: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "forge_cost_per_forge_usd",
			Help:    "Total DeepSeek cost per concluded forge.",
			Buckets: []float64{.001, .005, .01, .05, .1, .25, .5, 1, 2},
		}),
		tokensSpent: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "forge_tokens_spent",
			Help:    "Total tokens per concluded forge.",
			Buckets: []float64{1000, 5000, 10000, 25000, 50000, 100000, 200000},
		}),
		billingAction: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "billing_action_total",
			Help: "Billing callback dispositions by action.",
		}, []string{"action", "result"}),
		tokenGateRejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_token_gate_rejected_total",
			Help: "Forges stopped by the token gates.",
		}, []string{"gate"}),
		// DeepSeek relay per-key series (payment_integration_spec §3.5
		// 指标行). Labels carry the pool index and a SHA-256 prefix only --
		// key material never reaches metrics (observability_spec PII #5).
		relayRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "relay_requests_total",
			Help: "DeepSeek relay outcomes by key and response code.",
		}, []string{"key_idx", "key_hash", "code"}),
		relayInflight: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "relay_inflight",
			Help: "In-flight DeepSeek requests by key.",
		}, []string{"key_idx", "key_hash"}),
		relayKeySwitch: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relay_key_switch_total",
			Help: "429-driven key switches in the DeepSeek relay.",
		}),
		relaySemWait: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "relay_sem_wait_seconds",
			Help:    "Wait time for a per-key inflight slot in the relay.",
			Buckets: []float64{.001, .01, .1, .5, 1, 5, 15, 60},
		}),
	}
	if reg != nil {
		reg.MustRegister(m.phaseTotal, m.phaseDuration, m.deepseekCostUSD,
			m.deepseekTokens, m.costPerForge, m.tokensSpent, m.billingAction,
			m.tokenGateRejected, m.relayRequests, m.relayInflight,
			m.relayKeySwitch, m.relaySemWait)
	}
	return m
}

func (m *Metrics) Phase(node, result string, dur time.Duration) {
	if m == nil {
		return
	}
	m.phaseTotal.WithLabelValues(node, result).Inc()
	if dur > 0 {
		m.phaseDuration.WithLabelValues(node).Observe(dur.Seconds())
	}
}

func (m *Metrics) LLMUsage(node string, usage Usage, costUSD float64) {
	if m == nil {
		return
	}
	m.deepseekCostUSD.WithLabelValues(node).Add(costUSD)
	m.deepseekTokens.WithLabelValues(node, "input").Add(float64(usage.PromptTokens))
	m.deepseekTokens.WithLabelValues(node, "output").Add(float64(usage.CompletionTokens))
}

func (m *Metrics) BillingAction(action, result string) {
	if m == nil {
		return
	}
	m.billingAction.WithLabelValues(action, result).Inc()
}

func (m *Metrics) TokenGateRejected(gate string) {
	if m == nil {
		return
	}
	m.tokenGateRejected.WithLabelValues(gate).Inc()
}

func (m *Metrics) RelayRequest(keyIdx, keyHash, code string) {
	if m == nil {
		return
	}
	m.relayRequests.WithLabelValues(keyIdx, keyHash, code).Inc()
}

func (m *Metrics) RelayInflight(keyIdx, keyHash string, delta float64) {
	if m == nil {
		return
	}
	m.relayInflight.WithLabelValues(keyIdx, keyHash).Add(delta)
}

func (m *Metrics) RelayKeySwitch() {
	if m == nil {
		return
	}
	m.relayKeySwitch.Inc()
}

func (m *Metrics) RelaySemWait(seconds float64) {
	if m == nil {
		return
	}
	m.relaySemWait.Observe(seconds)
}

func (m *Metrics) ForgeConcluded(costUSD float64, tokens int) {
	if m == nil {
		return
	}
	m.costPerForge.Observe(costUSD)
	m.tokensSpent.Observe(float64(tokens))
}
