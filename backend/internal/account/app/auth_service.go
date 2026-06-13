package app

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/windborne/backend/internal/account/domain"
	sharedauth "github.com/windborne/backend/internal/shared/auth"
	"github.com/windborne/backend/internal/shared/events"
)

// TokenPair is the {jwt, refresh} response of the login family.
type TokenPair struct {
	JWT     string
	Refresh string

	refreshID string
}

// AuthConfig wires the SECURITY_DESIGN S1/S2/S6 knobs.
type AuthConfig struct {
	PrivateKey       ed25519.PrivateKey
	KeyID            string
	AccessTTL        time.Duration
	RefreshTTL       time.Duration
	NonceTTL         time.Duration
	ResetTokenTTL    time.Duration
	EmailVerifyTTL   time.Duration
	PasswordParams   PasswordParams
	LockoutThreshold int
	LockoutDuration  time.Duration
	Verifier         SignatureVerifier
	Mailer           Mailer
	// ChallengeDomain is the domain embedded in the wallet challenge
	// message (anti-phishing scope; defaults to windborneos.com).
	ChallengeDomain string
}

type AuthService struct {
	store           Store
	metrics         *Metrics
	logger          *slog.Logger
	privateKey      ed25519.PrivateKey
	keyID           string
	accessTTL       time.Duration
	refreshTTL      time.Duration
	nonceTTL        time.Duration
	resetTokenTTL   time.Duration
	emailVerifyTTL  time.Duration
	passwordParams  PasswordParams
	lockout         *Lockout
	verifier        SignatureVerifier
	mailer          Mailer
	challengeDomain string
	now             func() time.Time
	newID           func() string
}

func NewAuthService(store Store, m *Metrics, logger *slog.Logger, cfg AuthConfig) *AuthService {
	if m == nil {
		m = NewTestMetrics()
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if cfg.AccessTTL <= 0 {
		cfg.AccessTTL = 15 * time.Minute
	}
	if cfg.RefreshTTL <= 0 {
		cfg.RefreshTTL = 30 * 24 * time.Hour
	}
	if cfg.NonceTTL <= 0 {
		cfg.NonceTTL = 5 * time.Minute
	}
	if cfg.ResetTokenTTL <= 0 {
		cfg.ResetTokenTTL = 30 * time.Minute
	}
	if cfg.EmailVerifyTTL <= 0 {
		cfg.EmailVerifyTTL = 10 * time.Minute
	}
	if cfg.Verifier == nil {
		cfg.Verifier = NewChainVerifier()
	}
	if cfg.Mailer == nil {
		cfg.Mailer = disabledMailer{}
	}
	if cfg.ChallengeDomain == "" {
		cfg.ChallengeDomain = "windborneos.com"
	}
	now := func() time.Time { return time.Now().UTC() }
	return &AuthService{
		store:           store,
		metrics:         m,
		logger:          logger,
		privateKey:      cfg.PrivateKey,
		keyID:           cfg.KeyID,
		accessTTL:       cfg.AccessTTL,
		refreshTTL:      cfg.RefreshTTL,
		nonceTTL:        cfg.NonceTTL,
		resetTokenTTL:   cfg.ResetTokenTTL,
		emailVerifyTTL:  cfg.EmailVerifyTTL,
		passwordParams:  normalizePasswordParams(cfg.PasswordParams),
		lockout:         NewLockout(cfg.LockoutThreshold, cfg.LockoutDuration, now),
		verifier:        cfg.Verifier,
		mailer:          cfg.Mailer,
		challengeDomain: cfg.ChallengeDomain,
		now:             now,
		newID:           newUUID,
	}
}

const (
	emailVerificationPurpose      = "register_verify"
	emailVerificationCodeAttempts = 5
	emailVerificationResendAfter  = 60 * time.Second
	emailVerificationIPWindow     = time.Minute
	emailVerificationIPMax        = 10
)

type EmailVerificationStart struct {
	MaskedEmail string
	ExpiresIn   int
	ResendAfter int
}

// RequestEmailVerification starts the registration email ownership proof.
// Anti-enumeration: once field validation and delivery availability pass,
// registered and unregistered emails return the same shape. Existing
// identities get a decoy challenge row but no mail.
func (s *AuthService) RequestEmailVerification(ctx context.Context, email, requestIP string) (EmailVerificationStart, error) {
	email = normalizeEmail(email)
	if !validAccountProviderUID(email) {
		return EmailVerificationStart{}, ErrValidation
	}
	if !s.mailerAvailable() {
		return EmailVerificationStart{}, ErrEmailUnavailable
	}
	now := s.now()
	result := EmailVerificationStart{
		MaskedEmail: maskEmail(email),
		ExpiresIn:   int(s.emailVerifyTTL.Seconds()),
		ResendAfter: int(emailVerificationResendAfter.Seconds()),
	}

	code, err := randomEmailVerificationCode()
	if err != nil {
		return EmailVerificationStart{}, err
	}
	codeHash := hashEmailVerificationCode(email, emailVerificationPurpose, code)
	var shouldSend bool
	expiresAt := now.Add(s.emailVerifyTTL)
	err = s.store.InTx(ctx, func(tx Tx) error {
		if latest, err := tx.LatestEmailVerificationChallenge(ctx, email, emailVerificationPurpose); err == nil {
			if now.Sub(latest.IssuedAt) < emailVerificationResendAfter {
				return ErrEmailVerificationRateLimited
			}
		} else if !errors.Is(err, ErrNotFound) {
			return err
		}
		if requestIP != "" {
			n, err := tx.CountRecentEmailVerificationByIP(ctx, requestIP, now.Add(-emailVerificationIPWindow))
			if err != nil {
				return err
			}
			if n >= emailVerificationIPMax {
				return ErrEmailVerificationRateLimited
			}
		}
		_, foundErr := tx.FindIdentity(ctx, domain.ProviderAccount, email)
		switch {
		case foundErr == nil:
			shouldSend = false
		case errors.Is(foundErr, ErrNotFound):
			shouldSend = true
		default:
			return foundErr
		}
		return tx.InsertEmailVerificationChallenge(ctx, domain.EmailVerificationChallenge{
			ID:        s.newID(),
			Email:     email,
			CodeHash:  codeHash,
			Purpose:   emailVerificationPurpose,
			IssuedAt:  now,
			ExpiresAt: expiresAt,
			RequestIP: requestIP,
		})
	})
	if err != nil {
		return EmailVerificationStart{}, err
	}
	if shouldSend {
		if err := s.mailer.SendEmailVerification(ctx, email, code, expiresAt); err != nil {
			s.logger.Error("email-verification mail delivery failed", slog.String("error", err.Error()))
			return EmailVerificationStart{}, ErrEmailUnavailable
		}
	}
	return result, nil
}

// Register creates account + identity + credential + wallet
// (free_forge_quota=1) in one tx with AccountRegistered/IdentityLinked
// outbox rows. (provider, provider_uid) conflict -> ErrIdentityConflict.
func (s *AuthService) Register(ctx context.Context, provider, providerUID, password, emailVerificationCode string) (domain.Account, TokenPair, error) {
	providerUID = normalizeProviderUID(provider, providerUID)
	if (provider != domain.ProviderAccount && provider != domain.ProviderWallet) || providerUID == "" {
		return domain.Account{}, TokenPair{}, ErrValidation
	}
	if provider == domain.ProviderAccount && (password == "" || !validAccountProviderUID(providerUID)) {
		// S11.1 (R3): account identifiers must be email-shaped — the
		// identifier is the recovery channel and v0.2 only has a mail
		// channel (phone support dropped by owner decision 2026-06-13).
		// Wallet identities (addresses) are untouched.
		return domain.Account{}, TokenPair{}, ErrValidation
	}
	if provider == domain.ProviderAccount && strings.TrimSpace(emailVerificationCode) == "" {
		return domain.Account{}, TokenPair{}, ErrEmailVerificationRequired
	}
	if password != "" && !validNewPassword(password) {
		return domain.Account{}, TokenPair{}, ErrValidation
	}

	var (
		account         domain.Account
		pair            TokenPair
		verificationErr error
	)
	err := s.store.InTx(ctx, func(tx Tx) error {
		if _, err := tx.FindIdentity(ctx, provider, providerUID); err == nil {
			return ErrIdentityConflict
		} else if !errors.Is(err, ErrNotFound) {
			return err
		}
		now := s.now()
		if provider == domain.ProviderAccount {
			if err := s.consumeEmailVerification(ctx, tx, providerUID, emailVerificationCode, now); err != nil {
				if errors.Is(err, ErrEmailVerificationInvalid) {
					verificationErr = err
					return nil
				}
				return err
			}
		}
		account = domain.Account{
			ID:        s.newID(),
			Status:    domain.AccountStatusActive,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := tx.InsertAccount(ctx, account); err != nil {
			return err
		}
		if err := tx.InsertIdentity(ctx, domain.Identity{
			ID:          s.newID(),
			AccountID:   account.ID,
			Provider:    provider,
			ProviderUID: providerUID,
			LinkedAt:    now,
		}); err != nil {
			return err
		}
		if password != "" {
			hash, err := HashPassword(password, s.passwordParams)
			if err != nil {
				return err
			}
			if err := tx.UpsertPasswordCredential(ctx, domain.Credential{
				ID:        s.newID(),
				AccountID: account.ID,
				Kind:      "password",
				Hash:      hash,
				CreatedAt: now,
			}); err != nil {
				return err
			}
		}
		if err := tx.EnsureWallet(ctx, account.ID, 1, now); err != nil {
			return err
		}
		if err := tx.AppendOutbox(ctx, s.newID(), account.ID, events.EventAccountRegistered, events.AccountRegistered{
			AccountID: account.ID,
			Provider:  provider,
		}, now); err != nil {
			return err
		}
		if err := tx.AppendOutbox(ctx, s.newID(), account.ID, events.EventIdentityLinked, events.IdentityLinked{
			AccountID:   account.ID,
			Provider:    provider,
			ProviderUID: providerUID,
		}, now.Add(time.Microsecond)); err != nil {
			return err
		}
		var err error
		pair, err = s.issueTokens(ctx, tx, account.ID, "")
		return err
	})
	if err != nil {
		return domain.Account{}, TokenPair{}, err
	}
	if verificationErr != nil {
		return domain.Account{}, TokenPair{}, verificationErr
	}
	s.metrics.Registrations.WithLabelValues(provider).Inc()
	return account, pair, nil
}

func (s *AuthService) consumeEmailVerification(ctx context.Context, tx Tx, email, code string, now time.Time) error {
	challenge, err := tx.LatestEmailVerificationChallenge(ctx, email, emailVerificationPurpose)
	if errors.Is(err, ErrNotFound) {
		return ErrEmailVerificationInvalid
	} else if err != nil {
		return err
	}
	if challenge.ConsumedAt != nil {
		return ErrEmailVerificationInvalid
	}
	if !now.Before(challenge.ExpiresAt) {
		return ErrEmailVerificationExpired
	}
	if challenge.Attempts >= emailVerificationCodeAttempts {
		return ErrEmailVerificationInvalid
	}
	if challenge.CodeHash != hashEmailVerificationCode(email, emailVerificationPurpose, strings.TrimSpace(code)) {
		if err := tx.IncrementEmailVerificationAttempts(ctx, challenge.ID); err != nil {
			return err
		}
		return ErrEmailVerificationInvalid
	}
	return tx.ConsumeEmailVerificationChallenge(ctx, challenge.ID, now)
}

// LoginPassword verifies credentials behind the S6 lockout gate: 5
// consecutive failures lock the identifier 15min; while locked the
// response stays AuthFailed (the 423 semantics never leak).
func (s *AuthService) LoginPassword(ctx context.Context, providerUID, password string) (TokenPair, error) {
	if providerUID == "" || password == "" {
		return TokenPair{}, ErrAuthFailed
	}
	if s.lockout.Locked(providerUID) {
		s.metrics.LoginFailures.WithLabelValues("locked").Inc()
		return TokenPair{}, ErrAuthFailed
	}

	var pair TokenPair
	err := s.store.InTx(ctx, func(tx Tx) error {
		identity, err := tx.FindIdentity(ctx, domain.ProviderAccount, providerUID)
		if errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		account, err := tx.GetAccount(ctx, identity.AccountID)
		if err != nil {
			return err
		}
		if account.Status == domain.AccountStatusSuspended {
			return ErrAccountSuspended
		}
		cred, err := tx.GetPasswordCredential(ctx, identity.AccountID)
		if errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		if !VerifyPassword(password, cred.Hash) {
			return ErrAuthFailed
		}
		pair, err = s.issueTokens(ctx, tx, identity.AccountID, "")
		return err
	})
	s.recordLoginOutcome(providerUID, err)
	return pair, err
}

// WalletChallenge issues a single-use nonce for the address and
// returns the canonical message to sign (domain + address + nonce +
// expiry; the verify step rebuilds the same text server-side).
func (s *AuthService) WalletChallenge(ctx context.Context, address, chain string) (nonce, message string, expiresAt time.Time, err error) {
	address, err = normalizeWalletAddress(chain, address)
	if err != nil {
		return "", "", time.Time{}, err
	}
	nonce, err = randomToken()
	if err != nil {
		return "", "", time.Time{}, err
	}
	now := s.now()
	expiresAt = now.Add(s.nonceTTL)
	err = s.store.InTx(ctx, func(tx Tx) error {
		return tx.InsertNonce(ctx, domain.Nonce{
			Address:   address,
			Value:     nonce,
			IssuedAt:  now,
			ExpiresAt: expiresAt,
		})
	})
	if err != nil {
		return "", "", time.Time{}, err
	}
	return nonce, buildWalletMessage(s.challengeDomain, address, nonce, expiresAt), expiresAt, nil
}

// consumeChallenge burns the nonce (ConsumeOnce; the burn commits even
// when the later signature check fails) and returns the consumed row
// so callers can rebuild the canonical message.
func (s *AuthService) consumeChallenge(ctx context.Context, address, nonce string) (domain.Nonce, error) {
	var row domain.Nonce
	err := s.store.InTx(ctx, func(tx Tx) error {
		n, err := tx.GetNonce(ctx, address, nonce)
		if errors.Is(err, ErrNotFound) {
			return ErrNonceReplay
		} else if err != nil {
			return err
		}
		if n.ConsumedAt != nil {
			return ErrNonceReplay
		}
		if !s.now().Before(n.ExpiresAt) {
			return ErrNonceExpired
		}
		row = n
		return tx.ConsumeNonce(ctx, address, nonce, s.now())
	})
	if err != nil {
		if errors.Is(err, ErrNonceReplay) {
			s.metrics.LoginFailures.WithLabelValues("nonce_replay").Inc()
		}
		return domain.Nonce{}, err
	}
	return row, nil
}

// WalletVerify burns the nonce first (ConsumeOnce, even if the signature
// later fails), then verifies the signature and logs the wallet identity
// in. Unknown identities fail closed with AuthFailed.
func (s *AuthService) WalletVerify(ctx context.Context, address, chain, nonce, signature string) (TokenPair, error) {
	address, err := normalizeWalletAddress(chain, address)
	if err != nil || nonce == "" || signature == "" {
		return TokenPair{}, ErrValidation
	}
	if s.lockout.Locked(address) {
		s.metrics.LoginFailures.WithLabelValues("locked").Inc()
		return TokenPair{}, ErrAuthFailed
	}

	n, err := s.consumeChallenge(ctx, address, nonce)
	if err != nil {
		return TokenPair{}, err
	}

	message := buildWalletMessage(s.challengeDomain, address, nonce, n.ExpiresAt)
	if err := s.verifier.Verify(chain, address, nonce, message, signature); err != nil {
		s.recordLoginOutcome(address, ErrAuthFailed)
		return TokenPair{}, ErrAuthFailed
	}

	// tx2: resolve identity and issue tokens.
	var pair TokenPair
	err = s.store.InTx(ctx, func(tx Tx) error {
		identity, err := tx.FindIdentity(ctx, domain.ProviderWallet, address)
		if errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		account, err := tx.GetAccount(ctx, identity.AccountID)
		if err != nil {
			return err
		}
		if account.Status == domain.AccountStatusSuspended {
			return ErrAccountSuspended
		}
		pair, err = s.issueTokens(ctx, tx, identity.AccountID, "")
		return err
	})
	s.recordLoginOutcome(address, err)
	return pair, err
}

// BindWalletIdentity links a verified wallet address to the logged-in
// account (api_spec §7.2 linkIdentity, downstream of POST
// /me/profile/identities). Same challenge family as wallet login:
// nonce ConsumeOnce + signature over the canonical message.
//
// Binding rules: one address belongs to at most one account
// (uq_identity_provider); one account may bind several addresses.
// Re-binding the same address to the same account is idempotent (the
// existing identity is returned, no new outbox row).
func (s *AuthService) BindWalletIdentity(ctx context.Context, accountID, address, chain, nonce, signature string) (domain.Identity, error) {
	if accountID == "" {
		return domain.Identity{}, ErrAuthFailed
	}
	address, err := normalizeWalletAddress(chain, address)
	if err != nil || nonce == "" || signature == "" {
		return domain.Identity{}, ErrValidation
	}

	n, err := s.consumeChallenge(ctx, address, nonce)
	if err != nil {
		return domain.Identity{}, err
	}

	message := buildWalletMessage(s.challengeDomain, address, nonce, n.ExpiresAt)
	if err := s.verifier.Verify(chain, address, nonce, message, signature); err != nil {
		s.metrics.LoginFailures.WithLabelValues("bad_credentials").Inc()
		return domain.Identity{}, ErrAuthFailed
	}

	var identity domain.Identity
	err = s.store.InTx(ctx, func(tx Tx) error {
		account, err := tx.GetAccount(ctx, accountID)
		if errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		if account.Status == domain.AccountStatusSuspended {
			return ErrAccountSuspended
		}
		if existing, err := tx.FindIdentity(ctx, domain.ProviderWallet, address); err == nil {
			if existing.AccountID == accountID {
				identity = existing // idempotent re-bind
				return nil
			}
			return ErrIdentityConflict
		} else if !errors.Is(err, ErrNotFound) {
			return err
		}
		now := s.now()
		identity = domain.Identity{
			ID:          s.newID(),
			AccountID:   accountID,
			Provider:    domain.ProviderWallet,
			ProviderUID: address,
			LinkedAt:    now,
		}
		if err := tx.InsertIdentity(ctx, identity); err != nil {
			return err
		}
		return tx.AppendOutbox(ctx, s.newID(), accountID, events.EventIdentityLinked, events.IdentityLinked{
			AccountID:   accountID,
			Provider:    domain.ProviderWallet,
			ProviderUID: address,
		}, now)
	})
	if err != nil {
		return domain.Identity{}, err
	}
	return identity, nil
}

// Refresh rotates the ledger-style refresh token (S2): one-shot
// rotation in the same family; a consumed/revoked token presented again
// revokes the whole family and counts refresh_reuse_total.
func (s *AuthService) Refresh(ctx context.Context, refresh string) (TokenPair, error) {
	if refresh == "" {
		return TokenPair{}, ErrAuthFailed
	}
	var (
		pair  TokenPair
		reuse bool
	)
	err := s.store.InTx(ctx, func(tx Tx) error {
		old, err := tx.FindRefreshByHash(ctx, hashToken(refresh))
		if errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		now := s.now()
		if old.RotatedTo != "" || old.RevokedAt != nil {
			// Reuse detection: revoke the family, then fail. The
			// revocation must commit, so the tx returns nil and the
			// caller maps reuse -> AuthFailed.
			reuse = true
			return tx.RevokeRefreshFamily(ctx, old.FamilyID, now)
		}
		if !now.Before(old.ExpiresAt) {
			return ErrAuthFailed
		}
		pair, err = s.issueTokens(ctx, tx, old.AccountID, old.FamilyID)
		if err != nil {
			return err
		}
		return tx.MarkRefreshRotated(ctx, old.ID, pair.refreshID)
	})
	if err != nil {
		return TokenPair{}, err
	}
	if reuse {
		s.metrics.RefreshReuse.Inc()
		s.logger.Warn("refresh reuse detected, family revoked")
		return TokenPair{}, ErrAuthFailed
	}
	return pair, nil
}

// Logout revokes the presented refresh token; idempotent 200 semantics
// (unknown/expired/repeated all succeed).
func (s *AuthService) Logout(ctx context.Context, refresh string) error {
	if refresh == "" {
		return nil
	}
	return s.store.InTx(ctx, func(tx Tx) error {
		old, err := tx.FindRefreshByHash(ctx, hashToken(refresh))
		if errors.Is(err, ErrNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		if old.RevokedAt == nil {
			return tx.RevokeRefresh(ctx, old.ID, s.now())
		}
		return nil
	})
}

// ChangePassword verifies the old password, writes the new argon2id
// hash and revokes every refresh family of the account (O10).
func (s *AuthService) ChangePassword(ctx context.Context, accountID, oldPassword, newPassword string) error {
	if accountID == "" || oldPassword == "" {
		return ErrAuthFailed
	}
	if !validNewPassword(newPassword) {
		return ErrValidation
	}
	return s.store.InTx(ctx, func(tx Tx) error {
		if _, err := tx.GetAccount(ctx, accountID); errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		cred, err := tx.GetPasswordCredential(ctx, accountID)
		if errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		if !VerifyPassword(oldPassword, cred.Hash) {
			return ErrAuthFailed
		}
		now := s.now()
		hash, err := HashPassword(newPassword, s.passwordParams)
		if err != nil {
			return err
		}
		if err := tx.UpsertPasswordCredential(ctx, domain.Credential{
			ID:        s.newID(),
			AccountID: accountID,
			Kind:      "password",
			Hash:      hash,
			CreatedAt: now,
		}); err != nil {
			return err
		}
		return tx.RevokeAccountRefresh(ctx, accountID, now)
	})
}

// ResetPassword consumes a one_time_token (single use, 30min TTL,
// operator-issued) and behaves like ChangePassword afterwards. Invalid/
// expired/used tokens are indistinguishable: AuthFailed.
func (s *AuthService) ResetPassword(ctx context.Context, oneTimeToken, newPassword string) error {
	if oneTimeToken == "" {
		return ErrAuthFailed
	}
	if !validNewPassword(newPassword) {
		return ErrValidation
	}
	return s.store.InTx(ctx, func(tx Tx) error {
		token, err := tx.FindOneTimeTokenByHash(ctx, hashToken(oneTimeToken))
		if errors.Is(err, ErrNotFound) {
			return ErrAuthFailed
		} else if err != nil {
			return err
		}
		now := s.now()
		if token.Purpose != "password_reset" || token.ConsumedAt != nil || !now.Before(token.ExpiresAt) {
			return ErrAuthFailed
		}
		if err := tx.ConsumeOneTimeToken(ctx, token.ID, now); err != nil {
			return err
		}
		hash, err := HashPassword(newPassword, s.passwordParams)
		if err != nil {
			return err
		}
		if err := tx.UpsertPasswordCredential(ctx, domain.Credential{
			ID:        s.newID(),
			AccountID: token.AccountID,
			Kind:      "password",
			Hash:      hash,
			CreatedAt: now,
		}); err != nil {
			return err
		}
		return tx.RevokeAccountRefresh(ctx, token.AccountID, now)
	})
}

// RequestPasswordReset is the S11.2 self-service email chain behind
// POST /v1/auth/password/forgot. Anti-enumeration: every outcome past
// field validation is success — unknown identities, suspended accounts
// and non-email identifiers silently no-op, and mail delivery failures
// are swallowed (ERROR log + counter only).
func (s *AuthService) RequestPasswordReset(ctx context.Context, providerUID string) error {
	providerUID = strings.TrimSpace(providerUID)
	if providerUID == "" {
		return ErrValidation
	}
	if !emailShapedUID(providerUID) {
		return nil
	}
	var accountID string
	err := s.store.InTx(ctx, func(tx Tx) error {
		identity, err := tx.FindIdentity(ctx, domain.ProviderAccount, providerUID)
		if errors.Is(err, ErrNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		account, err := tx.GetAccount(ctx, identity.AccountID)
		if err != nil {
			return err
		}
		if account.Status == domain.AccountStatusSuspended {
			return nil
		}
		accountID = identity.AccountID
		return nil
	})
	if err != nil || accountID == "" {
		return err
	}
	token, expiresAt, err := s.IssueResetToken(ctx, accountID)
	if err != nil {
		return err
	}
	if err := s.mailer.SendPasswordReset(ctx, providerUID, token, expiresAt); err != nil {
		s.metrics.ResetMailFailures.Inc()
		s.logger.Error("password-reset mail delivery failed", slog.String("error", err.Error()))
	}
	return nil
}

// IssueResetToken creates the operator reset-credential one_time_token
// (api_spec §9.2): plaintext returned once, hash stored.
func (s *AuthService) IssueResetToken(ctx context.Context, accountID string) (string, time.Time, error) {
	plain, err := randomToken()
	if err != nil {
		return "", time.Time{}, err
	}
	now := s.now()
	expiresAt := now.Add(s.resetTokenTTL)
	err = s.store.InTx(ctx, func(tx Tx) error {
		if _, err := tx.GetAccount(ctx, accountID); err != nil {
			return err
		}
		return tx.InsertOneTimeToken(ctx, domain.OneTimeToken{
			ID:        s.newID(),
			AccountID: accountID,
			TokenHash: hashToken(plain),
			Purpose:   "password_reset",
			IssuedAt:  now,
			ExpiresAt: expiresAt,
		})
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return plain, expiresAt, nil
}

// SetAccountStatus is the operator suspend/unsuspend action (idempotent).
func (s *AuthService) SetAccountStatus(ctx context.Context, accountID string, status domain.AccountStatus) (domain.Account, error) {
	var account domain.Account
	err := s.store.InTx(ctx, func(tx Tx) error {
		found, err := tx.GetAccount(ctx, accountID)
		if err != nil {
			return err
		}
		if found.Status != status {
			if err := tx.UpdateAccountStatus(ctx, accountID, status, s.now()); err != nil {
				return err
			}
			found.Status = status
		}
		account = found
		return nil
	})
	return account, err
}

// Profile backs GET /internal/profile.
func (s *AuthService) Profile(ctx context.Context, accountID string) (domain.Account, []domain.Identity, error) {
	account, err := s.store.GetAccount(ctx, accountID)
	if err != nil {
		return domain.Account{}, nil, err
	}
	identities, err := s.store.ListIdentities(ctx, accountID)
	if err != nil {
		return domain.Account{}, nil, err
	}
	return account, identities, nil
}

func (s *AuthService) issueTokens(ctx context.Context, tx Tx, accountID, familyID string) (TokenPair, error) {
	now := s.now()
	access, _, err := sharedauth.SignAccessToken(s.privateKey, s.keyID, accountID, s.accessTTL, now)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := randomToken()
	if err != nil {
		return TokenPair{}, err
	}
	if familyID == "" {
		familyID = s.newID()
	}
	token := domain.RefreshToken{
		ID:        s.newID(),
		AccountID: accountID,
		FamilyID:  familyID,
		TokenHash: hashToken(refresh),
		IssuedAt:  now,
		ExpiresAt: now.Add(s.refreshTTL),
	}
	if err := tx.InsertRefresh(ctx, token); err != nil {
		return TokenPair{}, err
	}
	return TokenPair{JWT: access, Refresh: refresh, refreshID: token.ID}, nil
}

// recordLoginOutcome maintains the lockout table and failure metrics
// after a login-family attempt.
func (s *AuthService) recordLoginOutcome(identifier string, err error) {
	switch {
	case err == nil:
		s.lockout.Reset(identifier)
	case errors.Is(err, ErrAuthFailed):
		s.metrics.LoginFailures.WithLabelValues("bad_credentials").Inc()
		if s.lockout.Fail(identifier) {
			s.metrics.Lockouts.Inc()
			s.logger.Warn("login lockout triggered")
		}
	case errors.Is(err, ErrAccountSuspended):
		s.metrics.LoginFailures.WithLabelValues("suspended").Inc()
	}
}

// S11.1 identifier shape: basic email form only (delivery is the real
// validation). Phone identifiers were dropped (owner decision
// 2026-06-13: email-only registration/login).
var emailUIDPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func emailShapedUID(uid string) bool {
	return len(uid) <= 254 && emailUIDPattern.MatchString(uid)
}

func validAccountProviderUID(uid string) bool {
	return emailShapedUID(uid)
}

func normalizeProviderUID(provider, uid string) string {
	if provider == domain.ProviderAccount {
		return normalizeEmail(uid)
	}
	return uid
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func maskEmail(email string) string {
	local, domainPart, ok := strings.Cut(email, "@")
	if !ok {
		return email
	}
	switch len(local) {
	case 0:
		return "***@" + domainPart
	case 1:
		return local + "***@" + domainPart
	case 2:
		return local[:1] + "***@" + domainPart
	default:
		return local[:1] + "***" + local[len(local)-1:] + "@" + domainPart
	}
}

func hashEmailVerificationCode(email, purpose, code string) string {
	return hashToken(normalizeEmail(email) + "\x00" + purpose + "\x00" + strings.TrimSpace(code))
}

func randomEmailVerificationCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (s *AuthService) mailerAvailable() bool {
	_, disabled := s.mailer.(disabledMailer)
	return !disabled
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
