package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/windborne/backend/internal/account/domain"
)

func newTestAuth(t *testing.T, store Store) *AuthService {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	return NewAuthService(store, NewTestMetrics(), nil, AuthConfig{
		PrivateKey:       privateKey,
		KeyID:            "kid-test",
		AccessTTL:        time.Minute,
		RefreshTTL:       time.Hour,
		NonceTTL:         5 * time.Minute,
		ResetTokenTTL:    30 * time.Minute,
		PasswordParams:   testPasswordParams,
		LockoutThreshold: 5,
		LockoutDuration:  15 * time.Minute,
	})
}

const testEmailVerificationCode = "123456"

func seedEmailVerification(t *testing.T, store Store, email, code string, now time.Time) {
	t.Helper()
	email = normalizeEmail(email)
	if err := store.InTx(context.Background(), func(tx Tx) error {
		return tx.InsertEmailVerificationChallenge(context.Background(), domain.EmailVerificationChallenge{
			ID:        newUUID(),
			Email:     email,
			CodeHash:  hashEmailVerificationCode(email, emailVerificationPurpose, code),
			Purpose:   emailVerificationPurpose,
			IssuedAt:  now,
			ExpiresAt: now.Add(10 * time.Minute),
			RequestIP: "test",
		})
	}); err != nil {
		t.Fatalf("seed email verification: %v", err)
	}
}

func registerAccountForTest(t *testing.T, auth *AuthService, email, password string) (domain.Account, TokenPair) {
	t.Helper()
	seedEmailVerification(t, auth.store, email, testEmailVerificationCode, auth.now())
	account, pair, err := auth.Register(context.Background(), domain.ProviderAccount, email, password, testEmailVerificationCode)
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return account, pair
}

func TestLoginLockoutAfterFiveFailures(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	registerAccountForTest(t, auth, "dave@example.com", "dave-password")

	for i := 0; i < 5; i++ {
		if _, err := auth.LoginPassword(ctx, "dave@example.com", "wrong-password"); !errors.Is(err, ErrAuthFailed) {
			t.Fatalf("attempt %d = %v, want ErrAuthFailed", i, err)
		}
	}
	// Locked: even the correct password fails with plain AuthFailed.
	if _, err := auth.LoginPassword(ctx, "dave@example.com", "dave-password"); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("login while locked = %v, want ErrAuthFailed", err)
	}
}

func TestLockoutExpiresAndResetsOnSuccess(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	clock := func() time.Time { return now }
	l := NewLockout(3, 10*time.Minute, clock)

	l.Fail("x")
	l.Fail("x")
	if locked := l.Fail("x"); !locked {
		t.Fatal("third failure should lock")
	}
	if !l.Locked("x") {
		t.Fatal("should be locked")
	}
	now = now.Add(11 * time.Minute)
	if l.Locked("x") {
		t.Fatal("lock should expire after TTL")
	}
	l.Fail("x")
	l.Reset("x")
	if l.Fail("x"); l.Locked("x") {
		t.Fatal("reset should clear the streak")
	}
}

func TestWalletChallengeVerifyConsumesNonceOnce(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	address := base64.RawURLEncoding.EncodeToString(pub)

	if _, _, err := auth.Register(ctx, domain.ProviderWallet, address, "", ""); err != nil {
		t.Fatalf("register wallet identity: %v", err)
	}

	nonce, _, _, err := auth.WalletChallenge(ctx, address, "tron")
	if err != nil {
		t.Fatalf("challenge: %v", err)
	}
	signature := base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, []byte(nonce)))

	pair, err := auth.WalletVerify(ctx, address, "tron", nonce, signature)
	if err != nil || pair.JWT == "" || pair.Refresh == "" {
		t.Fatalf("verify = %v pair = %#v", err, pair)
	}

	// Nonce is single-use: replay -> NonceReplay.
	if _, err := auth.WalletVerify(ctx, address, "tron", nonce, signature); !errors.Is(err, ErrNonceReplay) {
		t.Fatalf("nonce replay = %v, want ErrNonceReplay", err)
	}
}

func TestWalletVerifyBurnsNonceEvenOnBadSignature(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	pub, _, _ := ed25519.GenerateKey(nil)
	address := base64.RawURLEncoding.EncodeToString(pub)
	nonce, _, _, err := auth.WalletChallenge(ctx, address, "tron")
	if err != nil {
		t.Fatalf("challenge: %v", err)
	}

	badSig := base64.RawURLEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	if _, err := auth.WalletVerify(ctx, address, "tron", nonce, badSig); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("bad signature = %v, want ErrAuthFailed", err)
	}
	// The nonce was burned regardless of signature validity.
	if _, err := auth.WalletVerify(ctx, address, "tron", nonce, badSig); !errors.Is(err, ErrNonceReplay) {
		t.Fatalf("burned nonce = %v, want ErrNonceReplay", err)
	}
}

func TestExpiredNonceRejected(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	pub, priv, _ := ed25519.GenerateKey(nil)
	address := base64.RawURLEncoding.EncodeToString(pub)
	nonce, _, _, err := auth.WalletChallenge(ctx, address, "tron")
	if err != nil {
		t.Fatalf("challenge: %v", err)
	}

	auth.now = func() time.Time { return time.Now().UTC().Add(6 * time.Minute) }
	signature := base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, []byte(nonce)))
	if _, err := auth.WalletVerify(ctx, address, "tron", nonce, signature); !errors.Is(err, ErrNonceExpired) {
		t.Fatalf("expired nonce = %v, want ErrNonceExpired", err)
	}
}

func TestRefreshReuseRevokesWholeFamily(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	_, pair := registerAccountForTest(t, auth, "erin@example.com", "erin-password")
	pair2, err := auth.Refresh(ctx, pair.Refresh)
	if err != nil {
		t.Fatalf("first rotation: %v", err)
	}
	pair3, err := auth.Refresh(ctx, pair2.Refresh)
	if err != nil {
		t.Fatalf("second rotation: %v", err)
	}
	// Reusing the consumed pair2 token revokes everything in the family,
	// including the still-fresh pair3 token.
	if _, err := auth.Refresh(ctx, pair2.Refresh); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("reuse = %v, want ErrAuthFailed", err)
	}
	if _, err := auth.Refresh(ctx, pair3.Refresh); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("post-reuse fresh token = %v, want ErrAuthFailed", err)
	}
}

func TestResetTokenFlow(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	account, _ := registerAccountForTest(t, auth, "fay@example.com", "fay-password-1")
	token, expiresAt, err := auth.IssueResetToken(ctx, account.ID)
	if err != nil || token == "" || expiresAt.IsZero() {
		t.Fatalf("issue reset token: %v", err)
	}
	if err := auth.ResetPassword(ctx, token, "fay-password-2"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if err := auth.ResetPassword(ctx, token, "fay-password-3"); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("reused one_time_token = %v, want ErrAuthFailed", err)
	}
	if _, err := auth.LoginPassword(ctx, "fay@example.com", "fay-password-2"); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
}

// S11.1 (R3): account identifiers must be email-shaped; phone numbers
// are rejected (owner decision 2026-06-13: email-only).
func TestRegisterRejectsNonEmailUID(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	for _, uid := range []string{"alice", "alice@", "@example.com", "a b@example.com", "12800138000", "1380013800", "13800138000", "17665043359"} {
		if _, _, err := auth.Register(ctx, domain.ProviderAccount, uid, "valid-password-1", testEmailVerificationCode); !errors.Is(err, ErrValidation) {
			t.Fatalf("register(%q) = %v, want ErrValidation", uid, err)
		}
	}
	if _, _, err := auth.Register(ctx, domain.ProviderAccount, "alice@example.com", "valid-password-1", ""); !errors.Is(err, ErrEmailVerificationRequired) {
		t.Fatalf("register without verification = %v, want ErrEmailVerificationRequired", err)
	}
	for _, uid := range []string{"alice@example.com"} {
		seedEmailVerification(t, store, uid, testEmailVerificationCode, auth.now())
		if _, _, err := auth.Register(ctx, domain.ProviderAccount, uid, "valid-password-1", testEmailVerificationCode); err != nil {
			t.Fatalf("register(%q) = %v, want nil", uid, err)
		}
	}
	// Wallet identities (addresses) stay exempt from the shape gate.
	if _, _, err := auth.Register(ctx, domain.ProviderWallet, "TWalletAddressXYZ", "", ""); err != nil {
		t.Fatalf("wallet register = %v, want nil", err)
	}
}

func TestEmailVerificationRegisterFlow(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	mailer := &captureMailer{}
	auth.mailer = mailer
	ctx := context.Background()
	now := time.Unix(1800000000, 0).UTC()
	auth.now = func() time.Time { return now }

	start, err := auth.RequestEmailVerification(ctx, "  NewUser@Example.COM ", "1.2.3.4")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if start.MaskedEmail != "n***r@example.com" || start.ExpiresIn != 600 || start.ResendAfter != 60 {
		t.Fatalf("start response = %+v", start)
	}
	if mailer.sent != 1 || mailer.to != "newuser@example.com" || mailer.code == "" {
		t.Fatalf("mail = %+v, want one verification delivery", mailer)
	}
	if _, _, err := auth.Register(ctx, domain.ProviderAccount, "newuser@example.com", "newuser-password", "000000"); !errors.Is(err, ErrEmailVerificationInvalid) {
		t.Fatalf("wrong code = %v, want ErrEmailVerificationInvalid", err)
	}
	account, pair, err := auth.Register(ctx, domain.ProviderAccount, "newuser@example.com", "newuser-password", mailer.code)
	if err != nil || account.ID == "" || pair.JWT == "" {
		t.Fatalf("register with code = account:%+v pair:%+v err:%v", account, pair, err)
	}
	if _, _, err := auth.Register(ctx, domain.ProviderAccount, "reuse@example.com", "reuse-password", mailer.code); !errors.Is(err, ErrEmailVerificationInvalid) {
		t.Fatalf("reuse consumed code against another email = %v, want ErrEmailVerificationInvalid", err)
	}
}

func TestEmailVerificationExpiryAttemptsRateLimitAndExistingShape(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	mailer := &captureMailer{}
	auth.mailer = mailer
	ctx := context.Background()
	now := time.Unix(1800000000, 0).UTC()
	auth.now = func() time.Time { return now }

	seedEmailVerification(t, store, "expired@example.com", testEmailVerificationCode, now.Add(-11*time.Minute))
	if _, _, err := auth.Register(ctx, domain.ProviderAccount, "expired@example.com", "expired-password", testEmailVerificationCode); !errors.Is(err, ErrEmailVerificationExpired) {
		t.Fatalf("expired code = %v, want ErrEmailVerificationExpired", err)
	}

	seedEmailVerification(t, store, "attempts@example.com", testEmailVerificationCode, now)
	for i := 0; i < emailVerificationCodeAttempts; i++ {
		if _, _, err := auth.Register(ctx, domain.ProviderAccount, "attempts@example.com", "attempts-password", "000000"); !errors.Is(err, ErrEmailVerificationInvalid) {
			t.Fatalf("wrong attempt %d = %v, want ErrEmailVerificationInvalid", i+1, err)
		}
	}
	if _, _, err := auth.Register(ctx, domain.ProviderAccount, "attempts@example.com", "attempts-password", testEmailVerificationCode); !errors.Is(err, ErrEmailVerificationInvalid) {
		t.Fatalf("after max attempts = %v, want ErrEmailVerificationInvalid", err)
	}

	if _, err := auth.RequestEmailVerification(ctx, "fresh@example.com", "5.6.7.8"); err != nil {
		t.Fatalf("first start: %v", err)
	}
	if _, err := auth.RequestEmailVerification(ctx, "fresh@example.com", "5.6.7.8"); !errors.Is(err, ErrEmailVerificationRateLimited) {
		t.Fatalf("immediate resend = %v, want ErrEmailVerificationRateLimited", err)
	}

	registerAccountForTest(t, auth, "known@example.com", "known-password")
	mailer.sent = 0
	now = now.Add(2 * time.Minute)
	if _, err := auth.RequestEmailVerification(ctx, "known@example.com", "5.6.7.8"); err != nil {
		t.Fatalf("existing start shape: %v", err)
	}
	if mailer.sent != 0 {
		t.Fatalf("existing account sent mail = %d, want 0", mailer.sent)
	}
}

func TestEmailVerificationUnavailableAndIPLimit(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()
	if _, err := auth.RequestEmailVerification(ctx, "no-mailer@example.com", "1.1.1.1"); !errors.Is(err, ErrEmailUnavailable) {
		t.Fatalf("disabled mailer = %v, want ErrEmailUnavailable", err)
	}
	mailer := &captureMailer{}
	auth.mailer = mailer
	now := time.Unix(1800000000, 0).UTC()
	auth.now = func() time.Time { return now }
	for i := 0; i < emailVerificationIPMax; i++ {
		email := "ip" + string(rune('a'+i)) + "@example.com"
		if _, err := auth.RequestEmailVerification(ctx, email, "9.9.9.9"); err != nil {
			t.Fatalf("ip start %d: %v", i+1, err)
		}
	}
	if _, err := auth.RequestEmailVerification(ctx, "overflow@example.com", "9.9.9.9"); !errors.Is(err, ErrEmailVerificationRateLimited) {
		t.Fatalf("ip limited start = %v, want ErrEmailVerificationRateLimited", err)
	}
}

type captureMailer struct {
	sent  int
	to    string
	token string
	code  string
	err   error
}

func (m *captureMailer) SendPasswordReset(_ context.Context, to, token string, _ time.Time) error {
	m.sent++
	m.to, m.token = to, token
	return m.err
}

func (m *captureMailer) SendEmailVerification(_ context.Context, to, code string, _ time.Time) error {
	m.sent++
	m.to, m.code = to, code
	return m.err
}

// S11.2 (R2-3): forgot issues a redeemable token + mail for email
// identities and silently no-ops everything else (anti-enumeration).
func TestRequestPasswordResetFlow(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	mailer := &captureMailer{}
	auth.mailer = mailer
	ctx := context.Background()

	registerAccountForTest(t, auth, "gus@example.com", "gus-password-1")

	if err := auth.RequestPasswordReset(ctx, ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("empty uid = %v, want ErrValidation", err)
	}
	// Unknown email and non-email identifiers: success, no mail.
	if err := auth.RequestPasswordReset(ctx, "nobody@example.com"); err != nil || mailer.sent != 0 {
		t.Fatalf("unknown email = (%v, sent=%d), want (nil, 0)", err, mailer.sent)
	}
	if err := auth.RequestPasswordReset(ctx, "13800138000"); err != nil || mailer.sent != 0 {
		t.Fatalf("non-email uid = (%v, sent=%d), want (nil, 0)", err, mailer.sent)
	}

	if err := auth.RequestPasswordReset(ctx, "gus@example.com"); err != nil {
		t.Fatalf("forgot: %v", err)
	}
	if mailer.sent != 1 || mailer.to != "gus@example.com" || mailer.token == "" {
		t.Fatalf("mail = %+v, want one delivery with token", mailer)
	}
	if err := auth.ResetPassword(ctx, mailer.token, "gus-password-2"); err != nil {
		t.Fatalf("redeem mailed token: %v", err)
	}
	if _, err := auth.LoginPassword(ctx, "gus@example.com", "gus-password-2"); err != nil {
		t.Fatalf("login with new password: %v", err)
	}

	// Delivery failure stays a 200-shaped success (logged + counted).
	mailer.err = errors.New("smtp down")
	if err := auth.RequestPasswordReset(ctx, "gus@example.com"); err != nil {
		t.Fatalf("forgot with failing mailer = %v, want nil", err)
	}
}
