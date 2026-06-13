package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/payment/repository"
	"github.com/windborne/backend/internal/shared/events"
)

// bscStub fakes the chain port: a settable tip plus transfers per address.
type bscStub struct {
	mu        sync.Mutex
	tip       uint64
	tipErr    error
	transfers map[string][]provider.ERC20Transfer
}

func (s *bscStub) BlockNumber(context.Context) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tip, s.tipErr
}

func (s *bscStub) USDTTransfersTo(_ context.Context, addr string, fromBlock, toBlock uint64) ([]provider.ERC20Transfer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []provider.ERC20Transfer
	for _, t := range s.transfers[addr] {
		if t.BlockNumber >= fromBlock && t.BlockNumber <= toBlock {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *bscStub) addTransfer(addr, amountWei string, block uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, _ := new(big.Int).SetString(amountWei, 10)
	if s.transfers == nil {
		s.transfers = make(map[string][]provider.ERC20Transfer)
	}
	s.transfers[addr] = append(s.transfers[addr], provider.ERC20Transfer{
		To: addr, Value: v, BlockNumber: block,
	})
}

// usdtWei converts a 6dp USDT decimal string to 18-decimal raw units.
func usdtWei(t *testing.T, amount string) string {
	t.Helper()
	intPart, frac, _ := strings.Cut(amount, ".")
	for len(frac) < 18 {
		frac += "0"
	}
	v, ok := new(big.Int).SetString(intPart+frac[:18], 10)
	if !ok {
		t.Fatalf("bad amount %q", amount)
	}
	return v.String()
}

func newBSCService(t *testing.T, pool []string) (*Service, *repository.Memory, *bscStub, *time.Time) {
	t.Helper()
	now := time.Date(2026, 6, 12, 8, 0, 0, 0, time.UTC)
	repo := repository.NewMemory()
	chain := &bscStub{tip: 1000}
	svc := New(repo, provider.NewMock(), nil, Config{
		IntentTTLCNY:     5 * time.Minute,
		IntentTTLUSDT:    30 * time.Minute,
		FXUSDTCNY:        6,
		AmountLockGrace:  24 * time.Hour,
		BSCAddresses:     pool,
		BSCConfirmations: 15,
	}).WithClock(func() time.Time { return now }).WithBSC(chain)
	return svc, repo, chain, &now
}

func TestCreateIntentBSCProvisionsAddressAndScanFloor(t *testing.T) {
	pool := []string{"0xaaa0000000000000000000000000000000000001", "0xaaa0000000000000000000000000000000000002"}
	svc, repo, _, _ := newBSCService(t, pool)
	ctx := context.Background()

	first, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-B1", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	if first.State != domain.IntentStateProcessing || first.ProviderRef != first.IntentID {
		t.Fatalf("intent = %#v (provider_ref must be intent_id)", first)
	}
	if first.ExpectedAmount != "100.000001" {
		t.Fatalf("expected = %s, want 100.000001 (same δ discipline as TRON rail)", first.ExpectedAmount)
	}
	pi := first.PayInfo
	if pi == nil || pi.Chain != "bsc" || pi.Address != pool[0] || pi.PayAmount != "100.000001" {
		t.Fatalf("pay_info = %#v", pi)
	}
	if pi.FromBlock != 990 { // tip 1000 - 10 cushion
		t.Fatalf("from_block = %d, want 990", pi.FromBlock)
	}

	// Second in-flight intent must get a different pool address.
	second, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-B2", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if second.PayInfo.Address != pool[1] {
		t.Fatalf("second address = %s, want %s (exclusive allocation)", second.PayInfo.Address, pool[1])
	}

	// Pool exhausted -> busy (503 semantics shared with δ exhaustion).
	_, err = svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-B3", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if !errors.Is(err, domain.ErrAmountSlotExhausted) {
		t.Fatalf("err = %v, want ErrAmountSlotExhausted on pool exhaustion", err)
	}

	// Settling the first releases its address for reuse.
	if _, err := svc.ApplyProviderPaid(ctx, domain.ProviderUSDTBSC, first.ProviderRef, "100.000001", "poll", ""); err != nil {
		t.Fatalf("settle: %v", err)
	}
	third, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-B4", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if err != nil || third.PayInfo.Address != pool[0] {
		t.Fatalf("third = %#v err=%v, want released address %s", third.PayInfo, err, pool[0])
	}
	if rows := repo.EventsOfType(events.EventPaymentIntentCreated); len(rows) != 3 {
		t.Fatalf("PaymentIntentCreated events = %d, want 3", len(rows))
	}
}

func TestCreateIntentBSCDisabledIs503(t *testing.T) {
	svc, _, _, _ := newService(t) // no WithBSC, no pool
	_, err := svc.CreateIntent(context.Background(), CreateIntentInput{OrderNo: "ORD-OFF", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if !errors.Is(err, domain.ErrProviderUnavailable) {
		t.Fatalf("err = %v, want ErrProviderUnavailable when rail not configured", err)
	}
}

func TestCreateIntentBSCRPCFailureIsFailedProvision(t *testing.T) {
	svc, repo, chain, _ := newBSCService(t, []string{"0xaaa0000000000000000000000000000000000001"})
	chain.tipErr = errors.New("rpc down")

	_, err := svc.CreateIntent(context.Background(), CreateIntentInput{OrderNo: "ORD-RPC", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if !errors.Is(err, domain.ErrProviderUnavailable) {
		t.Fatalf("err = %v, want ErrProviderUnavailable", err)
	}
	intent, err := repo.IntentByOrderNo(context.Background(), "ORD-RPC")
	if err != nil || intent.State != domain.IntentStateFailedProvision {
		t.Fatalf("intent = %#v err=%v, want failed_provision", intent, err)
	}
	if repo.HeldLocks() != 0 {
		t.Fatalf("held locks = %d, want 0 (δ slot released)", repo.HeldLocks())
	}
}

func TestPollerBSCSettlesAfterConfirmations(t *testing.T) {
	addr := "0xaaa0000000000000000000000000000000000001"
	svc, repo, chain, _ := newBSCService(t, []string{addr})
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-W1", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	// Exact-amount transfer lands at block 1005.
	chain.addTransfer(addr, usdtWei(t, intent.ExpectedAmount), 1005)

	// Tip 1010: only 6 confirmations — must NOT settle yet.
	chain.tip = 1010
	if _, err := svc.PollOnce(ctx); err != nil {
		t.Fatalf("PollOnce: %v", err)
	}
	if got, _ := repo.IntentByID(ctx, intent.IntentID); got.State != domain.IntentStateProcessing {
		t.Fatalf("state = %s, want processing before 15 confirmations", got.State)
	}

	// Tip 1019: 15 confirmations (1019-1005+1) — settles.
	chain.tip = 1019
	stats, err := svc.PollOnce(ctx)
	if err != nil || stats.Settled != 1 {
		t.Fatalf("stats = %+v err=%v, want 1 settled", stats, err)
	}
	got, _ := repo.IntentByID(ctx, intent.IntentID)
	if got.State != domain.IntentStateSettled {
		t.Fatalf("state = %s, want settled", got.State)
	}
	if rows := repo.EventsOfType(events.EventPaymentSettled); len(rows) != 1 {
		t.Fatalf("PaymentSettled events = %d, want 1", len(rows))
	}
}

func TestPollerBSCOverpayQuarantines(t *testing.T) {
	addr := "0xaaa0000000000000000000000000000000000001"
	svc, repo, chain, _ := newBSCService(t, []string{addr})
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-W2", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	chain.addTransfer(addr, usdtWei(t, "150.000000"), 1005)
	chain.tip = 1019

	stats, err := svc.PollOnce(ctx)
	if err != nil || stats.Quarantined != 1 {
		t.Fatalf("stats = %+v err=%v, want 1 quarantined", stats, err)
	}
	got, _ := repo.IntentByID(ctx, intent.IntentID)
	if got.State != domain.IntentStateMismatched || got.MismatchKind != domain.MismatchOverpay {
		t.Fatalf("intent = %s/%s, want mismatched/overpay", got.State, got.MismatchKind)
	}
}

func TestPollerBSCPartialWaitsThenLateWatchQuarantines(t *testing.T) {
	addr := "0xaaa0000000000000000000000000000000000001"
	svc, repo, chain, now := newBSCService(t, []string{addr})
	ctx := context.Background()

	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-W3", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	// Partial payment (50 of ~100): the watcher waits for a top-up.
	chain.addTransfer(addr, usdtWei(t, "50.000000"), 1005)
	chain.tip = 1019
	if _, err := svc.PollOnce(ctx); err != nil {
		t.Fatalf("PollOnce: %v", err)
	}
	if got, _ := repo.IntentByID(ctx, intent.IntentID); got.State != domain.IntentStateProcessing {
		t.Fatalf("state = %s, want processing (partial waits)", got.State)
	}

	// TTL passes: the sweep expires the intent, then the late watch
	// converges the stranded funds to quarantine(late_after_expire).
	*now = now.Add(31 * time.Minute)
	if _, err := svc.SweepIntentsOnce(ctx); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	stats, err := svc.PollOnce(ctx)
	if err != nil || stats.Quarantined != 1 {
		t.Fatalf("stats = %+v err=%v, want 1 quarantined via late watch", stats, err)
	}
	got, _ := repo.IntentByID(ctx, intent.IntentID)
	if got.State != domain.IntentStateMismatched || got.MismatchKind != domain.MismatchLateAfterExpire {
		t.Fatalf("intent = %s/%s, want mismatched/late_after_expire", got.State, got.MismatchKind)
	}
}

// TestBSCIntegrationMockRPC drives the full loop against a mock JSON-RPC
// server through the real provider.BSC client: intent -> on-chain
// Transfer event -> watcher poll -> PaymentSettled outbox event.
func TestBSCIntegrationMockRPC(t *testing.T) {
	addr := "0xaaa0000000000000000000000000000000000001"
	var (
		mu   sync.Mutex
		tip  uint64 = 1000
		logs []map[string]any
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Method string `json:"method"`
		}
		_ = json.Unmarshal(body, &req)
		mu.Lock()
		defer mu.Unlock()
		var result any
		switch req.Method {
		case "eth_blockNumber":
			result = "0x" + new(big.Int).SetUint64(tip).Text(16)
		case "eth_getLogs":
			result = logs
		default:
			t.Errorf("unexpected rpc method %s", req.Method)
			result = nil
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer srv.Close()

	now := time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC)
	repo := repository.NewMemory()
	svc := New(repo, provider.NewMock(), nil, Config{
		IntentTTLCNY:     5 * time.Minute,
		IntentTTLUSDT:    30 * time.Minute,
		FXUSDTCNY:        6,
		AmountLockGrace:  24 * time.Hour,
		BSCAddresses:     []string{addr},
		BSCConfirmations: 15,
	}).WithClock(func() time.Time { return now }).WithBSC(provider.NewBSC(srv.URL, ""))

	ctx := context.Background()
	intent, err := svc.CreateIntent(ctx, CreateIntentInput{OrderNo: "ORD-INT", ExpectedAmount: "600", Provider: domain.ProviderUSDTBSC})
	if err != nil {
		t.Fatalf("CreateIntent: %v", err)
	}
	if intent.PayInfo == nil || intent.PayInfo.Address != addr || intent.ExpectedAmount != "100.000001" {
		t.Fatalf("intent = %#v", intent)
	}

	// The user pays exactly 100.000001 USDT (18-decimal calldata amount).
	value, _ := new(big.Int).SetString(usdtWei(t, "100.000001"), 10)
	transferTopic := "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
	pad := func(hexPart string) string {
		return "0x" + strings.Repeat("0", 64-len(hexPart)) + hexPart
	}
	mu.Lock()
	logs = []map[string]any{{
		"transactionHash": "0xpaid",
		"blockNumber":     "0x" + new(big.Int).SetUint64(1004).Text(16),
		"data":            pad(value.Text(16)),
		"topics": []string{
			transferTopic,
			pad("00112233445566778899aabbccddeeff00112233"),
			pad(strings.TrimPrefix(addr, "0x")),
		},
	}}
	tip = 1018 // 15 confirmations for block 1004
	mu.Unlock()

	stats, err := svc.PollOnce(ctx)
	if err != nil || stats.Settled != 1 {
		t.Fatalf("stats = %+v err=%v, want settled=1", stats, err)
	}
	got, _ := repo.IntentByID(ctx, intent.IntentID)
	if got.State != domain.IntentStateSettled {
		t.Fatalf("state = %s, want settled", got.State)
	}
	rows := repo.EventsOfType(events.EventPaymentSettled)
	if len(rows) != 1 {
		t.Fatalf("PaymentSettled events = %d, want 1", len(rows))
	}
	var evt events.PaymentSettled
	if err := json.Unmarshal(rows[0].Payload, &evt); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if evt.OrderNo != "ORD-INT" || !domain.AmountsEqual(evt.PaidAmount, "100.000001") {
		t.Fatalf("event = %+v", evt)
	}
}
