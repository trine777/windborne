package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/payment/repository"
	"github.com/windborne/backend/internal/shared/events"
)

func newService(t *testing.T) (*Service, *repository.Memory, *provider.Mock, *time.Time) {
	t.Helper()
	now := time.Date(2026, 6, 11, 8, 0, 0, 0, time.UTC)
	repo := repository.NewMemory()
	mock := provider.NewMock()
	mock.Now = func() time.Time { return now }
	svc := New(repo, mock, nil, Config{
		IntentTTLCNY:    5 * time.Minute,
		IntentTTLUSDT:   30 * time.Minute,
		FXUSDTCNY:       6,
		AmountLockGrace: 24 * time.Hour,
	}).WithClock(func() time.Time { return now })
	return svc, repo, mock, &now
}

func TestCreateIntentCNYHappyPath(t *testing.T) {
	svc, repo, _, _ := newService(t)
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-1", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	if intent.State != domain.IntentStateProcessing || intent.ProviderRef == "" || intent.ProviderOrderID == "" {
		t.Fatalf("intent = %#v", intent)
	}
	// CNY payId doubles as the official-rail out_trade_no: 6-32 chars,
	// charset [0-9A-Za-z_\-|*] (Native下单 API constraint).
	if n := len(intent.ProviderRef); n < 6 || n > 32 {
		t.Fatalf("payId %q is %d chars, want 6-32", intent.ProviderRef, n)
	}
	for _, r := range intent.ProviderRef {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_' || r == '-' || r == '|' || r == '*') {
			t.Fatalf("payId %q contains invalid out_trade_no char %q", intent.ProviderRef, r)
		}
	}
	if intent.PayInfo == nil || intent.PayInfo.PayAmount != "8.50" || intent.PayInfo.QR == "" {
		t.Fatalf("pay_info = %#v", intent.PayInfo)
	}
	if repo.HeldLocks() != 1 {
		t.Fatalf("held locks = %d, want 1 (CNY reallyPrice lock)", repo.HeldLocks())
	}
	if rows := repo.EventsOfType(events.EventPaymentIntentCreated); len(rows) != 1 {
		t.Fatalf("PaymentIntentCreated events = %d", len(rows))
	}
}

func TestCreateIntentCNYOfficialRailSkipsAmountLock(t *testing.T) {
	svc, repo, mock, _ := newService(t)
	mock.NoCNYAmountLock = true // official 微信支付 Native rail
	ctx := context.Background()

	// Two pending orders at the SAME amount must both provision: the
	// official rail disambiguates by out_trade_no, no amount lock.
	first, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-W1", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if err != nil || first.State != domain.IntentStateProcessing {
		t.Fatalf("first = %#v err=%v", first, err)
	}
	second, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-W2", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if err != nil || second.State != domain.IntentStateProcessing {
		t.Fatalf("second = %#v err=%v (official rail must allow same-amount concurrency)", second, err)
	}
	if repo.HeldLocks() != 0 {
		t.Fatalf("held locks = %d, want 0 (official rail skips amount lock)", repo.HeldLocks())
	}

	// Release path is lock-free safe: settling an official intent settles
	// cleanly even though there is no amount lock to release.
	res, err := svc.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, first.ProviderRef, "8.50", "webhook", "wh1")
	if err != nil || res.Decision.Outcome != domain.OutcomeSettled {
		t.Fatalf("settle official = %+v err=%v", res.Decision, err)
	}
}

func TestCreateIntentCNYVMQSameAmountIsExclusive(t *testing.T) {
	svc, repo, _, _ := newService(t) // mock defaults to V免签-like lock
	ctx := context.Background()

	first, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-V1", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if err != nil || first.State != domain.IntentStateProcessing {
		t.Fatalf("first = %#v err=%v", first, err)
	}
	// A second pending order at the same amount collides on the CNY lock.
	_, err = svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-V2", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if !errors.Is(err, domain.ErrProviderUnavailable) {
		t.Fatalf("second err = %v, want ErrProviderUnavailable (CNY lock exclusivity)", err)
	}
	if repo.HeldLocks() != 1 {
		t.Fatalf("held locks = %d, want 1 (only the first VMQ order holds it)", repo.HeldLocks())
	}
}

func TestCreateIntentUSDTDeltaSlots(t *testing.T) {
	svc, repo, _, _ := newService(t)
	ctx := context.Background()

	// 600 CNY / 6 = 100 USDT; consecutive intents take δ=1 then δ=2.
	first, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-A", ExpectedAmount: "600", Provider: domain.ProviderUSDTBTCPay})
	if err != nil || first.ExpectedAmount != "100.000001" {
		t.Fatalf("first = %#v err=%v", first, err)
	}
	second, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-B", ExpectedAmount: "600", Provider: domain.ProviderUSDTBTCPay})
	if err != nil || second.ExpectedAmount != "100.000002" {
		t.Fatalf("second = %#v err=%v", second, err)
	}

	// Settling the first releases its lock, but the 24h grace keeps the
	// δ=1 slot blocked: the third intent still lands on δ=3.
	if _, err := svc.ApplyProviderPaid(ctx, domain.ProviderUSDTBTCPay, first.ProviderRef, "100.000001", "webhook", "h1"); err != nil {
		t.Fatalf("settle first: %v", err)
	}
	third, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-C", ExpectedAmount: "600", Provider: domain.ProviderUSDTBTCPay})
	if err != nil || third.ExpectedAmount != "100.000003" {
		t.Fatalf("third = %#v err=%v (grace must block δ=1 reuse)", third, err)
	}
	if repo.HeldLocks() != 2 {
		t.Fatalf("held locks = %d, want 2", repo.HeldLocks())
	}
}

func TestCreateIntentIdempotentByOrderNo(t *testing.T) {
	svc, _, _, _ := newService(t)
	ctx := context.Background()
	input := CreateIntentInput{OrderNo: "ORD-IDEM", ExpectedAmount: "600", Provider: domain.ProviderUSDTBTCPay}

	first, err := svc.CreateIntent(ctx, input)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := svc.CreateIntent(ctx, input)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if second.IntentID != first.IntentID || second.ExpectedAmount != first.ExpectedAmount {
		t.Fatalf("replay = %#v, want %#v", second, first)
	}
}

func TestCreateIntentProviderFailureIsFailedProvision(t *testing.T) {
	svc, repo, mock, _ := newService(t)
	ctx := context.Background()
	mock.CreateInvoiceErr = errors.New("btcpay 503")

	_, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-FAIL", ExpectedAmount: "600", Provider: domain.ProviderUSDTBTCPay})
	if !errors.Is(err, domain.ErrProviderUnavailable) {
		t.Fatalf("err = %v, want ErrProviderUnavailable", err)
	}
	intent, err := repo.IntentByOrderNo(ctx, "ORD-FAIL")
	if err != nil {
		t.Fatalf("IntentByOrderNo: %v", err)
	}
	if intent.State != domain.IntentStateFailedProvision {
		t.Fatalf("state = %s, want failed_provision", intent.State)
	}
	if repo.HeldLocks() != 0 {
		t.Fatalf("held locks = %d, want 0 (released on failed_provision)", repo.HeldLocks())
	}
	// P5: failed_provision must NOT emit PaymentIntentExpired.
	if rows := repo.EventsOfType(events.EventPaymentIntentExpired); len(rows) != 0 {
		t.Fatalf("PaymentIntentExpired events = %d, want 0", len(rows))
	}
}

func TestSettleOnceIsIdempotent(t *testing.T) {
	svc, repo, _, _ := newService(t)
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-S", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}

	first, err := svc.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, intent.ProviderRef, "8.50", "webhook", "h1")
	if err != nil || first.Decision.Outcome != domain.OutcomeSettled {
		t.Fatalf("first apply = %+v err=%v", first.Decision, err)
	}
	second, err := svc.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, intent.ProviderRef, "8.50", "webhook", "h1")
	if err != nil || second.Decision.Outcome != domain.OutcomeSettledNoop {
		t.Fatalf("replay apply = %+v err=%v", second.Decision, err)
	}
	if rows := repo.EventsOfType(events.EventPaymentSettled); len(rows) != 1 {
		t.Fatalf("PaymentSettled events = %d, want exactly 1", len(rows))
	}
	if repo.HeldLocks() != 0 {
		t.Fatalf("held locks = %d, want 0 after settle", repo.HeldLocks())
	}
}

func TestSweepExpiresAndLatePaymentQuarantines(t *testing.T) {
	svc, repo, _, now := newService(t)
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-E", ExpectedAmount: "600", Provider: domain.ProviderUSDTBTCPay})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}

	*now = now.Add(31 * time.Minute) // past the 30m USDT TTL
	n, err := svc.SweepIntentsOnce(ctx)
	if err != nil || n != 1 {
		t.Fatalf("sweep = %d, %v", n, err)
	}
	if rows := repo.EventsOfType(events.EventPaymentIntentExpired); len(rows) != 1 {
		t.Fatalf("PaymentIntentExpired events = %d", len(rows))
	}
	if repo.HeldLocks() != 0 {
		t.Fatalf("held locks = %d, want 0 after expiry", repo.HeldLocks())
	}

	// Full payment arriving after expiry never settles silently (§4.4).
	result, err := svc.ApplyProviderPaid(ctx, domain.ProviderUSDTBTCPay, intent.ProviderRef, intent.ExpectedAmount, "webhook", "late")
	if err != nil {
		t.Fatalf("late apply: %v", err)
	}
	if result.Decision.Outcome != domain.OutcomeQuarantined || result.Decision.MismatchKind != domain.MismatchLateAfterExpire {
		t.Fatalf("late decision = %+v", result.Decision)
	}
}

func TestPollerSettlesLostVMQNotify(t *testing.T) {
	svc, repo, mock, _ := newService(t)
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-P", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	// State 2 = paid but notify failed: the poller is the only recovery.
	mock.MarkOrderPaid(intent.ProviderOrderID, "8.50")

	stats, err := svc.PollOnce(ctx)
	if err != nil {
		t.Fatalf("PollOnce: %v", err)
	}
	if stats.Settled != 1 || stats.Errors != 0 {
		t.Fatalf("stats = %+v", stats)
	}
	got, _ := repo.IntentByID(ctx, intent.IntentID)
	if got.State != domain.IntentStateSettled || got.PaidAmount != "8.50" {
		t.Fatalf("intent after poll = %#v", got)
	}
}

func TestPollerMirrorsVMQExpiry(t *testing.T) {
	svc, repo, mock, _ := newService(t)
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-PE", ExpectedAmount: "8.50", Provider: domain.ProviderWechatVMQ})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	mock.SetOrderState(intent.ProviderOrderID, -1)

	stats, err := svc.PollOnce(ctx)
	if err != nil || stats.Expired != 1 {
		t.Fatalf("stats = %+v err=%v", stats, err)
	}
	got, _ := repo.IntentByID(ctx, intent.IntentID)
	if got.State != domain.IntentStateExpired {
		t.Fatalf("intent after poll = %#v", got)
	}
}

func TestPollerQuarantinesBTCPayPaidLate(t *testing.T) {
	svc, repo, mock, _ := newService(t)
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-PL", ExpectedAmount: "600", Provider: domain.ProviderUSDTBTCPay})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	mock.SetInvoice(intent.ProviderRef, "Expired", "PaidLate", intent.ExpectedAmount)

	stats, err := svc.PollOnce(ctx)
	if err != nil || stats.Quarantined != 1 {
		t.Fatalf("stats = %+v err=%v", stats, err)
	}
	got, _ := repo.IntentByID(ctx, intent.IntentID)
	if got.State != domain.IntentStateMismatched || got.MismatchKind != domain.MismatchLateAfterExpire {
		t.Fatalf("intent after poll = %#v", got)
	}
}

func TestPayoutPreflightAndConfirmDebit(t *testing.T) {
	svc, repo, _, _ := newService(t)
	ctx := context.Background()
	repo.SeedDeposit("deposit-1", "100")

	payout, created, err := svc.CreatePayout(ctx, CreatePayoutInput{
		PayoutNo: "PO-1", AccountID: "acct-1", ToAddress: "Taddr", Amount: "60",
	})
	if err != nil || !created || payout.State != domain.PayoutStateRequested {
		t.Fatalf("payout = %#v created=%v err=%v", payout, created, err)
	}
	// Replay by payout_no returns the existing row.
	replay, created, err := svc.CreatePayout(ctx, CreatePayoutInput{
		PayoutNo: "PO-1", AccountID: "acct-1", ToAddress: "Taddr", Amount: "60",
	})
	if err != nil || created || replay.PayoutNo != "PO-1" {
		t.Fatalf("replay = %#v created=%v err=%v", replay, created, err)
	}
	// 100 - 60 in flight = 40 < 50.
	if _, _, err := svc.CreatePayout(ctx, CreatePayoutInput{
		PayoutNo: "PO-2", AccountID: "acct-1", ToAddress: "Taddr", Amount: "50",
	}); !errors.Is(err, domain.ErrInsufficientHotWallet) {
		t.Fatalf("preflight err = %v, want ErrInsufficientHotWallet", err)
	}

	confirmed, err := svc.ConfirmPayout(ctx, "PO-1", 19)
	if err != nil || confirmed.State != domain.PayoutStateConfirmed {
		t.Fatalf("confirm = %#v err=%v", confirmed, err)
	}
	// Debit lands once; replaying confirm stays idempotent.
	if _, err := svc.ConfirmPayout(ctx, "PO-1", 19); err != nil {
		t.Fatalf("confirm replay: %v", err)
	}
	available, err := repo.HotWalletAvailable(ctx)
	if err != nil || available != "40.000000" {
		t.Fatalf("available = %q err=%v", available, err)
	}
	if rows := repo.EventsOfType(events.EventPayoutConfirmed); len(rows) != 1 {
		t.Fatalf("PayoutConfirmed events = %d", len(rows))
	}
}
