package domain

// SettleOutcome is the result class of the §5.5 settle-once decision.
type SettleOutcome string

const (
	OutcomeSettledNoop  SettleOutcome = "settled_noop"  // R0: already settled (webhook answers success)
	OutcomeTerminalNoop SettleOutcome = "terminal_noop" // R4: already quarantined
	OutcomeSettled      SettleOutcome = "settled"       // R1 exact match
	OutcomeQuarantined  SettleOutcome = "quarantined"   // R1 mismatch / R2 / R3
)

// SettleDecision is what must be persisted atomically with the outbox.
type SettleDecision struct {
	Outcome      SettleOutcome
	MismatchKind string // set when Outcome == OutcomeQuarantined
}

// DecideProviderPaid is the pure settle-once convergence point shared by
// webhook and poller (applyProviderPaid, payment_integration_spec §5.5):
//
//	R0 settled            -> SETTLED_NOOP
//	R1 created/processing -> exact decimal match ? settled : quarantine(underpay|overpay)
//	R2 expired            -> quarantine(late_after_expire)   [X13 new edge]
//	R3 failed_provision   -> quarantine(late_after_expire)
//	R4 mismatched         -> TERMINAL_NOOP
func DecideProviderPaid(state, expectedAmount, paidAmount string) SettleDecision {
	switch state {
	case IntentStateSettled:
		return SettleDecision{Outcome: OutcomeSettledNoop}
	case IntentStateMismatched:
		return SettleDecision{Outcome: OutcomeTerminalNoop}
	case IntentStateExpired, IntentStateFailedProvision:
		return SettleDecision{Outcome: OutcomeQuarantined, MismatchKind: MismatchLateAfterExpire}
	}
	// created | processing
	switch AmountCmp(paidAmount, expectedAmount) {
	case 0:
		return SettleDecision{Outcome: OutcomeSettled}
	case -1:
		return SettleDecision{Outcome: OutcomeQuarantined, MismatchKind: MismatchUnderpay}
	default:
		return SettleDecision{Outcome: OutcomeQuarantined, MismatchKind: MismatchOverpay}
	}
}
