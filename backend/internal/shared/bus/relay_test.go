package bus

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

type fakeStore struct {
	rows   []OutboxRow
	sent   []string
	marked map[string]bool
}

func (f *fakeStore) FetchUnsent(_ context.Context, limit int) ([]OutboxRow, error) {
	var out []OutboxRow
	for _, row := range f.rows {
		if f.marked[row.ID] {
			continue
		}
		out = append(out, row)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (f *fakeStore) MarkSent(_ context.Context, id string) error {
	if f.marked == nil {
		f.marked = map[string]bool{}
	}
	f.marked[id] = true
	f.sent = append(f.sent, id)
	return nil
}

type fakePublisher struct {
	published []string
	failOn    map[string]bool
}

func (f *fakePublisher) PublishEnvelope(_ context.Context, subject string, envelope json.RawMessage, msgID string) error {
	if f.failOn[msgID] {
		return errors.New("publish failed")
	}
	f.published = append(f.published, subject+"|"+msgID)
	return nil
}

func row(id, aggregate, eventType string, at time.Time) OutboxRow {
	return OutboxRow{
		ID:          id,
		AggregateID: aggregate,
		EventType:   eventType,
		Payload:     json.RawMessage(`{"order_no":"o1"}`),
		OccurredAt:  at,
	}
}

func TestRelayTickPublishesAndMarksSent(t *testing.T) {
	t0 := time.Now()
	store := &fakeStore{rows: []OutboxRow{
		row("e1", "agg1", "PaymentSettled", t0),
		row("e2", "agg1", "PaymentIntentExpired", t0.Add(time.Second)),
	}}
	pub := &fakePublisher{}
	relay := NewRelay("payment", store, pub, nil)

	if err := relay.Tick(context.Background()); err != nil {
		t.Fatalf("tick: %v", err)
	}
	if len(pub.published) != 2 {
		t.Fatalf("published = %v", pub.published)
	}
	if pub.published[0] != "payment.evt.payment_settled|e1" {
		t.Fatalf("first publish = %s", pub.published[0])
	}
	if len(store.sent) != 2 {
		t.Fatalf("sent = %v", store.sent)
	}
}

func TestRelayTickKeepsAggregateOrderOnFailure(t *testing.T) {
	t0 := time.Now()
	store := &fakeStore{rows: []OutboxRow{
		row("e1", "agg1", "PaymentSettled", t0),
		row("e2", "agg1", "PaymentIntentExpired", t0.Add(time.Second)),
		row("e3", "agg2", "PaymentSettled", t0),
	}}
	pub := &fakePublisher{failOn: map[string]bool{"e1": true}}
	relay := NewRelay("payment", store, pub, nil)

	if err := relay.Tick(context.Background()); err != nil {
		t.Fatalf("tick: %v", err)
	}
	// e1 failed: e2 must NOT be published (same aggregate order); e3 may.
	for _, p := range pub.published {
		if p == "payment.evt.payment_intent_expired|e2" {
			t.Fatalf("e2 published before e1: %v", pub.published)
		}
	}
	if len(pub.published) != 1 || pub.published[0] != "payment.evt.payment_settled|e3" {
		t.Fatalf("published = %v", pub.published)
	}

	// Next tick with publisher recovered drains the rest in order.
	pub.failOn = nil
	if err := relay.Tick(context.Background()); err != nil {
		t.Fatalf("tick2: %v", err)
	}
	if !store.marked["e1"] || !store.marked["e2"] {
		t.Fatalf("marked = %v", store.marked)
	}
}

func TestRelayNailforgeOwnerMapsToForgeSubject(t *testing.T) {
	subject := SubjectForOutbox(ownerForService("nailforge-control"), OutboxRow{EventType: "SkillForged"})
	if subject != "forge.evt.skill_forged" {
		t.Fatalf("subject = %s", subject)
	}
}
