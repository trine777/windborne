package account

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

type AccountStatus string

const (
	AccountStatusActive    AccountStatus = "active"
	AccountStatusSuspended AccountStatus = "suspended"
)

type IdentityProvider string

const (
	IdentityProviderAccount IdentityProvider = "account"
	IdentityProviderWallet  IdentityProvider = "wallet"
	IdentityProviderWechat  IdentityProvider = "wechat"
)

type CredentialKind string

const CredentialKindPassword CredentialKind = "password"

type ReservationKind string

const (
	ReservationKindPaid ReservationKind = "paid"
	ReservationKindFree ReservationKind = "free"
)

type ReservationState string

const (
	ReservationStateHeld      ReservationState = "held"
	ReservationStateCommitted ReservationState = "committed"
	ReservationStateReleased  ReservationState = "released"
)

type IdempotencyStatus string

const (
	IdempotencyStatusInProgress IdempotencyStatus = "in_progress"
	IdempotencyStatusCompleted  IdempotencyStatus = "completed"
	IdempotencyStatusFailed     IdempotencyStatus = "failed"
)

type OneTimeTokenPurpose string

const OneTimeTokenPurposePasswordReset OneTimeTokenPurpose = "password_reset"

// Account is the root identity record for the account service.
type Account struct {
	ID        string        `gorm:"type:uuid;primaryKey" json:"id"`
	Status    AccountStatus `gorm:"type:text;not null;default:active" json:"status"`
	CreatedAt time.Time     `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt time.Time     `gorm:"not null;default:now()" json:"updated_at"`
}

// Identity links an account to an auth provider principal.
type Identity struct {
	ID          string           `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID   string           `gorm:"type:uuid;not null;index" json:"account_id"`
	Provider    IdentityProvider `gorm:"type:text;not null;uniqueIndex:uq_identities_provider_uid" json:"provider"`
	ProviderUID string           `gorm:"type:text;not null;uniqueIndex:uq_identities_provider_uid" json:"provider_uid"`
	UnionID     string           `gorm:"type:text" json:"union_id,omitempty"`
	LinkedAt    time.Time        `gorm:"not null;default:now()" json:"linked_at"`
}

// Credential stores password verifier material only; plaintext credentials never persist.
type Credential struct {
	ID        string         `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID string         `gorm:"type:uuid;not null;index;uniqueIndex:uq_credential_password,where:kind = 'password'" json:"account_id"`
	Kind      CredentialKind `gorm:"type:text;not null;default:password" json:"kind"`
	Hash      string         `gorm:"type:text;not null" json:"-"`
	CreatedAt time.Time      `gorm:"not null;default:now()" json:"created_at"`
}

// RefreshToken is a ledger-style rotating refresh token row.
type RefreshToken struct {
	ID        string     `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID string     `gorm:"type:uuid;not null;index:ix_refresh_tokens_account_expiry,priority:1" json:"account_id"`
	FamilyID  string     `gorm:"type:uuid;not null;index:ix_refresh_tokens_family_active,where:revoked_at IS NULL" json:"family_id"`
	TokenHash string     `gorm:"type:text;not null;uniqueIndex:uq_refresh_tokens_hash" json:"-"`
	IssuedAt  time.Time  `gorm:"not null;default:now()" json:"issued_at"`
	ExpiresAt time.Time  `gorm:"not null;index:ix_refresh_tokens_account_expiry,priority:2" json:"expires_at"`
	RotatedTo *string    `gorm:"type:uuid" json:"rotated_to,omitempty"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

// Wallet tracks paid credits, held credits, and the one-successful-free-forge quota.
type Wallet struct {
	AccountID      string    `gorm:"type:uuid;primaryKey" json:"account_id"`
	Balance        int64     `gorm:"not null;default:0" json:"balance"`
	Reserved       int64     `gorm:"not null;default:0" json:"reserved"`
	FreeForgeQuota int       `gorm:"not null;default:1" json:"free_forge_quota"`
	UpdatedAt      time.Time `gorm:"not null;default:now()" json:"updated_at"`
}

// Reservation is the idempotency and terminal-state floor for forge billing holds.
type Reservation struct {
	ID        string           `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID string           `gorm:"type:uuid;not null;uniqueIndex:uq_reservations_account_ref,priority:1;index:ix_reservations_account_created,priority:1" json:"account_id"`
	Amount    int64            `gorm:"not null" json:"amount"`
	Kind      ReservationKind  `gorm:"type:text;not null" json:"kind"`
	RefNo     string           `gorm:"type:text;not null;uniqueIndex:uq_reservations_account_ref,priority:2" json:"ref_no"`
	State     ReservationState `gorm:"type:text;not null;default:held;index:ix_reservations_sweep,priority:1,where:state = 'held'" json:"state"`
	ExpiresAt time.Time        `gorm:"not null;index:ix_reservations_sweep,priority:2,where:state = 'held'" json:"expires_at"`
	CreatedAt time.Time        `gorm:"not null;default:now();index:ix_reservations_account_created,priority:2,sort:desc" json:"created_at"`
	UpdatedAt time.Time        `gorm:"not null;default:now()" json:"updated_at"`
}

// CreditLedger records each wallet credit/debit fact for audit and idempotency.
type CreditLedger struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID string    `gorm:"type:uuid;not null;uniqueIndex:uq_credit_ledger_account_ref,priority:1;index:ix_credit_ledger_account_created,priority:1" json:"account_id"`
	Delta     int64     `gorm:"not null" json:"delta"`
	Reason    string    `gorm:"type:text;not null" json:"reason"`
	RefNo     string    `gorm:"type:text;not null;uniqueIndex:uq_credit_ledger_account_ref,priority:2" json:"ref_no"`
	CreatedAt time.Time `gorm:"not null;default:now();index:ix_credit_ledger_account_created,priority:2,sort:desc" json:"created_at"`
}

func (CreditLedger) TableName() string { return "credit_ledger" }

// IdempotencyKey stores write responses for replay-safe client retries.
type IdempotencyKey struct {
	Key         string          `gorm:"type:text;primaryKey" json:"key"`
	Endpoint    string          `gorm:"type:text;not null" json:"endpoint"`
	AccountID   string          `gorm:"type:uuid;not null" json:"account_id"`
	RequestHash string          `gorm:"type:text;not null" json:"request_hash"`
	Response    json.RawMessage `gorm:"type:jsonb" json:"response,omitempty"`
	CreatedAt   time.Time       `gorm:"not null;default:now()" json:"created_at"`
	ExpiresAt   time.Time       `gorm:"not null;index:ix_idempotency_keys_expiry" json:"expires_at"`
}

// OutboxEvent is the durable publish queue for account-domain integration events.
type OutboxEvent struct {
	ID          string          `gorm:"type:uuid;primaryKey" json:"id"`
	AggregateID string          `gorm:"type:uuid;not null" json:"aggregate_id"`
	EventType   string          `gorm:"type:text;not null" json:"event_type"`
	Payload     json.RawMessage `gorm:"type:jsonb;not null" json:"payload"`
	OccurredAt  time.Time       `gorm:"not null;default:now();index:ix_outbox_unsent,where:sent_at IS NULL" json:"occurred_at"`
	SentAt      *time.Time      `json:"sent_at,omitempty"`
}

func (OutboxEvent) TableName() string { return "outbox" }

// OneTimeToken backs operator-issued, single-use password reset tokens.
type OneTimeToken struct {
	ID         string              `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID  string              `gorm:"type:uuid;not null" json:"account_id"`
	TokenHash  string              `gorm:"type:text;not null;uniqueIndex:uq_one_time_tokens_hash" json:"-"`
	Purpose    OneTimeTokenPurpose `gorm:"type:text;not null" json:"purpose"`
	IssuedAt   time.Time           `gorm:"not null;default:now()" json:"issued_at"`
	ExpiresAt  time.Time           `gorm:"not null;index:ix_one_time_tokens_expiry" json:"expires_at"`
	ConsumedAt *time.Time          `json:"consumed_at,omitempty"`
}

// Nonce is a single-use wallet-login challenge.
type Nonce struct {
	Address    string     `gorm:"type:text;primaryKey" json:"address"`
	Nonce      string     `gorm:"type:text;primaryKey" json:"nonce"`
	IssuedAt   time.Time  `gorm:"not null;default:now()" json:"issued_at"`
	ConsumedAt *time.Time `json:"consumed_at,omitempty"`
	ExpiresAt  time.Time  `gorm:"not null;index:ix_nonces_expiry" json:"expires_at"`
}

var Models = []any{
	&Account{},
	&Identity{},
	&Credential{},
	&RefreshToken{},
	&Wallet{},
	&Reservation{},
	&CreditLedger{},
	&IdempotencyKey{},
	&OutboxEvent{},
	&OneTimeToken{},
	&Nonce{},
}

var ErrInsufficient = errors.New("余额不足")

type Repo struct{ db *gorm.DB }

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) Balance(accountID string) (int64, error) {
	var w Wallet
	if err := r.db.Where("account_id = ?", accountID).First(&w).Error; err != nil {
		return 0, err
	}
	return w.Balance, nil
}

// Adjust is a small compatibility helper for credit-only changes; full reservation
// transitions belong in the account service layer.
func (r *Repo) Adjust(accountID string, delta int64, reason, refNo string) (int64, error) {
	var balance int64
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if refNo != "" {
			var n int64
			tx.Model(&CreditLedger{}).Where("account_id = ? AND ref_no = ?", accountID, refNo).Count(&n)
			if n > 0 {
				var w Wallet
				if e := tx.Where("account_id = ?", accountID).First(&w).Error; e != nil {
					return e
				}
				balance = w.Balance
				return nil // 已处理过，幂等返回
			}
		}
		var w Wallet
		if e := tx.Clauses().Where("account_id = ?", accountID).First(&w).Error; e != nil {
			return e
		}
		if w.Balance+delta < 0 {
			return ErrInsufficient
		}
		if w.Reserved > w.Balance+delta {
			return ErrInsufficient
		}
		w.Balance += delta
		if e := tx.Save(&w).Error; e != nil {
			return e
		}
		if e := tx.Create(&CreditLedger{AccountID: accountID, Delta: delta, Reason: reason, RefNo: refNo}).Error; e != nil {
			return e
		}
		balance = w.Balance
		return nil
	})
	return balance, err
}
