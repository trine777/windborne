package usecase

import (
	"context"
	"math/big"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/payment/provider"
)

const (
	pollBatchSize  = 50
	lateWatchHours = 24 * time.Hour // BTCPay monitoringExpiration window
)

// PollStats summarises one provider_poll_reconciler round (§5 P3:
// webhooks accelerate, the poller is the floor).
type PollStats struct {
	Scanned     int
	Settled     int
	Quarantined int
	Expired     int
	Errors      int
}

// PollOnce scans created/processing intents (main face) plus expired
// USDT intents inside the 24h late window (watch face), querying the
// provider and converging on the same settle-once point as webhooks.
func (s *Service) PollOnce(ctx context.Context) (PollStats, error) {
	start := s.now()
	var stats PollStats

	candidates, err := s.repo.PollCandidates(ctx, pollBatchSize)
	if err != nil {
		return stats, err
	}
	for _, intent := range candidates {
		stats.Scanned++
		switch intent.Provider {
		case domain.ProviderWechatVMQ:
			s.pollVMQ(ctx, intent, &stats)
		case domain.ProviderUSDTBTCPay:
			s.pollBTCPay(ctx, intent, &stats)
		case domain.ProviderUSDTBSC:
			s.pollBSC(ctx, intent, &stats)
		}
	}

	late, err := s.repo.LateWatchCandidates(ctx, s.now().UTC(), lateWatchHours, pollBatchSize)
	if err != nil {
		return stats, err
	}
	for _, intent := range late {
		stats.Scanned++
		if intent.Provider == domain.ProviderUSDTBSC {
			s.pollBSCLateWatch(ctx, intent, &stats)
		} else {
			s.pollLateWatch(ctx, intent, &stats)
		}
	}

	s.metrics.ObservePollLag(time.Since(start))
	return stats, nil
}

// pollVMQ: getOrder state 1|2 means paid (state 2 = paid but notify
// failed — the main loss mode V免签 never retries); -1 mirrors expiry.
func (s *Service) pollVMQ(ctx context.Context, intent domain.PaymentIntent, stats *PollStats) {
	if intent.ProviderOrderID == "" {
		return
	}
	status, err := s.adapter.GetOrder(ctx, intent.ProviderOrderID)
	if err != nil {
		s.metrics.PollError(domain.ProviderWechatVMQ)
		stats.Errors++
		return
	}
	switch {
	case status.Paid():
		result, err := s.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, intent.ProviderRef, status.ReallyPrice, "poll", "")
		if err != nil {
			stats.Errors++
			return
		}
		countOutcome(result.Decision.Outcome, stats)
	case status.State == -1:
		if _, changed, err := s.repo.ExpireIntent(ctx, intent.IntentID, s.now().UTC()); err == nil && changed {
			s.metrics.IntentExpired(1)
			stats.Expired++
		}
	}
}

// pollBTCPay implements the §5.4 status/additionalStatus matrix.
func (s *Service) pollBTCPay(ctx context.Context, intent domain.PaymentIntent, stats *PollStats) {
	invoice, err := s.adapter.GetInvoice(ctx, intent.ProviderRef)
	if err != nil {
		s.metrics.PollError(domain.ProviderUSDTBTCPay)
		stats.Errors++
		return
	}
	now := s.now().UTC()
	apply := func(lateMirror bool) {
		if invoice.PaidAmount == "" || domain.AmountCmp(invoice.PaidAmount, "0") <= 0 {
			return
		}
		if lateMirror {
			if _, changed, err := s.repo.ExpireIntent(ctx, intent.IntentID, now); err == nil && changed {
				s.metrics.IntentExpired(1)
			}
		}
		result, err := s.ApplyProviderPaid(ctx, domain.ProviderUSDTBTCPay, intent.ProviderRef, invoice.PaidAmount, "poll", "")
		if err != nil {
			stats.Errors++
			return
		}
		countOutcome(result.Decision.Outcome, stats)
	}

	switch invoice.Status {
	case "Settled":
		apply(false)
	case "Processing":
		_, _ = s.repo.MarkProcessingByRef(ctx, domain.ProviderUSDTBTCPay, intent.ProviderRef, now)
	case "Expired":
		switch invoice.AdditionalStatus {
		case "PaidPartial":
			apply(false) // intent still in-flight -> underpay
		case "PaidLate":
			apply(true) // mirror expiry first -> late_after_expire
		default:
			if _, changed, err := s.repo.ExpireIntent(ctx, intent.IntentID, now); err == nil && changed {
				s.metrics.IntentExpired(1)
				stats.Expired++
			}
		}
	case "Invalid":
		if invoice.PaidAmount != "" && domain.AmountCmp(invoice.PaidAmount, "0") > 0 {
			apply(false)
		} else if _, changed, err := s.repo.ExpireIntent(ctx, intent.IntentID, now); err == nil && changed {
			s.metrics.IntentExpired(1)
			stats.Expired++
		}
	}
	// "New" (incl. PaidPartial before expiry): no-op, wait for top-up or expiry.
}

// pollBSC is the BEP-20 USDT watcher for one in-flight intent: list
// finality-confirmed Transfer events to the intent's exclusive deposit
// address since the provisioning scan floor, sum them, and converge on
// the same settle-once point. Tolerance matches the TRON rail: exact
// decimal equality settles; overpay quarantines immediately; a partial
// total waits for top-up until the TTL sweep expires the intent (the
// late watch then quarantines whatever arrived — no funds are dropped).
func (s *Service) pollBSC(ctx context.Context, intent domain.PaymentIntent, stats *PollStats) {
	paid, ok := s.bscConfirmedTotal(ctx, intent, stats)
	if !ok || paid == "" {
		return
	}
	if domain.AmountCmp(paid, intent.ExpectedAmount) < 0 {
		return // partial: wait for top-up or expiry
	}
	result, err := s.ApplyProviderPaid(ctx, domain.ProviderUSDTBSC, intent.ProviderRef, paid, "poll", "")
	if err != nil {
		stats.Errors++
		return
	}
	countOutcome(result.Decision.Outcome, stats)
}

// pollBSCLateWatch mirrors pollLateWatch for the self-hosted rail: any
// confirmed funds on an already-expired intent's address converge to
// quarantine(late_after_expire).
func (s *Service) pollBSCLateWatch(ctx context.Context, intent domain.PaymentIntent, stats *PollStats) {
	paid, ok := s.bscConfirmedTotal(ctx, intent, stats)
	if !ok || paid == "" {
		return
	}
	result, err := s.ApplyProviderPaid(ctx, domain.ProviderUSDTBSC, intent.ProviderRef, paid, "poll", "")
	if err != nil {
		stats.Errors++
		return
	}
	countOutcome(result.Decision.Outcome, stats)
}

// bscConfirmedTotal sums Transfer events to the intent's deposit address
// in [from_block, tip-(confirmations-1)]. Returns ("", true) when nothing
// confirmed yet and ok=false on chain/RPC errors or missing pay_info.
func (s *Service) bscConfirmedTotal(ctx context.Context, intent domain.PaymentIntent, stats *PollStats) (string, bool) {
	if s.bsc == nil || intent.PayInfo == nil || intent.PayInfo.Address == "" {
		return "", false
	}
	tip, err := s.bsc.BlockNumber(ctx)
	if err != nil {
		s.metrics.PollError(domain.ProviderUSDTBSC)
		stats.Errors++
		return "", false
	}
	confirmations := uint64(s.cfg.BSCConfirmations)
	if tip < confirmations {
		return "", true
	}
	confirmedTo := tip - (confirmations - 1)
	if confirmedTo < intent.PayInfo.FromBlock {
		return "", true
	}
	transfers, err := s.bsc.USDTTransfersTo(ctx, intent.PayInfo.Address, intent.PayInfo.FromBlock, confirmedTo)
	if err != nil {
		s.metrics.PollError(domain.ProviderUSDTBSC)
		stats.Errors++
		return "", false
	}
	total := new(big.Int)
	for _, t := range transfers {
		if t.Value != nil && t.Value.Sign() > 0 {
			total.Add(total, t.Value)
		}
	}
	if total.Sign() <= 0 {
		return "", true
	}
	return provider.FormatUnits(total, provider.BSCUSDTDecimals), true
}

// pollLateWatch re-reads already-expired USDT intents inside the 24h
// window; any recorded payment converges to quarantine(late_after_expire).
func (s *Service) pollLateWatch(ctx context.Context, intent domain.PaymentIntent, stats *PollStats) {
	invoice, err := s.adapter.GetInvoice(ctx, intent.ProviderRef)
	if err != nil {
		s.metrics.PollError(domain.ProviderUSDTBTCPay)
		stats.Errors++
		return
	}
	if invoice.PaidAmount == "" || domain.AmountCmp(invoice.PaidAmount, "0") <= 0 {
		return
	}
	result, err := s.ApplyProviderPaid(ctx, domain.ProviderUSDTBTCPay, intent.ProviderRef, invoice.PaidAmount, "poll", "")
	if err != nil {
		stats.Errors++
		return
	}
	countOutcome(result.Decision.Outcome, stats)
}

func countOutcome(outcome domain.SettleOutcome, stats *PollStats) {
	switch outcome {
	case domain.OutcomeSettled:
		stats.Settled++
	case domain.OutcomeQuarantined:
		stats.Quarantined++
	}
}
