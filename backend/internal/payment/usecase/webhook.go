package usecase

import (
	"context"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// ListQuery is the shared cursor/limit query for ops list reads.
type ListQuery struct {
	State  string
	Cursor *httpapi.Cursor
	Limit  int
}

// SettleWechat handles a signature-verified VMQ notify: payId reverse
// lookup -> settle-once with the reallyPrice raw literal (P2).
func (s *Service) SettleWechat(ctx context.Context, payID, reallyPrice, rawHash string) (domain.SettleOutcome, error) {
	if payID == "" || reallyPrice == "" {
		return "", domain.ErrValidation
	}
	result, err := s.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, payID, reallyPrice, "webhook", rawHash)
	if err != nil {
		return "", err
	}
	return result.Decision.Outcome, nil
}

// BTCPayEvent is the decoded webhook envelope subset the matrix needs
// (§2.4; payloads carry neither status nor paid amount — X7).
type BTCPayEvent struct {
	Type            string
	InvoiceID       string
	AfterExpiration bool
	PartiallyPaid   bool
	ManuallyMarked  bool
}

// HandleBTCPayEvent implements the §2.4 event matrix. Every settle or
// quarantine path re-reads the invoice (GetInvoice) for the
// authoritative paidAmount, then converges on the settle-once point.
func (s *Service) HandleBTCPayEvent(ctx context.Context, evt BTCPayEvent, rawHash string) error {
	if evt.InvoiceID == "" {
		return domain.ErrValidation
	}
	now := s.now().UTC()
	switch evt.Type {
	case "InvoiceCreated", "InvoicePaymentSettled":
		return nil
	case "InvoiceReceivedPayment":
		if !evt.AfterExpiration {
			_, err := s.repo.MarkProcessingByRef(ctx, domain.ProviderUSDTBTCPay, evt.InvoiceID, now)
			return err
		}
		return s.settleFromInvoice(ctx, evt.InvoiceID, rawHash, true)
	case "InvoiceProcessing":
		_, err := s.repo.MarkProcessingByRef(ctx, domain.ProviderUSDTBTCPay, evt.InvoiceID, now)
		return err
	case "InvoiceSettled":
		return s.settleFromInvoice(ctx, evt.InvoiceID, rawHash, false)
	case "InvoiceExpired":
		if !evt.PartiallyPaid {
			_, _, err := s.repo.ExpireIntentByRef(ctx, domain.ProviderUSDTBTCPay, evt.InvoiceID, now)
			return err
		}
		return s.settleFromInvoice(ctx, evt.InvoiceID, rawHash, false)
	case "InvoiceExpiredPaidPartial":
		return s.settleFromInvoice(ctx, evt.InvoiceID, rawHash, false)
	case "InvoicePaidAfterExpiration":
		return s.settleFromInvoice(ctx, evt.InvoiceID, rawHash, true)
	case "InvoiceInvalid":
		invoice, err := s.adapter.GetInvoice(ctx, evt.InvoiceID)
		if err != nil {
			return err
		}
		if invoice.PaidAmount != "" && domain.AmountCmp(invoice.PaidAmount, "0") > 0 {
			_, err := s.ApplyProviderPaid(ctx, domain.ProviderUSDTBTCPay, evt.InvoiceID, invoice.PaidAmount, "webhook", rawHash)
			return err
		}
		_, _, err = s.repo.ExpireIntentByRef(ctx, domain.ProviderUSDTBTCPay, evt.InvoiceID, now)
		return err
	default:
		return nil // everything-subscription: ignore unrelated events
	}
}

// settleFromInvoice re-reads the invoice and feeds paidAmount into the
// settle-once point. lateMirror first mirrors the provider-side expiry
// so a full-but-late payment lands in quarantine(late_after_expire),
// never in settled (§4.4: no silent settle after expiry).
func (s *Service) settleFromInvoice(ctx context.Context, invoiceID, rawHash string, lateMirror bool) error {
	invoice, err := s.adapter.GetInvoice(ctx, invoiceID)
	if err != nil {
		return err
	}
	if invoice.PaidAmount == "" || domain.AmountCmp(invoice.PaidAmount, "0") <= 0 {
		return nil
	}
	if lateMirror {
		if _, _, err := s.repo.ExpireIntentByRef(ctx, domain.ProviderUSDTBTCPay, invoiceID, s.now().UTC()); err != nil {
			return err
		}
	}
	_, err = s.ApplyProviderPaid(ctx, domain.ProviderUSDTBTCPay, invoiceID, invoice.PaidAmount, "webhook", rawHash)
	return err
}
