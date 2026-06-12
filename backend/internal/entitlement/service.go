package entitlement

import (
	"context"
	"time"

	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/objectstore"
)

type Clock func() time.Time

// CommerceOrders is the by-id read used for the 202-vs-403
// disambiguation (✅O6: commerce GET /internal/orders/by-asset).
type CommerceOrders interface {
	PaidOrderByAsset(ctx context.Context, accountID string, assetRef string) (found bool, status string, paidAt *time.Time, err error)
}

const defaultSignTTL = 10 * time.Minute

type Service struct {
	repo           Repository
	store          objectstore.Store
	commerceOrders CommerceOrders
	metrics        *Metrics
	signTTL        time.Duration
	now            Clock
}

// NewService wires the buyer-download core. commerceOrders and metrics
// may be nil (no 202 disambiguation / no metric emission).
func NewService(repo Repository, store objectstore.Store, commerceOrders CommerceOrders, m *Metrics, signTTL time.Duration) *Service {
	if signTTL <= 0 {
		signTTL = defaultSignTTL
	}
	return &Service{
		repo:           repo,
		store:          store,
		commerceOrders: commerceOrders,
		metrics:        m,
		signTTL:        signTTL,
		now:            func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) SetClockForTest(clock Clock) {
	s.now = clock
}

// Grant is the OrderFulfilled(kind=file) entry: idempotent per
// (account_id, kind, ref); the repository emits AssetGranted only on
// the first insert.
func (s *Service) Grant(ctx context.Context, accountID string, kind Kind, ref string) (Entitlement, error) {
	if accountID == "" || ref == "" || kind != KindAsset {
		return Entitlement{}, ErrValidation
	}
	ent, created, err := s.repo.Grant(ctx, accountID, kind, ref, s.now())
	if err != nil {
		return Entitlement{}, err
	}
	if created {
		s.metrics.Grant("granted")
	} else {
		s.metrics.Grant("idempotent_noop")
	}
	return ent, nil
}

// Check reports whether an active entitlement exists (api_spec §4
// `{active, validity?}`; asset validity is always NULL/omitted).
func (s *Service) Check(ctx context.Context, accountID string, kind Kind, ref string) (Entitlement, bool, error) {
	if accountID == "" || ref == "" || kind != KindAsset {
		return Entitlement{}, false, ErrValidation
	}
	ent, ok, err := s.repo.Find(ctx, accountID, kind, ref)
	if err != nil {
		return Entitlement{}, false, err
	}
	return ent, ok && ent.Active(), nil
}

// Download implements the buyer three-outcome authorization (ADR-013)
// plus the AssetGone / ObjectStoreUnavailable delivery states:
//
//	active entitlement + blob present -> signed URL + access log + AssetAccessIssued
//	active entitlement + blob Head missing -> 410 AssetGone (simplified
//	  predicate: Head-miss stands in for "explicitly delisted blob")
//	object store unreachable -> 503 ObjectStoreUnavailable
//	no entitlement, paid file order -> 202 DownloadPending
//	neither -> 403 AssetNotEntitled
func (s *Service) Download(ctx context.Context, accountID string, assetRef string) (SignedAssetURL, error) {
	if accountID == "" || assetRef == "" {
		return SignedAssetURL{}, ErrValidation
	}
	ent, ok, err := s.repo.Find(ctx, accountID, KindAsset, assetRef)
	if err != nil {
		return SignedAssetURL{}, err
	}
	if ok && ent.Active() {
		return s.signAndAudit(ctx, accountID, assetRef)
	}

	if s.commerceOrders != nil {
		found, status, _, err := s.commerceOrders.PaidOrderByAsset(ctx, accountID, assetRef)
		if err != nil {
			return SignedAssetURL{}, err
		}
		if found && paidOrderStatus(status) {
			s.metrics.Download("pending_202")
			return SignedAssetURL{}, ErrDownloadPending
		}
	}
	s.metrics.Download("denied_403")
	return SignedAssetURL{}, ErrAssetNotEntitled
}

func (s *Service) signAndAudit(ctx context.Context, accountID string, assetRef string) (SignedAssetURL, error) {
	exists, err := s.store.Head(ctx, assetRef)
	if err != nil {
		s.metrics.SignURLError()
		return SignedAssetURL{}, ErrObjectStoreUnavailable
	}
	if !exists {
		return SignedAssetURL{}, ErrAssetGone
	}

	now := s.now()
	start := time.Now()
	url, err := s.store.SignGetURL(ctx, assetRef, s.signTTL)
	s.metrics.ObserveSignURL(time.Since(start))
	if err != nil {
		s.metrics.SignURLError()
		return SignedAssetURL{}, ErrObjectStoreUnavailable
	}
	if _, err := s.repo.AppendAccessLog(ctx, accountID, assetRef, now); err != nil {
		return SignedAssetURL{}, err
	}
	s.metrics.Download("signed")
	return SignedAssetURL{URL: url, ExpiresAt: now.Add(s.signTTL)}, nil
}

func (s *Service) ListEntitlements(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Entitlement, error) {
	if accountID == "" {
		return nil, ErrValidation
	}
	return s.repo.ListEntitlements(ctx, accountID, cursor, limit)
}

func (s *Service) ListAccessLog(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]AccessLogEntry, error) {
	if accountID == "" {
		return nil, ErrValidation
	}
	return s.repo.ListAccessLog(ctx, accountID, cursor, limit)
}

func paidOrderStatus(status string) bool {
	switch status {
	case "paid", "fulfilled":
		return true
	default:
		return false
	}
}
