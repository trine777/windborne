package app

import (
	"context"
	"errors"
	"time"

	"github.com/windborne/backend/internal/account/domain"
)

// Storage-level sentinel errors translated by services into api_spec
// error codes.
var (
	// ErrNotFound means the requested row does not exist.
	ErrNotFound = errors.New("not found")
	// ErrIdentityConflict means (provider, provider_uid) is already
	// owned by another account (uq_identity_provider).
	ErrIdentityConflict = errors.New("identity conflict")
	// ErrDuplicate is a generic unique-constraint hit (uq_ledger_acct_ref,
	// uq_reservation_acct_ref, uq_refresh_hash, ...).
	ErrDuplicate = errors.New("duplicate row")
)

// Store is the account_db repository port. The Postgres implementation
// lives in internal/account/pg; tests use the in-memory MemStore.
//
// InTx runs fn atomically (serializable in Postgres, 40001-retried);
// every write — including outbox rows — happens inside that tx.
type Store interface {
	InTx(ctx context.Context, fn func(tx Tx) error) error

	// Read side (outside any tx).
	GetWallet(ctx context.Context, accountID string) (domain.Wallet, error)
	GetAccount(ctx context.Context, accountID string) (domain.Account, error)
	ListIdentities(ctx context.Context, accountID string) ([]domain.Identity, error)
	// LedgerPage returns up to limit+1 entries ordered (created_at DESC,
	// id DESC), starting strictly after the cursor when present.
	LedgerPage(ctx context.Context, accountID string, cursorCreatedAt *time.Time, cursorID string, limit int) ([]domain.LedgerEntry, error)
	RecentLedger(ctx context.Context, accountID string, limit int) ([]domain.LedgerEntry, error)
	HeldReservations(ctx context.Context, accountID string) ([]domain.Reservation, error)
	// ExpiredHeldReservations feeds the TTL sweeper.
	ExpiredHeldReservations(ctx context.Context, now time.Time, limit int) ([]domain.Reservation, error)
	// AuditLedgerInvariants returns the number of accounts violating
	// balance == SUM(ledger.delta) or reserved == SUM(held paid amount).
	AuditLedgerInvariants(ctx context.Context) (int, error)
	// OutboxStats powers GET /internal/ops/outbox.
	OutboxStats(ctx context.Context) (unsent int64, oldestAge time.Duration, err error)
}

// Tx is the write surface available inside Store.InTx.
type Tx interface {
	// accounts / identities / credentials
	InsertAccount(ctx context.Context, a domain.Account) error
	GetAccount(ctx context.Context, accountID string) (domain.Account, error)
	UpdateAccountStatus(ctx context.Context, accountID string, status domain.AccountStatus, now time.Time) error
	InsertIdentity(ctx context.Context, id domain.Identity) error // ErrIdentityConflict on unique hit
	FindIdentity(ctx context.Context, provider, providerUID string) (domain.Identity, error)
	UpsertPasswordCredential(ctx context.Context, c domain.Credential) error
	GetPasswordCredential(ctx context.Context, accountID string) (domain.Credential, error)

	// wallet / reservations / ledger
	EnsureWallet(ctx context.Context, accountID string, freeForgeQuota int, now time.Time) error
	GetWallet(ctx context.Context, accountID string) (domain.Wallet, error)
	SaveWallet(ctx context.Context, w domain.Wallet) error
	FindReservationByRef(ctx context.Context, accountID, refNo string) (domain.Reservation, error)
	GetReservation(ctx context.Context, reservationID string) (domain.Reservation, error)
	InsertReservation(ctx context.Context, r domain.Reservation) error // ErrDuplicate on uq_reservation_acct_ref
	UpdateReservation(ctx context.Context, r domain.Reservation) error
	CountHeldFreeReservations(ctx context.Context, accountID string) (int, error)
	FindLedgerByRef(ctx context.Context, accountID, refNo string) (domain.LedgerEntry, error)
	InsertLedger(ctx context.Context, e domain.LedgerEntry) error // ErrDuplicate on uq_ledger_acct_ref

	// refresh tokens (S2 ledger)
	FindRefreshByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error)
	InsertRefresh(ctx context.Context, t domain.RefreshToken) error
	MarkRefreshRotated(ctx context.Context, id, rotatedTo string) error
	RevokeRefresh(ctx context.Context, id string, now time.Time) error
	RevokeRefreshFamily(ctx context.Context, familyID string, now time.Time) error
	RevokeAccountRefresh(ctx context.Context, accountID string, now time.Time) error

	// nonces (ConsumeOnce)
	InsertNonce(ctx context.Context, n domain.Nonce) error
	GetNonce(ctx context.Context, address, value string) (domain.Nonce, error)
	ConsumeNonce(ctx context.Context, address, value string, now time.Time) error

	// one-time tokens (password reset)
	InsertOneTimeToken(ctx context.Context, t domain.OneTimeToken) error
	FindOneTimeTokenByHash(ctx context.Context, tokenHash string) (domain.OneTimeToken, error)
	ConsumeOneTimeToken(ctx context.Context, id string, now time.Time) error

	// email verification challenges (registration)
	InsertEmailVerificationChallenge(ctx context.Context, c domain.EmailVerificationChallenge) error
	LatestEmailVerificationChallenge(ctx context.Context, email, purpose string) (domain.EmailVerificationChallenge, error)
	FindEmailVerificationChallengeByHash(ctx context.Context, codeHash, purpose string) (domain.EmailVerificationChallenge, error)
	IncrementEmailVerificationAttempts(ctx context.Context, id string) error
	ConsumeEmailVerificationChallenge(ctx context.Context, id string, now time.Time) error
	CountRecentEmailVerificationByIP(ctx context.Context, requestIP string, since time.Time) (int, error)

	// outbox (same tx as the state change)
	AppendOutbox(ctx context.Context, eventID, aggregateID, eventType string, payload any, occurredAt time.Time) error
}
