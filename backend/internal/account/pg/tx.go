package pg

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/windborne/backend/internal/account/app"
	"github.com/windborne/backend/internal/account/domain"
	"github.com/windborne/backend/internal/shared/bus"
)

type pgTx struct {
	tx pgx.Tx
}

var _ app.Tx = (*pgTx)(nil)

// ---- accounts / identities / credentials ----

func (t *pgTx) InsertAccount(ctx context.Context, a domain.Account) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO accounts (id, status, created_at, updated_at) VALUES ($1, $2, $3, $4)`,
		a.ID, a.Status, a.CreatedAt, a.UpdatedAt)
	return translate(err)
}

func (t *pgTx) GetAccount(ctx context.Context, accountID string) (domain.Account, error) {
	return getAccount(ctx, t.tx, accountID)
}

func (t *pgTx) UpdateAccountStatus(ctx context.Context, accountID string, status domain.AccountStatus, now time.Time) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE accounts SET status = $2, updated_at = $3 WHERE id = $1`, accountID, status, now)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (t *pgTx) InsertIdentity(ctx context.Context, id domain.Identity) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO identities (id, account_id, provider, provider_uid, linked_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		id.ID, id.AccountID, id.Provider, id.ProviderUID, id.LinkedAt)
	return translate(err)
}

func (t *pgTx) FindIdentity(ctx context.Context, provider, providerUID string) (domain.Identity, error) {
	var id domain.Identity
	err := t.tx.QueryRow(ctx,
		`SELECT id, account_id, provider, provider_uid, linked_at
		   FROM identities WHERE provider = $1 AND provider_uid = $2`, provider, providerUID).
		Scan(&id.ID, &id.AccountID, &id.Provider, &id.ProviderUID, &id.LinkedAt)
	return id, translate(err)
}

func (t *pgTx) UpsertPasswordCredential(ctx context.Context, c domain.Credential) error {
	// uq_credential_password: one password row per account.
	_, err := t.tx.Exec(ctx, `DELETE FROM credentials WHERE account_id = $1 AND kind = 'password'`, c.AccountID)
	if err != nil {
		return translate(err)
	}
	_, err = t.tx.Exec(ctx,
		`INSERT INTO credentials (id, account_id, kind, hash, created_at)
		 VALUES ($1, $2, 'password', $3, $4)`,
		c.ID, c.AccountID, c.Hash, c.CreatedAt)
	return translate(err)
}

func (t *pgTx) GetPasswordCredential(ctx context.Context, accountID string) (domain.Credential, error) {
	var c domain.Credential
	err := t.tx.QueryRow(ctx,
		`SELECT id, account_id, kind, hash, created_at
		   FROM credentials WHERE account_id = $1 AND kind = 'password'`, accountID).
		Scan(&c.ID, &c.AccountID, &c.Kind, &c.Hash, &c.CreatedAt)
	return c, translate(err)
}

// ---- wallet / reservations / ledger ----

func (t *pgTx) EnsureWallet(ctx context.Context, accountID string, freeForgeQuota int, now time.Time) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO wallets (account_id, balance, reserved, free_forge_quota, updated_at)
		 VALUES ($1, 0, 0, $2, $3) ON CONFLICT (account_id) DO NOTHING`,
		accountID, freeForgeQuota, now)
	return translate(err)
}

func (t *pgTx) GetWallet(ctx context.Context, accountID string) (domain.Wallet, error) {
	return getWallet(ctx, t.tx, accountID)
}

func (t *pgTx) SaveWallet(ctx context.Context, w domain.Wallet) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE wallets SET balance = $2, reserved = $3, free_forge_quota = $4, updated_at = $5
		  WHERE account_id = $1`,
		w.AccountID, w.Balance, w.Reserved, w.FreeForgeQuota, w.UpdatedAt)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (t *pgTx) FindReservationByRef(ctx context.Context, accountID, refNo string) (domain.Reservation, error) {
	return scanReservation(t.tx.QueryRow(ctx,
		`SELECT id, account_id, amount, kind, ref_no, state, expires_at, created_at
		   FROM reservations WHERE account_id = $1 AND ref_no = $2`, accountID, refNo))
}

func (t *pgTx) GetReservation(ctx context.Context, reservationID string) (domain.Reservation, error) {
	return scanReservation(t.tx.QueryRow(ctx,
		`SELECT id, account_id, amount, kind, ref_no, state, expires_at, created_at
		   FROM reservations WHERE id = $1`, reservationID))
}

func (t *pgTx) InsertReservation(ctx context.Context, r domain.Reservation) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO reservations (id, account_id, amount, kind, ref_no, state, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		r.ID, r.AccountID, r.Amount, r.Kind, r.RefNo, r.State, r.ExpiresAt, r.UpdatedAt)
	return translate(err)
}

func (t *pgTx) UpdateReservation(ctx context.Context, r domain.Reservation) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE reservations SET state = $2, expires_at = $3 WHERE id = $1`,
		r.ID, r.State, r.ExpiresAt)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (t *pgTx) CountHeldFreeReservations(ctx context.Context, accountID string) (int, error) {
	var n int
	err := t.tx.QueryRow(ctx,
		`SELECT count(*) FROM reservations
		  WHERE account_id = $1 AND kind = 'free' AND state = 'held'`, accountID).Scan(&n)
	return n, translate(err)
}

func (t *pgTx) FindLedgerByRef(ctx context.Context, accountID, refNo string) (domain.LedgerEntry, error) {
	var e domain.LedgerEntry
	err := t.tx.QueryRow(ctx,
		`SELECT id, account_id, delta, reason, ref_no, created_at
		   FROM credit_ledger WHERE account_id = $1 AND ref_no = $2`, accountID, refNo).
		Scan(&e.ID, &e.AccountID, &e.Delta, &e.Reason, &e.RefNo, &e.CreatedAt)
	return e, translate(err)
}

func (t *pgTx) InsertLedger(ctx context.Context, e domain.LedgerEntry) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO credit_ledger (id, account_id, delta, reason, ref_no, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		e.ID, e.AccountID, e.Delta, e.Reason, e.RefNo, e.CreatedAt)
	return translate(err)
}

// ---- refresh tokens (S2 ledger) ----

func (t *pgTx) FindRefreshByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	var r domain.RefreshToken
	var rotatedTo *string
	err := t.tx.QueryRow(ctx,
		`SELECT id, account_id, family_id, token_hash, issued_at, expires_at, rotated_to, revoked_at
		   FROM refresh_tokens WHERE token_hash = $1`, tokenHash).
		Scan(&r.ID, &r.AccountID, &r.FamilyID, &r.TokenHash, &r.IssuedAt, &r.ExpiresAt, &rotatedTo, &r.RevokedAt)
	if rotatedTo != nil {
		r.RotatedTo = *rotatedTo
	}
	return r, translate(err)
}

func (t *pgTx) InsertRefresh(ctx context.Context, r domain.RefreshToken) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO refresh_tokens (id, account_id, family_id, token_hash, issued_at, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		r.ID, r.AccountID, r.FamilyID, r.TokenHash, r.IssuedAt, r.ExpiresAt)
	return translate(err)
}

func (t *pgTx) MarkRefreshRotated(ctx context.Context, id, rotatedTo string) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE refresh_tokens SET rotated_to = $2 WHERE id = $1`, id, rotatedTo)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (t *pgTx) RevokeRefresh(ctx context.Context, id string, now time.Time) error {
	_, err := t.tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL`, id, now)
	return translate(err)
}

func (t *pgTx) RevokeRefreshFamily(ctx context.Context, familyID string, now time.Time) error {
	_, err := t.tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $2 WHERE family_id = $1 AND revoked_at IS NULL`, familyID, now)
	return translate(err)
}

func (t *pgTx) RevokeAccountRefresh(ctx context.Context, accountID string, now time.Time) error {
	_, err := t.tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $2 WHERE account_id = $1 AND revoked_at IS NULL`, accountID, now)
	return translate(err)
}

// ---- nonces ----

func (t *pgTx) InsertNonce(ctx context.Context, n domain.Nonce) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO nonces (address, nonce, issued_at, expires_at) VALUES ($1, $2, $3, $4)`,
		n.Address, n.Value, n.IssuedAt, n.ExpiresAt)
	return translate(err)
}

func (t *pgTx) GetNonce(ctx context.Context, address, value string) (domain.Nonce, error) {
	var n domain.Nonce
	err := t.tx.QueryRow(ctx,
		`SELECT address, nonce, issued_at, expires_at, consumed_at
		   FROM nonces WHERE address = $1 AND nonce = $2`, address, value).
		Scan(&n.Address, &n.Value, &n.IssuedAt, &n.ExpiresAt, &n.ConsumedAt)
	return n, translate(err)
}

func (t *pgTx) ConsumeNonce(ctx context.Context, address, value string, now time.Time) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE nonces SET consumed_at = $3 WHERE address = $1 AND nonce = $2 AND consumed_at IS NULL`,
		address, value, now)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

// ---- one-time tokens ----

func (t *pgTx) InsertOneTimeToken(ctx context.Context, token domain.OneTimeToken) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO one_time_tokens (id, account_id, token_hash, purpose, issued_at, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		token.ID, token.AccountID, token.TokenHash, token.Purpose, token.IssuedAt, token.ExpiresAt)
	return translate(err)
}

func (t *pgTx) FindOneTimeTokenByHash(ctx context.Context, tokenHash string) (domain.OneTimeToken, error) {
	var token domain.OneTimeToken
	err := t.tx.QueryRow(ctx,
		`SELECT id, account_id, token_hash, purpose, issued_at, expires_at, consumed_at
		   FROM one_time_tokens WHERE token_hash = $1`, tokenHash).
		Scan(&token.ID, &token.AccountID, &token.TokenHash, &token.Purpose,
			&token.IssuedAt, &token.ExpiresAt, &token.ConsumedAt)
	return token, translate(err)
}

func (t *pgTx) ConsumeOneTimeToken(ctx context.Context, id string, now time.Time) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE one_time_tokens SET consumed_at = $2 WHERE id = $1 AND consumed_at IS NULL`, id, now)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

// ---- email verification challenges ----

func (t *pgTx) InsertEmailVerificationChallenge(ctx context.Context, c domain.EmailVerificationChallenge) error {
	_, err := t.tx.Exec(ctx,
		`INSERT INTO email_verification_challenges
		   (id, email, code_hash, purpose, issued_at, expires_at, attempts, consumed_at, request_ip)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		c.ID, c.Email, c.CodeHash, c.Purpose, c.IssuedAt, c.ExpiresAt, c.Attempts, c.ConsumedAt, c.RequestIP)
	return translate(err)
}

func (t *pgTx) LatestEmailVerificationChallenge(ctx context.Context, email, purpose string) (domain.EmailVerificationChallenge, error) {
	var c domain.EmailVerificationChallenge
	err := t.tx.QueryRow(ctx,
		`SELECT id, email, code_hash, purpose, issued_at, expires_at, attempts, consumed_at, request_ip
		   FROM email_verification_challenges
		  WHERE email = $1 AND purpose = $2
		  ORDER BY issued_at DESC, id DESC
		  LIMIT 1`, email, purpose).
		Scan(&c.ID, &c.Email, &c.CodeHash, &c.Purpose, &c.IssuedAt, &c.ExpiresAt, &c.Attempts, &c.ConsumedAt, &c.RequestIP)
	return c, translate(err)
}

func (t *pgTx) FindEmailVerificationChallengeByHash(ctx context.Context, codeHash, purpose string) (domain.EmailVerificationChallenge, error) {
	var c domain.EmailVerificationChallenge
	err := t.tx.QueryRow(ctx,
		`SELECT id, email, code_hash, purpose, issued_at, expires_at, attempts, consumed_at, request_ip
		   FROM email_verification_challenges
		  WHERE code_hash = $1 AND purpose = $2`, codeHash, purpose).
		Scan(&c.ID, &c.Email, &c.CodeHash, &c.Purpose, &c.IssuedAt, &c.ExpiresAt, &c.Attempts, &c.ConsumedAt, &c.RequestIP)
	return c, translate(err)
}

func (t *pgTx) IncrementEmailVerificationAttempts(ctx context.Context, id string) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE email_verification_challenges SET attempts = attempts + 1 WHERE id = $1`, id)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (t *pgTx) ConsumeEmailVerificationChallenge(ctx context.Context, id string, now time.Time) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE email_verification_challenges SET consumed_at = $2 WHERE id = $1 AND consumed_at IS NULL`, id, now)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (t *pgTx) CountRecentEmailVerificationByIP(ctx context.Context, requestIP string, since time.Time) (int, error) {
	var n int
	err := t.tx.QueryRow(ctx,
		`SELECT count(*) FROM email_verification_challenges
		  WHERE request_ip = $1 AND issued_at >= $2`, requestIP, since).Scan(&n)
	return n, translate(err)
}

// ---- outbox ----

func (t *pgTx) AppendOutbox(ctx context.Context, eventID, aggregateID, eventType string, payload any, occurredAt time.Time) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return translate(bus.InsertOutboxTx(ctx, t.tx, bus.OutboxRow{
		ID:          eventID,
		AggregateID: aggregateID,
		EventType:   eventType,
		Payload:     raw,
		OccurredAt:  occurredAt,
	}))
}
