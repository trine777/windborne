package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
)

func TestCreditsForAmountRMBTiers(t *testing.T) {
	cases := []struct {
		amount string
		want   int64
	}{
		{"100", 10_000},    // d=1.0
		{"599.99", 59_999}, // just below the 0.8 tier
		{"600", 75_000},    // boundary includes lower edge -> 0.8
		{"600.00", 75_000},
		{"999.99", 124_998}, // floor(99999*5/4)
		{"1000", 153_846},   // boundary -> 0.65, floor(100000*20/13)
		{"1000.00", 153_846},
		{"0", 0},
	}
	for _, c := range cases {
		got, err := CreditsForAmountRMB(c.amount)
		if err != nil {
			t.Fatalf("CreditsForAmountRMB(%q) error: %v", c.amount, err)
		}
		if got != c.want {
			t.Fatalf("CreditsForAmountRMB(%q) = %d, want %d", c.amount, got, c.want)
		}
	}
	for _, bad := range []string{"", "-1", "1.234", "abc", "1.2.3"} {
		if _, err := CreditsForAmountRMB(bad); err == nil {
			t.Fatalf("CreditsForAmountRMB(%q) should fail", bad)
		}
	}
}

func TestOrderFulfilledHandlerCreditsOnce(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, time.Minute)
	handle := OrderFulfilledHandler(svc, nil)
	ctx := context.Background()

	amount := "600.00"
	payload, _ := json.Marshal(events.OrderFulfilled{
		AccountID: "acct_of",
		Kind:      "credits",
		Ref:       "order_900",
		AmountRMB: &amount,
	})
	env := bus.Envelope{
		EventID:   "evt-1",
		EventType: events.EventOrderFulfilled,
		Payload:   payload,
	}
	if err := handle(ctx, env); err != nil {
		t.Fatalf("handle: %v", err)
	}
	// Redelivery is idempotent on ref_no=order_no.
	if err := handle(ctx, env); err != nil {
		t.Fatalf("redelivery: %v", err)
	}

	w, err := store.GetWallet(ctx, "acct_of")
	if err != nil || w.Balance != 75_000 {
		t.Fatalf("wallet = %+v err=%v, want balance 75000", w, err)
	}

	types := store.OutboxEventTypes()
	if len(types) != 1 || types[0] != "WalletCredited" {
		t.Fatalf("outbox = %v, want one WalletCredited", types)
	}
}

func TestOrderFulfilledHandlerIgnoresFileKind(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, time.Minute)
	handle := OrderFulfilledHandler(svc, nil)

	payload, _ := json.Marshal(events.OrderFulfilled{
		AccountID: "acct_of",
		Kind:      "file",
		Ref:       "order_901",
	})
	if err := handle(context.Background(), bus.Envelope{
		EventID:   "evt-2",
		EventType: events.EventOrderFulfilled,
		Payload:   payload,
	}); err != nil {
		t.Fatalf("file kind should ack as no-op, got %v", err)
	}
	if types := store.OutboxEventTypes(); len(types) != 0 {
		t.Fatalf("outbox = %v, want empty", types)
	}
}
