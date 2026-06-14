package entitlement

import (
	"crypto/rand"
	"errors"
	"fmt"
	"time"
)

type Kind string

const (
	KindAsset Kind = "asset"
)

type Status string

const (
	StatusActive Status = "active"
)

var (
	ErrValidation             = errors.New("validation error")
	ErrAssetNotEntitled       = errors.New("asset not entitled")
	ErrDownloadPending        = errors.New("download pending")
	ErrAssetGone              = errors.New("asset gone")
	ErrObjectStoreUnavailable = errors.New("object store unavailable")
)

// AssetCategory closed set (skills_rename_assetize_spec §B): the
// descriptive bucket the owner files an assetized skill under.
const (
	CategorySkill   = "skill"
	CategoryDataset = "dataset"
	CategoryPrompt  = "prompt"
	CategoryDoc     = "doc"
	CategoryOther   = "other"
)

var validCategories = map[string]bool{
	CategorySkill: true, CategoryDataset: true, CategoryPrompt: true,
	CategoryDoc: true, CategoryOther: true,
}

// Asset-detail form-field caps (skills_rename_assetize_spec §B).
const (
	maxTitleRunes       = 120
	maxSummaryRunes     = 600
	maxPositioningRunes = 280
	maxTags             = 12
	maxTagRunes         = 24
)

// AssetDetail is one asset_details row: the descriptive form an owner
// fills when assetizing a skill into the library. Keyed by
// (account_id, asset_ref); orthogonal to the entitlement grant itself.
type AssetDetail struct {
	AccountID     string
	AssetRef      string
	Title         string
	Summary       string
	Category      string
	Tags          []string
	Positioning   string
	SourceSkillID string
	CreatedAt     time.Time
	UpdatedAt     time.Time

	// GrantedAt is the entitlement grant time, populated transiently for
	// the detail read (not an asset_details column).
	GrantedAt time.Time

	// Files is the real per-file content listing read transiently from the
	// nail package's Go-owned manifest.json sibling object (not an
	// asset_details column); nil when the asset has no nail manifest
	// (purchased non-nail bundles) or the object store is unreachable.
	Files []AssetFile
}

// AssetFile is one manifest.files[] entry (forgeworker buildManifest
// §11.3): the real path/bytes/sha256 of a single file inside the nail
// package. mode/role are surfaced only when the manifest carries them.
type AssetFile struct {
	Path   string
	Bytes  int64
	SHA256 string
	Mode   string
	Role   string
}

// DownloadPendingRetryAfter is the 202 grant-in-flight retry hint
// (policy, not a contract constant — entitlement L3 §9 T-1).
const DownloadPendingRetryAfter = 3 * time.Second

type Entitlement struct {
	ID           string
	AccountID    string
	Kind         Kind
	Ref          string
	ValidityFrom *time.Time
	ValidityTo   *time.Time
	Status       Status
	GrantedAt    time.Time
	// RemovedAt is the library soft-remove marker (entitlement-0003 §决策2).
	// nil = in library; non-nil = removed from the library list. The grant
	// row + asset_details are retained (ownership/payment unaffected); a
	// re-grant/assetize resets it to nil. Download/check ignore it entirely.
	RemovedAt *time.Time

	// Detail is the optional assetized form metadata for this asset_ref
	// (library enrichment, LEFT JOIN asset_details). nil = no asset
	// detail filled (purchased asset / pre-assetize row); the frontend
	// falls back to the catalog title mapping.
	Detail *AssetDetail
}

func (e Entitlement) Active() bool {
	return e.Status == StatusActive
}

type AccessLogEntry struct {
	ID        string
	AccountID string
	AssetRef  string
	IssuedAt  time.Time
}

type SignedAssetURL struct {
	URL       string
	ExpiresAt time.Time
}

// NewUUID returns an RFC 4122 version-4 UUID. go.mod is frozen for this
// task, so we avoid taking google/uuid as a direct dependency.
func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("uuid entropy: %w", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
