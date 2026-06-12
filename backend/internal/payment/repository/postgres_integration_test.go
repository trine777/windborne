package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/shared/migraterunner"
)

// Integration tests run only against a real database:
//
//	TEST_PAYMENT_DB_URL=postgres://... go test ./internal/payment/repository/
func testRepo(t *testing.T) (*Postgres, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_PAYMENT_DB_URL")
	if url == "" {
		t.Skip("TEST_PAYMENT_DB_URL not set; skipping Postgres integration tests")
	}
	if err := migraterunner.Up(url, "payment"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	for _, table := range []string{
		"outbox", "idempotency_keys", "hot_wallet_ledger", "payouts", "amount_locks", "payment_intents",
	} {
		if _, err := pool.Exec(context.Background(), "DELETE FROM "+table); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
	return NewPostgres(pool), pool
}

func baseIntent(orderNo, provider string, now time.Time) domain.PaymentIntent {
	return domain.PaymentIntent{
		IntentID:       uuid.NewString(),
		OrderNo:        orderNo,
		Provider:       provider,
		ExpectedAmount: "8.50",
		State:          domain.IntentStateCreated,
		ExpiresAt:      now.Add(5 * time.Minute),
		CreatedAt:      now,
	}
}

func TestPGUSDTDeltaSlotAllocationAndGrace(t *testing.T) {
	repo, _ := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	first, err := repo.InsertIntentWithUSDTLock(ctx, baseIntent("ORD-U1", domain.ProviderUSDTBTCPay, now), "100.000000", 24*time.Hour)
	if err != nil || first.ExpectedAmount != "100.000001" {
		t.Fatalf("first = %#v err=%v", first, err)
	}
	second, err := repo.InsertIntentWithUSDTLock(ctx, baseIntent("ORD-U2", domain.ProviderUSDTBTCPay, now), "100.000000", 24*time.Hour)
	if err != nil || second.ExpectedAmount != "100.000002" {
		t.Fatalf("second = %#v err=%v", second, err)
	}

	// uq_intent_order replays surface as ErrDuplicate.
	dup := baseIntent("ORD-U1", domain.ProviderUSDTBTCPay, now)
	if _, err := repo.InsertIntentWithUSDTLock(ctx, dup, "100.000000", 24*time.Hour); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("dup err = %v, want ErrDuplicate", err)
	}

	// Expire the first: lock released, but the 24h grace still blocks
	// δ=1, so the next allocation takes δ=3.
	if _, changed, err := repo.ExpireIntent(ctx, first.IntentID, now); err != nil || !changed {
		t.Fatalf("expire = %v changed=%v", err, changed)
	}
	third, err := repo.InsertIntentWithUSDTLock(ctx, baseIntent("ORD-U3", domain.ProviderUSDTBTCPay, now), "100.000000", 24*time.Hour)
	if err != nil || third.ExpectedAmount != "100.000003" {
		t.Fatalf("third = %#v err=%v (grace must block δ=1)", third, err)
	}
}

func TestPGSettleOnceLifecycle(t *testing.T) {
	repo, pool := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	intent := baseIntent("ORD-S1", domain.ProviderWechatVMQ, now)
	if err := repo.InsertIntent(ctx, intent); err != nil {
		t.Fatalf("InsertIntent: %v", err)
	}
	finished, err := repo.FinishProvision(ctx, intent.IntentID, ProvisionUpdate{
		ProviderRef:     intent.IntentID + "-1",
		ProviderOrderID: "cloud-1",
		ExpectedAmount:  "8.51",
		ExpiresAt:       now.Add(5 * time.Minute),
		PayInfo:         domain.PayInfo{PayAmount: "8.51", QR: "wxp://x", ExpiresAt: now.Add(5 * time.Minute)},
		Attempts:        1,
		InsertCNYLock:   true,
	}, now)
	if err != nil || finished.State != domain.IntentStateProcessing || finished.ExpectedAmount != "8.51" {
		t.Fatalf("FinishProvision = %#v err=%v", finished, err)
	}
	lock, err := repo.IntentLock(ctx, intent.IntentID)
	if err != nil || lock == nil || lock.State != "held" || lock.Currency != domain.CurrencyCNY {
		t.Fatalf("lock = %#v err=%v", lock, err)
	}

	result, err := repo.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, finished.ProviderRef, "8.51", "webhook", "hash1", now)
	if err != nil || result.Decision.Outcome != domain.OutcomeSettled {
		t.Fatalf("apply = %+v err=%v", result.Decision, err)
	}
	replay, err := repo.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, finished.ProviderRef, "8.51", "webhook", "hash1", now)
	if err != nil || replay.Decision.Outcome != domain.OutcomeSettledNoop {
		t.Fatalf("replay = %+v err=%v", replay.Decision, err)
	}

	var settledEvents int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM outbox WHERE event_type = 'PaymentSettled'`).Scan(&settledEvents); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	if settledEvents != 1 {
		t.Fatalf("PaymentSettled outbox rows = %d, want 1", settledEvents)
	}
	lock, err = repo.IntentLock(ctx, intent.IntentID)
	if err != nil || lock == nil || lock.State != "released" {
		t.Fatalf("lock after settle = %#v err=%v", lock, err)
	}
}

func TestPGLateAfterExpireQuarantine(t *testing.T) {
	repo, _ := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	intent := baseIntent("ORD-L1", domain.ProviderWechatVMQ, now)
	if err := repo.InsertIntent(ctx, intent); err != nil {
		t.Fatalf("InsertIntent: %v", err)
	}
	if _, err := repo.FinishProvision(ctx, intent.IntentID, ProvisionUpdate{
		ProviderRef: intent.IntentID + "-1", ExpiresAt: now.Add(time.Minute),
		PayInfo: domain.PayInfo{PayAmount: "8.50"}, Attempts: 1, InsertCNYLock: true,
	}, now); err != nil {
		t.Fatalf("FinishProvision: %v", err)
	}
	if _, changed, err := repo.ExpireIntent(ctx, intent.IntentID, now); err != nil || !changed {
		t.Fatalf("expire = %v changed=%v", err, changed)
	}

	result, err := repo.ApplyProviderPaid(ctx, domain.ProviderWechatVMQ, intent.IntentID+"-1", "8.50", "webhook", "h", now)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if result.Decision.Outcome != domain.OutcomeQuarantined || result.Decision.MismatchKind != domain.MismatchLateAfterExpire {
		t.Fatalf("decision = %+v", result.Decision)
	}

	quarantined, err := repo.ListQuarantine(ctx, nil, 10)
	if err != nil || len(quarantined) != 1 {
		t.Fatalf("quarantine = %d err=%v", len(quarantined), err)
	}
	reviewed, err := repo.MarkReviewed(ctx, intent.IntentID, now)
	if err != nil || reviewed.ReviewedAt == nil {
		t.Fatalf("MarkReviewed = %#v err=%v", reviewed, err)
	}
}

func TestPGPayoutPreflightAndConfirmDebit(t *testing.T) {
	repo, pool := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	accountID := "00000000-0000-7000-8000-000000000001"

	if _, err := pool.Exec(ctx,
		`INSERT INTO hot_wallet_ledger (id, ref_no, kind, delta) VALUES ($1, 'deposit-1', 'deposit', 100)`,
		uuid.NewString()); err != nil {
		t.Fatalf("seed deposit: %v", err)
	}

	payout, created, err := repo.InsertPayout(ctx, domain.Payout{
		PayoutNo: "PO-1", AccountID: accountID, ToAddress: "Taddr", Amount: "60",
	}, now)
	if err != nil || !created || payout.State != domain.PayoutStateRequested {
		t.Fatalf("payout = %#v created=%v err=%v", payout, created, err)
	}
	if _, created, err := repo.InsertPayout(ctx, domain.Payout{
		PayoutNo: "PO-1", AccountID: accountID, ToAddress: "Taddr", Amount: "60",
	}, now); err != nil || created {
		t.Fatalf("replay created=%v err=%v", created, err)
	}
	if _, _, err := repo.InsertPayout(ctx, domain.Payout{
		PayoutNo: "PO-2", AccountID: accountID, ToAddress: "Taddr", Amount: "50",
	}, now); !errors.Is(err, domain.ErrInsufficientHotWallet) {
		t.Fatalf("preflight err = %v, want ErrInsufficientHotWallet", err)
	}

	confirmed, changed, err := repo.ConfirmPayout(ctx, "PO-1", 19, now)
	if err != nil || !changed || confirmed.State != domain.PayoutStateConfirmed {
		t.Fatalf("confirm = %#v changed=%v err=%v", confirmed, changed, err)
	}
	if _, changed, err := repo.ConfirmPayout(ctx, "PO-1", 19, now); err != nil || changed {
		t.Fatalf("confirm replay changed=%v err=%v", changed, err)
	}
	available, err := repo.HotWalletAvailable(ctx)
	if err != nil || available != "40.00" {
		t.Fatalf("available = %q err=%v", available, err)
	}
	if _, err := repo.FreezePayout(ctx, "PO-1", "sus", now); !errors.Is(err, domain.ErrStateConflict) {
		t.Fatalf("freeze-after-confirm err = %v, want ErrStateConflict", err)
	}
}
