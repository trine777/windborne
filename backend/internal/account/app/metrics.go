// Domain metrics per observability_spec §1.2 (account table). Label
// closed sets are literal; the shared registry carries the cross-cutting
// set (§1.0) including idempotent_replay_total.
package app

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/windborne/backend/internal/shared/metrics"
)

type Metrics struct {
	Reservations              *prometheus.CounterVec // kind, result=reserved|insufficient|no_free_quota
	Commits                   *prometheus.CounterVec // kind, result=committed|not_held|unknown
	Releases                  *prometheus.CounterVec // kind, cause=forge_fail|ttl_sweep|abandon|operator
	CreditTotal               prometheus.Counter
	LateCommitRejected        prometheus.Counter
	RefreshReuse              prometheus.Counter
	LoginFailures             *prometheus.CounterVec // reason=bad_credentials|locked|suspended|nonce_replay
	Lockouts                  prometheus.Counter
	Registrations             *prometheus.CounterVec // provider=account|wallet
	ResetMailFailures         prometheus.Counter
	LedgerInvariantViolations prometheus.Gauge

	shared *metrics.Registry // nil in unit tests
}

func newMetrics() *Metrics {
	return &Metrics{
		Reservations: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "wallet_reservations_total",
			Help: "Wallet reserve outcomes.",
		}, []string{"kind", "result"}),
		Commits: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "wallet_commits_total",
			Help: "Wallet commit outcomes.",
		}, []string{"kind", "result"}),
		Releases: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "wallet_releases_total",
			Help: "Wallet release outcomes by cause.",
		}, []string{"kind", "cause"}),
		CreditTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "wallet_credit_total",
			Help: "Successful fulfilment credits.",
		}),
		LateCommitRejected: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "late_commit_rejected_total",
			Help: "Commit attempts rejected by the terminal-state guard.",
		}),
		RefreshReuse: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "refresh_reuse_total",
			Help: "Refresh token reuse detections (family revoked).",
		}),
		LoginFailures: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "auth_login_failures_total",
			Help: "Login failures by reason.",
		}, []string{"reason"}),
		Lockouts: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "auth_lockouts_total",
			Help: "Login lockouts triggered.",
		}),
		Registrations: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "auth_registrations_total",
			Help: "Successful registrations by provider.",
		}, []string{"provider"}),
		ResetMailFailures: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "account_reset_mail_failures_total",
			Help: "Password-reset mail delivery failures (response stays 200, S11.2).",
		}),
		LedgerInvariantViolations: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "ledger_invariant_violations",
			Help: "Accounts violating the ledger invariant (last audit round).",
		}),
	}
}

// NewMetrics registers the account domain metrics on the shared
// per-service registry.
func NewMetrics(reg *metrics.Registry) *Metrics {
	m := newMetrics()
	m.shared = reg
	reg.MustRegister(
		m.Reservations, m.Commits, m.Releases, m.CreditTotal,
		m.LateCommitRejected, m.RefreshReuse, m.LoginFailures,
		m.Lockouts, m.Registrations, m.ResetMailFailures,
		m.LedgerInvariantViolations,
	)
	return m
}

// NewTestMetrics returns unregistered collectors for unit tests.
func NewTestMetrics() *Metrics { return newMetrics() }

// IdempotentReplay records a dedup-floor replay returning a prior fact.
func (m *Metrics) IdempotentReplay(endpoint string) {
	if m.shared != nil {
		m.shared.IdempotentReplayTotal.WithLabelValues(m.shared.Service, endpoint).Inc()
	}
}

// JobRan marks one background job round on the shared sentinel gauge.
func (m *Metrics) JobRan(job string) {
	if m.shared != nil {
		m.shared.JobRan(job)
	}
}
