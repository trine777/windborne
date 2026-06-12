package repository

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
)

// Memory is the in-memory Repository fake for unit tests: same
// transition semantics as Postgres, with outbox rows captured in Events.
type Memory struct {
	mu       sync.Mutex
	products map[string]domain.Product
	orders   map[string]*domain.Order
	Events   []bus.OutboxRow
}

func NewMemory() *Memory {
	return &Memory{
		products: make(map[string]domain.Product),
		orders:   make(map[string]*domain.Order),
	}
}

func (m *Memory) SeedProducts(_ context.Context, products []domain.Product) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, product := range products {
		if _, ok := m.products[product.ID]; !ok {
			m.products[product.ID] = product
		}
	}
	return nil
}

func (m *Memory) Product(_ context.Context, id string) (domain.Product, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	product, ok := m.products[id]
	if !ok {
		return domain.Product{}, domain.ErrNotFound
	}
	return product, nil
}

func (m *Memory) InsertPlacedOrder(_ context.Context, order domain.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	clone := order
	clone.Status = domain.OrderStatusPlaced
	m.orders[order.OrderNo] = &clone
	return nil
}

func (m *Memory) AttachPayInfo(_ context.Context, orderNo, intentID string, payInfo domain.PayInfo, now time.Time) (domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	order, ok := m.orders[orderNo]
	if !ok {
		return domain.Order{}, domain.ErrNotFound
	}
	pi := payInfo
	order.PayInfo = &pi
	order.IntentID = intentID
	m.appendEvent(orderNo, events.EventOrderPlaced, domain.PlacedEvent(*order), now)
	return *order, nil
}

func (m *Memory) Order(_ context.Context, orderNo string) (domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	order, ok := m.orders[orderNo]
	if !ok {
		return domain.Order{}, domain.ErrNotFound
	}
	return *order, nil
}

func (m *Memory) MarkPaidFulfilled(_ context.Context, orderNo string, now time.Time) (MarkPaidResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	order, ok := m.orders[orderNo]
	if !ok {
		return MarkPaidResult{}, domain.ErrNotFound
	}
	if order.Status == domain.OrderStatusFulfilled {
		return MarkPaidResult{Order: *order}, nil
	}
	result := MarkPaidResult{PaidNow: order.PaidAt == nil, FulfilledNow: true}
	if order.PaidAt == nil {
		paidAt := now.UTC()
		order.PaidAt = &paidAt
	}
	fulfilledAt := now.UTC()
	order.FulfilledAt = &fulfilledAt
	order.Status = domain.OrderStatusFulfilled
	m.appendEvent(orderNo, events.EventOrderFulfilled, domain.FulfilledEvent(*order), now)
	result.Order = *order
	return result, nil
}

func (m *Memory) ExpireOrder(_ context.Context, orderNo string, _ time.Time) (domain.Order, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	order, ok := m.orders[orderNo]
	if !ok {
		return domain.Order{}, false, domain.ErrNotFound
	}
	if order.Status != domain.OrderStatusPlaced {
		return *order, false, nil
	}
	order.Status = domain.OrderStatusExpired
	return *order, true, nil
}

func (m *Memory) SweepExpired(_ context.Context, before, _ time.Time, limit int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, order := range m.orders {
		if count >= limit {
			break
		}
		if order.Status == domain.OrderStatusPlaced && order.CreatedAt.Before(before) {
			order.Status = domain.OrderStatusExpired
			count++
		}
	}
	return count, nil
}

func (m *Memory) PaidOrderByAsset(_ context.Context, accountID, assetRef string) (domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var best *domain.Order
	for _, order := range m.orders {
		if order.AccountID != accountID || order.Snapshot.AssetRef != assetRef {
			continue
		}
		if order.Status != domain.OrderStatusPaid && order.Status != domain.OrderStatusFulfilled {
			continue
		}
		if best == nil || order.CreatedAt.After(best.CreatedAt) {
			best = order
		}
	}
	if best == nil {
		return domain.Order{}, domain.ErrNotFound
	}
	return *best, nil
}

func (m *Memory) ListOrders(_ context.Context, q ListQuery) ([]domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var filtered []domain.Order
	for _, order := range m.orders {
		if q.AccountID != "" && order.AccountID != q.AccountID {
			continue
		}
		if q.Status != "" && order.Status != q.Status {
			continue
		}
		if q.Cursor != nil {
			if !order.CreatedAt.Before(q.Cursor.CreatedAt) &&
				!(order.CreatedAt.Equal(q.Cursor.CreatedAt) && order.OrderNo < q.Cursor.ID) {
				continue
			}
		}
		filtered = append(filtered, *order)
	}
	sort.Slice(filtered, func(i, j int) bool {
		if !filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
			return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
		}
		return filtered[i].OrderNo > filtered[j].OrderNo
	})
	if len(filtered) > q.Limit+1 {
		filtered = filtered[:q.Limit+1]
	}
	return filtered, nil
}

// EventsOfType returns captured outbox rows for assertions.
func (m *Memory) EventsOfType(eventType string) []bus.OutboxRow {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []bus.OutboxRow
	for _, row := range m.Events {
		if row.EventType == eventType {
			out = append(out, row)
		}
	}
	return out
}

func (m *Memory) appendEvent(businessKey, eventType string, payload any, at time.Time) {
	raw, _ := json.Marshal(payload)
	m.Events = append(m.Events, bus.OutboxRow{
		ID:          uuid.NewString(),
		AggregateID: domain.AggregateID(businessKey),
		EventType:   eventType,
		Payload:     raw,
		OccurredAt:  at.UTC(),
	})
}
