package entitlement

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// Repository persists entitlements + access log. Implementations must
// append the matching outbox event (AssetGranted on first grant,
// AssetAccessIssued on every access-log append) atomically with the
// state change (INV-5 outbox).
//
// List methods return up to limit+1 rows (newest first by
// (granted_at|issued_at, id) descending) so the HTTP layer can derive
// the O3 next-cursor via httpapi.NewPage.
type Repository interface {
	// Grant is idempotent per (account_id, kind, ref); created reports
	// whether this call inserted the row (replay => false, no event).
	Grant(ctx context.Context, accountID string, kind Kind, ref string, now time.Time) (ent Entitlement, created bool, err error)
	Find(ctx context.Context, accountID string, kind Kind, ref string) (Entitlement, bool, error)
	AppendAccessLog(ctx context.Context, accountID string, assetRef string, now time.Time) (AccessLogEntry, error)
	ListEntitlements(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Entitlement, error)
	ListAccessLog(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]AccessLogEntry, error)
}

// RecordedEvent is the in-memory stand-in for an outbox row, letting
// unit tests assert event emission without Postgres.
type RecordedEvent struct {
	Type    string
	Payload any
}

// MemoryRepository is the test fake for Repository.
type MemoryRepository struct {
	mu           sync.Mutex
	byKey        map[string]Entitlement
	entitlements []Entitlement
	accessLog    []AccessLogEntry
	events       []RecordedEvent
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{byKey: make(map[string]Entitlement)}
}

func (r *MemoryRepository) Grant(_ context.Context, accountID string, kind Kind, ref string, now time.Time) (Entitlement, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := entitlementKey(accountID, kind, ref)
	if existing, ok := r.byKey[key]; ok {
		return existing, false, nil
	}

	ent := Entitlement{
		ID:        NewUUID(),
		AccountID: accountID,
		Kind:      kind,
		Ref:       ref,
		Status:    StatusActive,
		GrantedAt: now.UTC(),
	}
	r.byKey[key] = ent
	r.entitlements = append(r.entitlements, ent)
	r.events = append(r.events, RecordedEvent{
		Type: events.EventAssetGranted,
		Payload: events.AssetGranted{
			EntitlementID: ent.ID,
			AccountID:     ent.AccountID,
			AssetRef:      ent.Ref,
		},
	})
	return ent, true, nil
}

func (r *MemoryRepository) Find(_ context.Context, accountID string, kind Kind, ref string) (Entitlement, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	ent, ok := r.byKey[entitlementKey(accountID, kind, ref)]
	return ent, ok, nil
}

func (r *MemoryRepository) AppendAccessLog(_ context.Context, accountID string, assetRef string, now time.Time) (AccessLogEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry := AccessLogEntry{
		ID:        NewUUID(),
		AccountID: accountID,
		AssetRef:  assetRef,
		IssuedAt:  now.UTC(),
	}
	r.accessLog = append(r.accessLog, entry)
	r.events = append(r.events, RecordedEvent{
		Type: events.EventAssetAccessIssued,
		Payload: events.AssetAccessIssued{
			AccountID: entry.AccountID,
			AssetRef:  entry.AssetRef,
			IssuedAt:  entry.IssuedAt.Format(time.RFC3339Nano),
		},
	})
	return entry, nil
}

func (r *MemoryRepository) ListEntitlements(_ context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Entitlement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var filtered []Entitlement
	for _, ent := range r.entitlements {
		if ent.AccountID == accountID && ent.Kind == KindAsset && passesCursor(ent.GrantedAt, ent.ID, cursor) {
			filtered = append(filtered, ent)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return newer(filtered[i].GrantedAt, filtered[i].ID, filtered[j].GrantedAt, filtered[j].ID)
	})
	if len(filtered) > limit+1 {
		filtered = filtered[:limit+1]
	}
	return filtered, nil
}

func (r *MemoryRepository) ListAccessLog(_ context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]AccessLogEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var filtered []AccessLogEntry
	for _, entry := range r.accessLog {
		if entry.AccountID == accountID && passesCursor(entry.IssuedAt, entry.ID, cursor) {
			filtered = append(filtered, entry)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return newer(filtered[i].IssuedAt, filtered[i].ID, filtered[j].IssuedAt, filtered[j].ID)
	})
	if len(filtered) > limit+1 {
		filtered = filtered[:limit+1]
	}
	return filtered, nil
}

// Events returns the recorded outbox stand-ins (test assertions).
func (r *MemoryRepository) Events() []RecordedEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]RecordedEvent(nil), r.events...)
}

func entitlementKey(accountID string, kind Kind, ref string) string {
	return accountID + "\x00" + string(kind) + "\x00" + ref
}

func newer(aTime time.Time, aID string, bTime time.Time, bID string) bool {
	if !aTime.Equal(bTime) {
		return aTime.After(bTime)
	}
	return strings.Compare(aID, bID) > 0
}

// passesCursor keeps rows strictly older than the keyset cursor
// (descending (created_at, id) order, O3).
func passesCursor(at time.Time, id string, cursor *httpapi.Cursor) bool {
	if cursor == nil {
		return true
	}
	if at.Before(cursor.CreatedAt) {
		return true
	}
	return at.Equal(cursor.CreatedAt) && strings.Compare(id, cursor.ID) < 0
}
