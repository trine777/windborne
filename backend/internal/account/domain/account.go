package domain

import "time"

type AccountStatus string

const (
	AccountStatusActive    AccountStatus = "active"
	AccountStatusSuspended AccountStatus = "suspended"
)

// Provider closed set = identities.provider CHECK (migration 0001).
const (
	ProviderAccount = "account"
	ProviderWallet  = "wallet"
	ProviderWechat  = "wechat" // P1 deferred (SECURITY_DESIGN S8); enum kept for zero-migration enablement
)

type Account struct {
	ID        string
	Status    AccountStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Identity struct {
	ID          string
	AccountID   string
	Provider    string
	ProviderUID string
	LinkedAt    time.Time
}

type Credential struct {
	ID        string
	AccountID string
	Kind      string // password
	Hash      string // argon2id encoded, never plaintext
	CreatedAt time.Time
}

// RefreshToken is one row of the ledger-style rotating refresh subsystem
// (SECURITY_DESIGN S2): plaintext never stored, rotated_to marks
// consumption, family-wide revocation on reuse.
type RefreshToken struct {
	ID        string
	AccountID string
	FamilyID  string
	TokenHash string
	IssuedAt  time.Time
	ExpiresAt time.Time
	RotatedTo string // non-empty = consumed
	RevokedAt *time.Time
}

// OneTimeToken backs the operator reset-credential -> password/reset
// chain (api_spec §9.2): 30min TTL, single consumption.
type OneTimeToken struct {
	ID         string
	AccountID  string
	TokenHash  string
	Purpose    string // password_reset
	IssuedAt   time.Time
	ExpiresAt  time.Time
	ConsumedAt *time.Time
}

// EmailVerificationChallenge proves ownership of an email address before
// account registration. The plaintext code is delivered once and only its
// hash is stored.
type EmailVerificationChallenge struct {
	ID         string
	Email      string
	CodeHash   string
	Purpose    string // register_verify
	IssuedAt   time.Time
	ExpiresAt  time.Time
	Attempts   int
	ConsumedAt *time.Time
	RequestIP  string
}

// Nonce is the wallet-login challenge (ConsumeOnce semantics).
type Nonce struct {
	Address    string
	Value      string
	IssuedAt   time.Time
	ExpiresAt  time.Time
	ConsumedAt *time.Time
}

// LedgerEntry is one append-only credit_ledger row; UNIQUE(account_id,
// ref_no) is the credit idempotency floor (INV-W3).
type LedgerEntry struct {
	ID        string
	AccountID string
	Delta     int64
	Reason    string // recharge | forge_commit
	RefNo     string
	CreatedAt time.Time
}

const (
	LedgerReasonRecharge    = "recharge"
	LedgerReasonForgeCommit = "forge_commit"
)
