package bus

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeStore struct {
	mu            sync.Mutex
	rows          []OutboxRow
	sent          []string
	marked        map[string]bool
	deletedBefore time.Time
	deleteRows    []int64
}

func (f *fakeStore) FetchUnsent(_ context.Context, limit int, excludeAggregates []string) ([]OutboxRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	excluded := make(map[string]struct{}, len(excludeAggregates))
	for _, aggregateID := range excludeAggregates {
		excluded[aggregateID] = struct{}{}
	}
	var out []OutboxRow
	for _, row := range f.rows {
		if f.marked[row.ID] {
			continue
		}
		if _, skip := excluded[row.AggregateID]; skip {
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
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.marked == nil {
		f.marked = map[string]bool{}
	}
	f.marked[id] = true
	f.sent = append(f.sent, id)
	return nil
}

func (f *fakeStore) DeleteSentBefore(_ context.Context, before time.Time, _ int) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletedBefore = before
	if len(f.deleteRows) == 0 {
		return 0, nil
	}
	n := f.deleteRows[0]
	f.deleteRows = f.deleteRows[1:]
	return n, nil
}

func (f *fakeStore) isMarked(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.marked[id]
}

func (f *fakeStore) addRow(row OutboxRow) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rows = append(f.rows, row)
}

type fakePublisher struct {
	mu        sync.Mutex
	published []string
	failFor   map[string]int
	blockOn   map[string]<-chan struct{}
	seen      chan string
}

func (f *fakePublisher) PublishEnvelope(_ context.Context, subject string, envelope json.RawMessage, msgID string) error {
	f.mu.Lock()
	if f.failFor[msgID] > 0 {
		f.failFor[msgID]--
		f.mu.Unlock()
		return errors.New("publish failed")
	}
	block := f.blockOn[msgID]
	f.mu.Unlock()
	if f.seen != nil {
		f.seen <- msgID
	}
	if block != nil {
		<-block
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.published = append(f.published, subject+"|"+msgID)
	return nil
}

func (f *fakePublisher) snapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.published...)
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
	published := pub.snapshot()
	if len(published) != 2 {
		t.Fatalf("published = %v", published)
	}
	if published[0] != "payment.evt.payment_settled|e1" {
		t.Fatalf("first publish = %s", published[0])
	}
	if len(store.sent) != 2 {
		t.Fatalf("sent = %v", store.sent)
	}
}

func TestRelayTickRetriesSameRowAndKeepsAggregateOrder(t *testing.T) {
	t0 := time.Now()
	store := &fakeStore{rows: []OutboxRow{
		row("e1", "agg1", "PaymentSettled", t0),
		row("e2", "agg1", "PaymentIntentExpired", t0.Add(time.Second)),
	}}
	pub := &fakePublisher{failFor: map[string]int{"e1": 2}}
	relay := NewRelay("payment", store, pub, nil)
	relay.RetryInitial = time.Millisecond
	relay.RetryMax = 2 * time.Millisecond

	if err := relay.Tick(context.Background()); err != nil {
		t.Fatalf("tick: %v", err)
	}
	published := pub.snapshot()
	if len(published) != 2 ||
		published[0] != "payment.evt.payment_settled|e1" ||
		published[1] != "payment.evt.payment_intent_expired|e2" {
		t.Fatalf("published = %v", published)
	}
	if !store.marked["e1"] || !store.marked["e2"] {
		t.Fatalf("marked = %v", store.marked)
	}
}

func TestRelayTickRunsAggregateGroupsInParallel(t *testing.T) {
	t0 := time.Now()
	store := &fakeStore{rows: []OutboxRow{
		row("slow", "agg1", "PaymentSettled", t0),
		row("fast", "agg2", "PaymentSettled", t0),
	}}
	releaseSlow := make(chan struct{})
	pub := &fakePublisher{
		blockOn: map[string]<-chan struct{}{"slow": releaseSlow},
		seen:    make(chan string, 2),
	}
	relay := NewRelay("payment", store, pub, nil)
	done := make(chan error, 1)
	go func() { done <- relay.Tick(context.Background()) }()

	seen := map[string]bool{}
	for len(seen) < 2 {
		select {
		case id := <-pub.seen:
			seen[id] = true
		case <-time.After(time.Second):
			t.Fatalf("groups did not start in parallel; seen=%v", seen)
		}
	}
	deadline := time.Now().Add(time.Second)
	for !store.isMarked("fast") && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !store.isMarked("fast") {
		t.Fatal("fast aggregate was not completed while slow aggregate was blocked")
	}
	close(releaseSlow)
	if err := <-done; err != nil {
		t.Fatalf("tick: %v", err)
	}
}

func TestRelayDispatchLetsNewAggregatesProgressWhileOneRetries(t *testing.T) {
	t0 := time.Now()
	store := &fakeStore{rows: []OutboxRow{
		row("stuck", "agg-stuck", "PaymentSettled", t0),
	}}
	pub := &fakePublisher{failFor: map[string]int{"stuck": 1000}}
	relay := NewRelay("payment", store, pub, nil)
	relay.RetryInitial = time.Millisecond
	relay.RetryMax = 2 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := relay.Dispatch(ctx); err != nil {
		t.Fatalf("dispatch stuck: %v", err)
	}
	store.addRow(row("fast", "agg-fast", "PaymentSettled", t0.Add(time.Second)))
	if err := relay.Dispatch(ctx); err != nil {
		t.Fatalf("dispatch fast: %v", err)
	}

	deadline := time.Now().Add(time.Second)
	for !store.isMarked("fast") && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !store.isMarked("fast") {
		t.Fatal("new aggregate did not progress while the first aggregate retried")
	}
	if store.isMarked("stuck") {
		t.Fatal("failing aggregate was marked sent")
	}
}

func TestRelayDispatchDoesNotLetInflightAggregateFillTheFetchWindow(t *testing.T) {
	t0 := time.Now()
	rows := make([]OutboxRow, 0, 4)
	for i := 0; i < 3; i++ {
		rows = append(rows, row(
			"stuck-"+string(rune('a'+i)),
			"agg-stuck",
			"PaymentSettled",
			t0.Add(time.Duration(i)*time.Millisecond),
		))
	}
	rows = append(rows, row("fast", "agg-fast", "PaymentSettled", t0.Add(time.Second)))
	store := &fakeStore{rows: rows}
	pub := &fakePublisher{failFor: map[string]int{"stuck-a": 1000}}
	relay := NewRelay("payment", store, pub, nil)
	relay.BatchSize = 3
	relay.RetryInitial = time.Millisecond
	relay.RetryMax = 2 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := relay.Dispatch(ctx); err != nil {
		t.Fatalf("dispatch stuck window: %v", err)
	}
	if err := relay.Dispatch(ctx); err != nil {
		t.Fatalf("dispatch excluding inflight: %v", err)
	}

	deadline := time.Now().Add(time.Second)
	for !store.isMarked("fast") && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !store.isMarked("fast") {
		t.Fatal("inflight aggregate filled the fetch window and starved a later aggregate")
	}
}

func TestRelayDispatchBoundsAggregatePublisherCount(t *testing.T) {
	t0 := time.Now()
	store := &fakeStore{rows: []OutboxRow{
		row("e1", "agg1", "PaymentSettled", t0),
		row("e2", "agg2", "PaymentSettled", t0.Add(time.Millisecond)),
		row("e3", "agg3", "PaymentSettled", t0.Add(2*time.Millisecond)),
	}}
	release := make(chan struct{})
	pub := &fakePublisher{
		blockOn: map[string]<-chan struct{}{"e1": release, "e2": release, "e3": release},
		seen:    make(chan string, 3),
	}
	relay := NewRelay("payment", store, pub, nil)
	relay.MaxInflight = 2

	if err := relay.Dispatch(context.Background()); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	seen := map[string]bool{}
	for len(seen) < 2 {
		select {
		case id := <-pub.seen:
			seen[id] = true
		case <-time.After(time.Second):
			t.Fatalf("expected two publishers, saw %v", seen)
		}
	}
	select {
	case id := <-pub.seen:
		t.Fatalf("publisher cap exceeded; unexpected %s", id)
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
}

func TestRelayTickRetryStopsOnContextCancellation(t *testing.T) {
	store := &fakeStore{rows: []OutboxRow{
		row("e1", "agg1", "PaymentSettled", time.Now()),
	}}
	pub := &fakePublisher{failFor: map[string]int{"e1": 1000}}
	relay := NewRelay("payment", store, pub, nil)
	relay.RetryInitial = time.Millisecond
	relay.RetryMax = 2 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	if err := relay.Tick(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("tick error = %v, want deadline exceeded", err)
	}
	if store.marked["e1"] {
		t.Fatal("failed row was marked sent")
	}
}

func TestRelayCleanupDeletesAllExpiredBatches(t *testing.T) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	store := &fakeStore{deleteRows: []int64{1000, 250}}
	relay := NewRelay("payment", store, &fakePublisher{}, nil)
	relay.Now = func() time.Time { return now }
	relay.CleanupBatch = 1000
	n, err := relay.Cleanup(context.Background())
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if n != 1250 {
		t.Fatalf("deleted = %d, want 1250", n)
	}
	wantBefore := now.Add(-7 * 24 * time.Hour)
	if !store.deletedBefore.Equal(wantBefore) {
		t.Fatalf("before = %s, want %s", store.deletedBefore, wantBefore)
	}
}

func TestRelayNailforgeOwnerMapsToForgeSubject(t *testing.T) {
	subject := SubjectForOutbox(ownerForService("nailforge-control"), OutboxRow{EventType: "SkillForged"})
	if subject != "forge.evt.skill_forged" {
		t.Fatalf("subject = %s", subject)
	}
}
