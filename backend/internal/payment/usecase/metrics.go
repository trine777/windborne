package usecase

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/windborne/backend/internal/shared/metrics"
)

// Metrics implements observability_spec §1.4 (payment domain metrics).
// A nil *Metrics is a no-op so unit tests need no registry.
type Metrics struct {
	settled          *prometheus.CounterVec
	quarantine       *prometheus.CounterVec
	intentCreated    *prometheus.CounterVec
	intentExpired    prometheus.Counter
	failedProvision  *prometheus.CounterVec
	pollSettled      *prometheus.CounterVec
	pollQuarantined  *prometheus.CounterVec
	pollError        *prometheus.CounterVec
	pollLag          prometheus.Gauge
	webhookSigBad    *prometheus.CounterVec
	slotExhausted    prometheus.Counter
	payouts          *prometheus.CounterVec
	hotWalletDebit   prometheus.Counter
	hotWalletBalance prometheus.Gauge
}

func NewMetrics(reg *metrics.Registry) *Metrics {
	m := &Metrics{
		settled: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "payments_settled_total", Help: "Intents settled at the settle-once point.",
		}, []string{"provider"}),
		quarantine: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "payment_quarantine_total", Help: "Intents quarantined (mismatched).",
		}, []string{"provider", "kind"}),
		intentCreated: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "payments_intent_created_total", Help: "Intents provisioned successfully (tx2).",
		}, []string{"provider"}),
		intentExpired: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "payments_intent_expired_total", Help: "Intents expired (TTL sweep + provider mirror).",
		}),
		failedProvision: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "payments_intent_failed_provision_total", Help: "P5 provider provisioning failures.",
		}, []string{"provider"}),
		pollSettled: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "provider_poll_settled_total", Help: "Settles completed by the poller (webhook loss signal).",
		}, []string{"provider"}),
		pollQuarantined: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "provider_poll_quarantined_total", Help: "Quarantines triggered by the poller.",
		}, []string{"provider", "kind"}),
		pollError: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "provider_poll_error_total", Help: "Provider read-back failures during polling.",
		}, []string{"provider"}),
		pollLag: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "provider_poll_lag_seconds", Help: "Duration of the last poll round.",
		}),
		webhookSigBad: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "webhook_sig_invalid_total", Help: "Webhook signature verification failures.",
		}, []string{"provider"}),
		slotExhausted: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "amount_slot_exhausted_total", Help: "USDT delta slot allocation found no free slot.",
		}),
		payouts: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "payouts_total", Help: "Payout state transitions.",
		}, []string{"state"}),
		hotWalletDebit: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "hot_wallet_debit_total", Help: "Hot wallet debit rows written on payout confirm.",
		}),
		hotWalletBalance: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "hot_wallet_balance_usdt", Help: "Available hot wallet balance (preflight formula).",
		}),
	}
	reg.MustRegister(m.settled, m.quarantine, m.intentCreated, m.intentExpired, m.failedProvision,
		m.pollSettled, m.pollQuarantined, m.pollError, m.pollLag, m.webhookSigBad,
		m.slotExhausted, m.payouts, m.hotWalletDebit, m.hotWalletBalance)
	return m
}

func (m *Metrics) Settled(provider string) {
	if m != nil {
		m.settled.WithLabelValues(provider).Inc()
	}
}

func (m *Metrics) Quarantined(provider, kind string) {
	if m != nil {
		m.quarantine.WithLabelValues(provider, kind).Inc()
	}
}

func (m *Metrics) IntentCreated(provider string) {
	if m != nil {
		m.intentCreated.WithLabelValues(provider).Inc()
	}
}

func (m *Metrics) IntentExpired(count int) {
	if m != nil && count > 0 {
		m.intentExpired.Add(float64(count))
	}
}

func (m *Metrics) FailedProvision(provider string) {
	if m != nil {
		m.failedProvision.WithLabelValues(provider).Inc()
	}
}

func (m *Metrics) PollSettled(provider string) {
	if m != nil {
		m.pollSettled.WithLabelValues(provider).Inc()
	}
}

func (m *Metrics) PollQuarantined(provider, kind string) {
	if m != nil {
		m.pollQuarantined.WithLabelValues(provider, kind).Inc()
	}
}

func (m *Metrics) PollError(provider string) {
	if m != nil {
		m.pollError.WithLabelValues(provider).Inc()
	}
}

func (m *Metrics) ObservePollLag(d time.Duration) {
	if m != nil {
		m.pollLag.Set(d.Seconds())
	}
}

func (m *Metrics) WebhookSigInvalid(provider string) {
	if m != nil {
		m.webhookSigBad.WithLabelValues(provider).Inc()
	}
}

func (m *Metrics) SlotExhausted() {
	if m != nil {
		m.slotExhausted.Inc()
	}
}

func (m *Metrics) PayoutState(state string) {
	if m != nil {
		m.payouts.WithLabelValues(state).Inc()
	}
}

func (m *Metrics) HotWalletDebit() {
	if m != nil {
		m.hotWalletDebit.Inc()
	}
}

func (m *Metrics) SetHotWalletBalance(balance string) {
	if m == nil {
		return
	}
	if v, err := strconv.ParseFloat(balance, 64); err == nil {
		m.hotWalletBalance.Set(v)
	}
}
