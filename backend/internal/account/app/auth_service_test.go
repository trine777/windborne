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

func TestLoginLockoutAfterFiveFailures(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()

	if _, _, err := auth.Register(ctx, domain.ProviderAccount, "dave@example.com", "dave-password"); err != nil {
		t.Fatalf("register: %v", err)
	}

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

	if _, _, err := auth.Register(ctx, domain.ProviderWallet, address, ""); err != nil {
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

	_, pair, err := auth.Register(ctx, domain.ProviderAccount, "erin@example.com", "erin-password")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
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

	account, _, err := auth.Register(ctx, domain.ProviderAccount, "fay@example.com", "fay-password-1")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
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
		if _, _, err := auth.Register(ctx, domain.ProviderAccount, uid, "valid-password-1"); !errors.Is(err, ErrValidation) {
			t.Fatalf("register(%q) = %v, want ErrValidation", uid, err)
		}
	}
	for _, uid := range []string{"alice@example.com"} {
		if _, _, err := auth.Register(ctx, domain.ProviderAccount, uid, "valid-password-1"); err != nil {
			t.Fatalf("register(%q) = %v, want nil", uid, err)
		}
	}
	// Wallet identities (addresses) stay exempt from the shape gate.
	if _, _, err := auth.Register(ctx, domain.ProviderWallet, "TWalletAddressXYZ", ""); err != nil {
		t.Fatalf("wallet register = %v, want nil", err)
	}
}

type captureMailer struct {
	sent  int
	to    string
	token string
	err   error
}

func (m *captureMailer) SendPasswordReset(_ context.Context, to, token string, _ time.Time) error {
	m.sent++
	m.to, m.token = to, token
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

	if _, _, err := auth.Register(ctx, domain.ProviderAccount, "gus@example.com", "gus-password-1"); err != nil {
		t.Fatalf("register: %v", err)
	}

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
