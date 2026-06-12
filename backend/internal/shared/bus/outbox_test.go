package bus

import (
	"encoding/json"
	"testing"
	"time"
)

func TestBuildEnvelopeUsesOutboxIDAndPayload(t *testing.T) {
	at := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	body, err := BuildEnvelope(OutboxRow{
		ID:          "evt_1",
		AggregateID: "order_1",
		EventType:   "PaymentSettled",
		Payload:     json.RawMessage(`{"order_no":"order_1"}`),
		OccurredAt:  at,
	}, "order_1", "cause_1")
	if err != nil {
		t.Fatalf("BuildEnvelope: %v", err)
	}
	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if env.EventID != "evt_1" || env.EventType != "PaymentSettled" || env.Version != 1 || env.CorrelationID != "order_1" || env.CausationID != "cause_1" {
		t.Fatalf("envelope = %#v", env)
	}
	if string(env.Payload) != `{"order_no":"order_1"}` {
		t.Fatalf("payload = %s", env.Payload)
	}
}

func TestGroupOutboxRowsKeepsAggregateOrder(t *testing.T) {
	base := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	groups := GroupOutboxRows([]OutboxRow{
		{ID: "a2", AggregateID: "a", OccurredAt: base.Add(2 * time.Second)},
		{ID: "b1", AggregateID: "b", OccurredAt: base.Add(time.Second)},
		{ID: "a1", AggregateID: "a", OccurredAt: base},
	})
	if len(groups) != 2 {
		t.Fatalf("group count = %d, want 2", len(groups))
	}
	var aGroup []OutboxRow
	for _, group := range groups {
		if group[0].AggregateID == "a" {
			aGroup = group
		}
	}
	if len(aGroup) != 2 || aGroup[0].ID != "a1" || aGroup[1].ID != "a2" {
		t.Fatalf("a group = %#v", aGroup)
	}
}

func TestSubjectForOutbox(t *testing.T) {
	got := SubjectForOutbox("payment", OutboxRow{EventType: "PaymentSettled"})
	if got != "payment.evt.payment_settled" {
		t.Fatalf("subject = %q", got)
	}
}
