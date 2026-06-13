package nailforge

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
)

// Enqueuer publishes forge.jobs work-queue messages (SCOPE §4.2:
// Nats-Msg-Id = forge_id for queue-level dedup).
type Enqueuer interface {
	EnqueueForgeJob(ctx context.Context, msg events.ForgeJobMessage) error
}

type JetStreamEnqueuer struct {
	js jetstream.JetStream
}

func NewJetStreamEnqueuer(nc *nats.Conn) (*JetStreamEnqueuer, error) {
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	return &JetStreamEnqueuer{js: js}, nil
}

func (e *JetStreamEnqueuer) EnqueueForgeJob(ctx context.Context, msg events.ForgeJobMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	m := &nats.Msg{Subject: bus.SubjectForgeJobs, Data: data, Header: nats.Header{}}
	msgID := msg.ForgeID
	if msg.ClarifyRound > 0 {
		// Clarify re-enqueue: distinct msg-id so the dedup window does not
		// swallow the resubmission (forge-0008 §B).
		msgID = msg.ForgeID + ":r" + strconv.Itoa(msg.ClarifyRound)
	}
	m.Header.Set("Nats-Msg-Id", msgID)
	_, err = e.js.PublishMsg(ctx, m)
	return err
}
