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
	// ListEntitlements returns library rows enriched with their
	// asset_details (LEFT JOIN); Detail is nil when none is filled.
	ListEntitlements(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Entitlement, error)
	ListAccessLog(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]AccessLogEntry, error)

	// Assetize grants the asset entitlement (idempotent, AssetGranted on
	// first insert) AND upserts the asset_details form in one tx
	// (skills_rename_assetize_spec §B). Returns the stored detail.
	Assetize(ctx context.Context, detail AssetDetail, now time.Time) (AssetDetail, error)
	// GetAssetDetail returns the owner's asset_details row, or false.
	GetAssetDetail(ctx context.Context, accountID, assetRef string) (AssetDetail, bool, error)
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
	details      map[string]AssetDetail // by (account_id\x00asset_ref)
	events       []RecordedEvent
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{byKey: make(map[string]Entitlement), details: make(map[string]AssetDetail)}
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

// Assetize grants the entitlement (idempotent, AssetGranted on first
// insert) and upserts the asset_details form, mirroring the PG tx.
func (r *MemoryRepository) Assetize(_ context.Context, detail AssetDetail, now time.Time) (AssetDetail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := entitlementKey(detail.AccountID, KindAsset, detail.AssetRef)
	if _, ok := r.byKey[key]; !ok {
		ent := Entitlement{
			ID:        NewUUID(),
			AccountID: detail.AccountID,
			Kind:      KindAsset,
			Ref:       detail.AssetRef,
			Status:    StatusActive,
			GrantedAt: now.UTC(),
		}
		r.byKey[key] = ent
		r.entitlements = append(r.entitlements, ent)
		r.events = append(r.events, RecordedEvent{
			Type: events.EventAssetGranted,
			Payload: events.AssetGranted{
				EntitlementID: ent.ID, AccountID: ent.AccountID, AssetRef: ent.Ref,
			},
		})
	}

	dk := assetDetailKey(detail.AccountID, detail.AssetRef)
	stored := detail
	stored.UpdatedAt = now.UTC()
	if existing, ok := r.details[dk]; ok {
		stored.CreatedAt = existing.CreatedAt
	} else {
		stored.CreatedAt = now.UTC()
	}
	if stored.Tags == nil {
		stored.Tags = []string{}
	}
	r.details[dk] = stored
	return stored, nil
}

func (r *MemoryRepository) GetAssetDetail(_ context.Context, accountID, assetRef string) (AssetDetail, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	detail, ok := r.details[assetDetailKey(accountID, assetRef)]
	return detail, ok, nil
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
	for i := range filtered {
		if detail, ok := r.details[assetDetailKey(filtered[i].AccountID, filtered[i].Ref)]; ok {
			d := detail
			filtered[i].Detail = &d
		}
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

func assetDetailKey(accountID, assetRef string) string {
	return accountID + "\x00" + assetRef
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
