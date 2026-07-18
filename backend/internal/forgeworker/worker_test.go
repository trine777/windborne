package forgeworker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/windborne/backend/internal/shared/events"
)

// fakeJSMsg implements the jetstream.Msg methods that Worker.handle uses;
// the embedded interface panics on anything else.
type fakeJSMsg struct {
	jetstream.Msg
	data        []byte
	inProgress  atomic.Int64
	acked       atomic.Bool
	naked       atomic.Bool
	progressErr error
}

func (m *fakeJSMsg) Data() []byte      { return m.data }
func (m *fakeJSMsg) InProgress() error { m.inProgress.Add(1); return m.progressErr }
func (m *fakeJSMsg) Ack() error        { m.acked.Store(true); return nil }
func (m *fakeJSMsg) Nak() error        { m.naked.Store(true); return nil }
func (m *fakeJSMsg) Metadata() (*jetstream.MsgMetadata, error) {
	return &jetstream.MsgMetadata{NumDelivered: 1}, nil
}

type slowLLM struct {
	inner DeepSeekClient
	delay time.Duration
}

func (s *slowLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	select {
	case <-ctx.Done():
		return ChatResponse{}, ctx.Err()
	case <-time.After(s.delay):
	}
	return s.inner.ChatCompletion(ctx, req)
}

// A pipeline that outlives the consumer AckWait must emit InProgress
// heartbeats, or JetStream redelivers mid-flight and a duplicate run
// burns real LLM tokens (observed on the first real-key forge).
func TestHandleHeartbeatsWhilePipelineRuns(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &slowLLM{inner: &MockDeepSeek{}, delay: 30 * time.Millisecond})
	w := &Worker{
		Pipeline:    pipe,
		Logger:      slog.New(slog.DiscardHandler),
		ackInterval: 5 * time.Millisecond,
	}
	body, _ := json.Marshal(events.ForgeJobMessage{ForgeID: "forge-hb", AccountID: "acct-1", IntentBrief: "x"})
	msg := &fakeJSMsg{data: body}

	w.handle(context.Background(), msg)

	if got := msg.inProgress.Load(); got == 0 {
		t.Fatal("expected InProgress heartbeats during a slow pipeline, got none")
	}
	if !msg.acked.Load() {
		t.Fatal("message not acked after successful pipeline")
	}
	if msg.naked.Load() {
		t.Fatal("message unexpectedly naked")
	}
}

func TestHandleCancelsPipelineWhenHeartbeatLeaseIsLost(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &slowLLM{inner: &MockDeepSeek{}, delay: time.Second})
	w := &Worker{
		Pipeline:    pipe,
		Logger:      slog.New(slog.DiscardHandler),
		ackInterval: 5 * time.Millisecond,
	}
	body, _ := json.Marshal(events.ForgeJobMessage{ForgeID: "forge-lease", AccountID: "acct-1", IntentBrief: "x"})
	msg := &fakeJSMsg{data: body, progressErr: errors.New("lease unavailable")}

	started := time.Now()
	w.handle(context.Background(), msg)
	if time.Since(started) >= 500*time.Millisecond {
		t.Fatal("pipeline did not stop promptly after heartbeat lease loss")
	}
	if msg.acked.Load() || !msg.naked.Load() {
		t.Fatalf("ack=%v nak=%v, want failed execution requeued", msg.acked.Load(), msg.naked.Load())
	}
}
