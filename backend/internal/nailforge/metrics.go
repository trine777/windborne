package nailforge

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/windborne/backend/internal/shared/metrics"
)

// Rejection reason closed set (observability_spec §1.6
// forge_jobs_rejected_total).
const (
	RejectTokenGateL0         = "token_gate_l0"
	RejectInsufficientCredits = "insufficient_credits"
	RejectIntentTooLong       = "intent_too_long"
	RejectTooManySessions     = "too_many_sessions"
	RejectQueueSaturated      = "queue_saturated"
	RejectAcceptTimeout       = "accept_timeout"
)

// Metrics is the nailforge-control domain metric set (observability_spec
// §1.6). A zero-value Metrics (no registry) is a safe no-op for tests.
type Metrics struct {
	jobsTotal          *prometheus.CounterVec
	jobsRejectedTotal  *prometheus.CounterVec
	tokenGateRejected  *prometheus.CounterVec
	assetDownloads     *prometheus.CounterVec
	skillsForgedTotal  prometheus.Counter
	skillsPublished    prometheus.Counter
	orphanCommitIntent prometheus.Gauge
	acceptanceTotal    *prometheus.CounterVec
	materialsSearch    *prometheus.CounterVec
	materialGaps       *prometheus.CounterVec
	materialReviews    *prometheus.CounterVec
	attachments        *prometheus.CounterVec
	clarifyTurns       *prometheus.CounterVec
	decompositionGate  *prometheus.CounterVec
}

func NewMetrics(reg *metrics.Registry) *Metrics {
	m := &Metrics{
		jobsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_jobs_total", Help: "Forge jobs reaching a terminal status.",
		}, []string{"result"}),
		jobsRejectedTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_jobs_rejected_total", Help: "Acceptance rejections by reason.",
		}, []string{"reason"}),
		tokenGateRejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_token_gate_rejected_total", Help: "Token gate rejections by gate level.",
		}, []string{"gate"}),
		assetDownloads: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "asset_downloads_total", Help: "Owner artifact retrievals.",
		}, []string{"path", "result"}),
		skillsForgedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "skills_forged_total", Help: "Skills landed by the engrave chain.",
		}),
		skillsPublished: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "skills_published_total", Help: "Successful skill publishes.",
		}),
		orphanCommitIntent: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "forge_orphan_commit_intents", Help: "Unlanded commit intents past ENGRAVE_GRACE.",
		}),
		acceptanceTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_acceptance_total", Help: "Final acceptance verdicts (incl. commit_blocked pre-charge gate hits).",
		}, []string{"result"}),
		materialsSearch: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_materials_search_total", Help: "Materials-yard retrievals by hit class.",
		}, []string{"result"}),
		materialGaps: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_material_gaps_total", Help: "Quality-source gaps reported by the confirm supervisor, by domain.",
		}, []string{"domain"}),
		materialReviews: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_material_reviews_total", Help: "Owner review verdicts on yard ore.",
		}, []string{"result"}),
		attachments: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_attachments_total", Help: "Forge intake attachments by event (uploaded/bound).",
		}, []string{"event"}),
		clarifyTurns: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_clarify_turns_total", Help: "Intent-clarify turns by event (raised/answered/skipped/expired).",
		}, []string{"event"}),
		decompositionGate: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "forge_decomposition_gate_total", Help: "Decomposition selection-gate events (auto/raised/decided/insufficient/expired).",
		}, []string{"event"}),
	}
	if reg != nil {
		reg.MustRegister(m.jobsTotal, m.jobsRejectedTotal, m.tokenGateRejected,
			m.assetDownloads, m.skillsForgedTotal, m.skillsPublished, m.orphanCommitIntent,
			m.acceptanceTotal, m.materialsSearch, m.materialGaps, m.materialReviews,
			m.attachments, m.clarifyTurns, m.decompositionGate)
	}
	return m
}

func (m *Metrics) JobTerminal(result string) {
	if m == nil || m.jobsTotal == nil {
		return
	}
	m.jobsTotal.WithLabelValues(result).Inc()
}

func (m *Metrics) JobRejected(reason string) {
	if m == nil || m.jobsRejectedTotal == nil {
		return
	}
	m.jobsRejectedTotal.WithLabelValues(reason).Inc()
	m.jobsTotal.WithLabelValues(StatusRejected).Inc()
}

func (m *Metrics) TokenGateRejected(gate string) {
	if m == nil || m.tokenGateRejected == nil {
		return
	}
	m.tokenGateRejected.WithLabelValues(gate).Inc()
}

func (m *Metrics) OwnerDownload(result string) {
	if m == nil || m.assetDownloads == nil {
		return
	}
	m.assetDownloads.WithLabelValues("owner", result).Inc()
}

func (m *Metrics) SkillForged() {
	if m == nil || m.skillsForgedTotal == nil {
		return
	}
	m.skillsForgedTotal.Inc()
}

func (m *Metrics) SkillPublished() {
	if m == nil || m.skillsPublished == nil {
		return
	}
	m.skillsPublished.Inc()
}

func (m *Metrics) SetOrphanIntents(n int) {
	if m == nil || m.orphanCommitIntent == nil {
		return
	}
	m.orphanCommitIntent.Set(float64(n))
}

func (m *Metrics) AcceptanceVerdict(result string) {
	if m == nil || m.acceptanceTotal == nil {
		return
	}
	m.acceptanceTotal.WithLabelValues(result).Inc()
}

func (m *Metrics) MaterialsSearch(result string) {
	if m == nil || m.materialsSearch == nil {
		return
	}
	m.materialsSearch.WithLabelValues(result).Inc()
}

func (m *Metrics) MaterialGapReported(domain string) {
	if m == nil || m.materialGaps == nil {
		return
	}
	m.materialGaps.WithLabelValues(domain).Inc()
}

func (m *Metrics) MaterialReviewed(result string) {
	if m == nil || m.materialReviews == nil {
		return
	}
	m.materialReviews.WithLabelValues(result).Inc()
}

func (m *Metrics) AttachmentUploaded() {
	if m == nil || m.attachments == nil {
		return
	}
	m.attachments.WithLabelValues("uploaded").Inc()
}

func (m *Metrics) AttachmentsBound(n int) {
	if m == nil || m.attachments == nil {
		return
	}
	m.attachments.WithLabelValues("bound").Add(float64(n))
}

func (m *Metrics) ClarifyTurn(event string) {
	if m == nil || m.clarifyTurns == nil {
		return
	}
	m.clarifyTurns.WithLabelValues(event).Inc()
}

func (m *Metrics) DecompositionGate(event string) {
	if m == nil || m.decompositionGate == nil {
		return
	}
	m.decompositionGate.WithLabelValues(event).Inc()
}
