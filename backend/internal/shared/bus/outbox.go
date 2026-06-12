package bus

import (
	"encoding/json"
	"sort"

	"github.com/windborne/backend/internal/shared/events"
)

type Envelope struct {
	EventID       string          `json:"event_id"`
	EventType     string          `json:"event_type"`
	OccurredAt    string          `json:"occurred_at"`
	Version       int             `json:"version"`
	CorrelationID string          `json:"correlation_id"`
	CausationID   string          `json:"causation_id,omitempty"`
	Payload       json.RawMessage `json:"payload"`
}

func SubjectForOutbox(ownerSvc string, row OutboxRow) string {
	return events.SubjectFor(ownerSvc, row.EventType)
}

func BuildEnvelope(row OutboxRow, correlationID string, causationID string) ([]byte, error) {
	env := Envelope{
		EventID:       row.ID,
		EventType:     row.EventType,
		OccurredAt:    row.OccurredAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"),
		Version:       1,
		CorrelationID: correlationID,
		CausationID:   causationID,
		Payload:       row.Payload,
	}
	return json.Marshal(env)
}

func GroupOutboxRows(rows []OutboxRow) [][]OutboxRow {
	sorted := append([]OutboxRow(nil), rows...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].AggregateID == sorted[j].AggregateID {
			return sorted[i].OccurredAt.Before(sorted[j].OccurredAt)
		}
		if sorted[i].OccurredAt.Equal(sorted[j].OccurredAt) {
			return sorted[i].AggregateID < sorted[j].AggregateID
		}
		return sorted[i].OccurredAt.Before(sorted[j].OccurredAt)
	})
	byAggregate := make(map[string][]OutboxRow)
	order := make([]string, 0)
	for _, row := range sorted {
		if _, ok := byAggregate[row.AggregateID]; !ok {
			order = append(order, row.AggregateID)
		}
		byAggregate[row.AggregateID] = append(byAggregate[row.AggregateID], row)
	}
	groups := make([][]OutboxRow, 0, len(order))
	for _, aggregateID := range order {
		groups = append(groups, byAggregate[aggregateID])
	}
	return groups
}
