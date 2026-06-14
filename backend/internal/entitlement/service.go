package entitlement

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/objectstore"
)

type Clock func() time.Time

// blobOpener is the read-only object-store capability the detail read
// needs to pull the nail package's manifest.json. *objectstore.MinIO and
// *objectstore.Memory both satisfy it (same optional-capability pattern as
// gateway.blobStore); a store that does not implement it simply yields no
// files (graceful: detail still resolves via asset_details + catalog).
type blobOpener interface {
	Open(ctx context.Context, key string) (*objectstore.Blob, error)
}

// nailPackBase is the Go-owned delivery-zip basename every nail-pack
// asset_ref ends in (forgeworker zipFileName); its manifest.json sibling
// lives under the same skills/<forge_id>/ prefix.
const nailPackBase = "nail_pack.zip"

// manifestBase is the Go-owned per-file manifest object basename
// (forgeworker manifestFileName) stored alongside the delivery zip.
const manifestBase = "manifest.json"

// maxManifestBytes caps the manifest.json read (defensive: a nail package
// is ≤24 small files, so its manifest is a few KiB).
const maxManifestBytes = 1 << 20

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

// Assetize is the skill→library conversion (skills_rename_assetize_spec
// §B): grant the asset entitlement (idempotent) and store/refresh the
// descriptive form. account_id/asset_ref/title are required; category
// defaults to skill; the form fields are length-capped and the tag set
// is bounded.
func (s *Service) Assetize(ctx context.Context, in AssetDetail, now time.Time) (AssetDetail, error) {
	in.AccountID = strings.TrimSpace(in.AccountID)
	in.AssetRef = strings.TrimSpace(in.AssetRef)
	in.Title = strings.TrimSpace(in.Title)
	in.Summary = strings.TrimSpace(in.Summary)
	in.Positioning = strings.TrimSpace(in.Positioning)
	in.SourceSkillID = strings.TrimSpace(in.SourceSkillID)
	if in.AccountID == "" || in.AssetRef == "" || in.Title == "" {
		return AssetDetail{}, ErrValidation
	}
	if in.Category == "" {
		in.Category = CategorySkill
	}
	if !validCategories[in.Category] {
		return AssetDetail{}, ErrValidation
	}
	if runeLen(in.Title) > maxTitleRunes || runeLen(in.Summary) > maxSummaryRunes ||
		runeLen(in.Positioning) > maxPositioningRunes {
		return AssetDetail{}, ErrValidation
	}
	tags, ok := normalizeTags(in.Tags)
	if !ok {
		return AssetDetail{}, ErrValidation
	}
	in.Tags = tags
	if now.IsZero() {
		now = s.now()
	}
	detail, err := s.repo.Assetize(ctx, in, now)
	if err != nil {
		return AssetDetail{}, err
	}
	s.metrics.Assetize()
	return detail, nil
}

// RemoveFromLibrary soft-removes an owner's library entry
// (entitlement-0003 §决策2): the entitlement row + asset_details are kept,
// only removed_at is stamped, so /me/library hides the asset while download
// and ownership stay intact (a re-grant/assetize un-hides it). Idempotent.
// A missing grant returns ErrAssetNotEntitled (the caller never had it).
func (s *Service) RemoveFromLibrary(ctx context.Context, accountID, assetRef string) error {
	accountID = strings.TrimSpace(accountID)
	assetRef = strings.TrimSpace(assetRef)
	if accountID == "" || assetRef == "" {
		return ErrValidation
	}
	hit, err := s.repo.RemoveFromLibrary(ctx, accountID, assetRef, s.now())
	if err != nil {
		return err
	}
	if !hit {
		return ErrAssetNotEntitled
	}
	s.metrics.LibraryRemove()
	return nil
}

// AssetDetailFor is the owner-scoped detail read: a detail row is only
// returned when the caller holds an active entitlement on the asset
// (never bypasses authorization). Returns ErrAssetNotEntitled otherwise.
func (s *Service) AssetDetailFor(ctx context.Context, accountID, assetRef string) (AssetDetail, error) {
	accountID = strings.TrimSpace(accountID)
	assetRef = strings.TrimSpace(assetRef)
	if accountID == "" || assetRef == "" {
		return AssetDetail{}, ErrValidation
	}
	ent, ok, err := s.repo.Find(ctx, accountID, KindAsset, assetRef)
	if err != nil {
		return AssetDetail{}, err
	}
	if !ok || !ent.Active() {
		return AssetDetail{}, ErrAssetNotEntitled
	}
	detail, ok, err := s.repo.GetAssetDetail(ctx, accountID, assetRef)
	if err != nil {
		return AssetDetail{}, err
	}
	if !ok {
		// Entitled but no form filled (purchased asset): a minimal
		// detail keyed by the asset_ref still resolves.
		detail = AssetDetail{AccountID: accountID, AssetRef: assetRef}
	}
	detail.GrantedAt = ent.GrantedAt
	// Surface the real per-file listing from the nail package manifest
	// when the asset is a nail pack; nil for non-nail bundles (the
	// frontend falls back to the standardized structure description).
	detail.Files = s.manifestFiles(ctx, assetRef)
	return detail, nil
}

// manifestFiles reads the Go-owned manifest.json sibling of a nail-pack
// asset_ref and returns its files[] (the exact listing forgeworker landed,
// not recomputed). It degrades to nil — never an error — for every
// non-fatal case: the ref is not a nail pack, the store lacks the read
// capability, the object is absent (purchased non-nail bundle / older
// pack), the body is unreadable, or the JSON is malformed. The owner
// authorization has already been enforced by the caller.
func (s *Service) manifestFiles(ctx context.Context, assetRef string) []AssetFile {
	key, ok := manifestObjectKey(assetRef)
	if !ok {
		return nil
	}
	opener, ok := s.store.(blobOpener)
	if !ok {
		return nil
	}
	blob, err := opener.Open(ctx, key)
	if err != nil {
		return nil
	}
	defer blob.Close()
	data, err := io.ReadAll(io.LimitReader(blob, maxManifestBytes))
	if err != nil {
		return nil
	}
	var parsed struct {
		Files []struct {
			Path   string `json:"path"`
			Bytes  int64  `json:"bytes"`
			SHA256 string `json:"sha256"`
			Mode   string `json:"mode"`
			Role   string `json:"role"`
		} `json:"files"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}
	files := make([]AssetFile, 0, len(parsed.Files))
	for _, f := range parsed.Files {
		if f.Path == "" {
			continue
		}
		files = append(files, AssetFile{
			Path: f.Path, Bytes: f.Bytes, SHA256: f.SHA256, Mode: f.Mode, Role: f.Role,
		})
	}
	if len(files) == 0 {
		return nil
	}
	return files
}

// manifestObjectKey derives the manifest.json object key from a nail-pack
// asset_ref (skills/<forge_id>/nail_pack.zip → skills/<forge_id>/manifest.json).
// ok=false when the ref is not a nail_pack.zip artifact, so non-nail
// assets never trigger a spurious object read.
func manifestObjectKey(assetRef string) (string, bool) {
	if !strings.HasSuffix(assetRef, "/"+nailPackBase) {
		return "", false
	}
	return strings.TrimSuffix(assetRef, nailPackBase) + manifestBase, true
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

func runeLen(s string) int { return len([]rune(s)) }

// normalizeTags trims, drops empties, de-dupes (order-preserving), and
// enforces the count/length caps. ok=false when a tag is over-length or
// there are too many distinct tags; an empty/absent input is valid and
// yields an empty slice.
func normalizeTags(tags []string) ([]string, bool) {
	out := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, raw := range tags {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		if runeLen(t) > maxTagRunes {
			return nil, false
		}
		if seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) > maxTags {
		return nil, false
	}
	return out, true
}

func paidOrderStatus(status string) bool {
	switch status {
	case "paid", "fulfilled":
		return true
	default:
		return false
	}
}
