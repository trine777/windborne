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
