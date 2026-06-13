package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	secp256k1 "github.com/decred/dcrd/dcrec/secp256k1/v4"
	secpecdsa "github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
	"github.com/windborne/backend/internal/account/domain"
)

// evmTestKey is a deterministic-enough secp256k1 keypair helper:
// returns the private key and the derived lowercase 0x address.
func evmTestKey(t *testing.T) (*secp256k1.PrivateKey, string) {
	t.Helper()
	priv, err := secp256k1.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey: %v", err)
	}
	return priv, evmAddress(priv.PubKey().SerializeUncompressed())
}

// evmSign produces an eth-style personal_sign signature (r||s||v hex,
// v in 27/28) over the message, mirroring what MetaMask returns.
func evmSign(t *testing.T, priv *secp256k1.PrivateKey, message string) string {
	t.Helper()
	compact := secpecdsa.SignCompact(priv, personalSignHash(message), false)
	// decred compact = v||r||s -> eth = r||s||v
	sig := make([]byte, 65)
	copy(sig, compact[1:])
	sig[64] = compact[0]
	return "0x" + hex.EncodeToString(sig)
}

func TestEVMVerifierRoundTrip(t *testing.T) {
	priv, address := evmTestKey(t)
	message := buildWalletMessage("windborneos.com", address, "nonce-1", time.Unix(1800000000, 0))
	signature := evmSign(t, priv, message)

	if err := (EVMVerifier{}).Verify(ChainEVM, address, "nonce-1", message, signature); err != nil {
		t.Fatalf("verify = %v, want nil", err)
	}
	// Mixed-case (checksummed) address is accepted: comparison is
	// case-insensitive.
	if err := (EVMVerifier{}).Verify(ChainEVM, strings.ToUpper(address[2:4])+address[4:], "nonce-1", message, signature); err == nil {
		t.Fatal("malformed address (missing 0x) should fail")
	}
	checksummed := "0x" + strings.ToUpper(address[2:6]) + address[6:]
	if err := (EVMVerifier{}).Verify(ChainEVM, checksummed, "nonce-1", message, signature); err != nil {
		t.Fatalf("checksummed address = %v, want nil", err)
	}
}

func TestEVMVerifierRejects(t *testing.T) {
	priv, address := evmTestKey(t)
	otherPriv, _ := evmTestKey(t)
	message := buildWalletMessage("windborneos.com", address, "nonce-1", time.Unix(1800000000, 0))

	cases := map[string]struct {
		address   string
		message   string
		signature string
	}{
		"wrong signer":      {address, message, evmSign(t, otherPriv, message)},
		"tampered message":  {address, message + "x", evmSign(t, priv, message)},
		"not hex":           {address, message, "0xZZ"},
		"too short":         {address, message, "0x1234"},
		"bad recovery byte": {address, message, func() string { s := evmSign(t, priv, message); return s[:len(s)-2] + "63" }()}, // v=0x63
		"empty":             {address, message, ""},
	}
	for name, tc := range cases {
		if err := (EVMVerifier{}).Verify(ChainEVM, tc.address, "nonce-1", tc.message, tc.signature); !errors.Is(err, ErrBadSignature) {
			t.Fatalf("%s: err = %v, want ErrBadSignature", name, err)
		}
	}
}

func TestNormalizeWalletAddress(t *testing.T) {
	got, err := normalizeWalletAddress(ChainEVM, "  0xAbCdEF0123456789abcdef0123456789ABCDEF01 ")
	if err != nil || got != "0xabcdef0123456789abcdef0123456789abcdef01" {
		t.Fatalf("normalize = %q, %v", got, err)
	}
	for _, bad := range []string{"", "0x123", "abcdef0123456789abcdef0123456789abcdef01", "0xZZcdef0123456789abcdef0123456789abcdef01"} {
		if _, err := normalizeWalletAddress(ChainEVM, bad); !errors.Is(err, ErrValidation) {
			t.Fatalf("normalize(%q) err = %v, want ErrValidation", bad, err)
		}
	}
	// Non-EVM chains keep the address as-is (ed25519/TRON adapters own
	// their formats).
	got, err = normalizeWalletAddress("tron", "TBase58Address")
	if err != nil || got != "TBase58Address" {
		t.Fatalf("tron normalize = %q, %v", got, err)
	}
}

func TestWalletLoginEVMEndToEnd(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()
	priv, address := evmTestKey(t)

	// Bind path first: the address belongs to no account yet -> login
	// fails closed.
	nonce, message, _, err := auth.WalletChallenge(ctx, address, ChainEVM)
	if err != nil {
		t.Fatalf("challenge: %v", err)
	}
	if !strings.Contains(message, nonce) || !strings.Contains(message, address) {
		t.Fatalf("message must embed nonce and address: %q", message)
	}
	if _, err := auth.WalletVerify(ctx, address, ChainEVM, nonce, evmSign(t, priv, message)); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("login with unbound address = %v, want ErrAuthFailed", err)
	}

	// Register a wallet identity then log in with a fresh challenge.
	if _, _, err := auth.Register(ctx, domain.ProviderWallet, address, ""); err != nil {
		t.Fatalf("register: %v", err)
	}
	nonce, message, _, err = auth.WalletChallenge(ctx, address, ChainEVM)
	if err != nil {
		t.Fatalf("challenge: %v", err)
	}
	signature := evmSign(t, priv, message)
	pair, err := auth.WalletVerify(ctx, address, ChainEVM, nonce, signature)
	if err != nil || pair.JWT == "" || pair.Refresh == "" {
		t.Fatalf("verify = %v pair = %#v", err, pair)
	}
	// Replay protection: the consumed nonce cannot be reused.
	if _, err := auth.WalletVerify(ctx, address, ChainEVM, nonce, signature); !errors.Is(err, ErrNonceReplay) {
		t.Fatalf("replay = %v, want ErrNonceReplay", err)
	}
}

func TestBindWalletIdentity(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()
	priv, address := evmTestKey(t)

	account, _, err := auth.Register(ctx, domain.ProviderAccount, "bind@example.com", "bind-password")
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	challenge := func() (string, string) {
		nonce, message, _, err := auth.WalletChallenge(ctx, address, ChainEVM)
		if err != nil {
			t.Fatalf("challenge: %v", err)
		}
		return nonce, message
	}

	// Bad signature: nonce is burned, no identity is written.
	nonce, message := challenge()
	_ = message
	if _, err := auth.BindWalletIdentity(ctx, account.ID, address, ChainEVM, nonce, "0x"+strings.Repeat("11", 65)); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("bad signature bind = %v, want ErrAuthFailed", err)
	}
	if _, err := auth.BindWalletIdentity(ctx, account.ID, address, ChainEVM, nonce, "0x"+strings.Repeat("11", 65)); !errors.Is(err, ErrNonceReplay) {
		t.Fatalf("burned nonce bind = %v, want ErrNonceReplay", err)
	}

	// Happy path. Mixed-case input address normalizes to lowercase.
	nonce, message = challenge()
	mixed := "0x" + strings.ToUpper(address[2:6]) + address[6:]
	identity, err := auth.BindWalletIdentity(ctx, account.ID, mixed, ChainEVM, nonce, evmSign(t, priv, message))
	if err != nil || identity.ProviderUID != address || identity.Provider != domain.ProviderWallet {
		t.Fatalf("bind = %v identity = %#v", err, identity)
	}

	// Idempotent re-bind to the same account returns the same identity.
	nonce, message = challenge()
	again, err := auth.BindWalletIdentity(ctx, account.ID, address, ChainEVM, nonce, evmSign(t, priv, message))
	if err != nil || again.ID != identity.ID {
		t.Fatalf("re-bind = %v identity = %#v, want id %s", err, again, identity.ID)
	}

	// One address, one account: a second account hits IdentityConflict.
	other, _, err := auth.Register(ctx, domain.ProviderAccount, "other@example.com", "other-password")
	if err != nil {
		t.Fatalf("register other: %v", err)
	}
	nonce, message = challenge()
	if _, err := auth.BindWalletIdentity(ctx, other.ID, address, ChainEVM, nonce, evmSign(t, priv, message)); !errors.Is(err, ErrIdentityConflict) {
		t.Fatalf("conflict bind = %v, want ErrIdentityConflict", err)
	}

	// The bound identity logs in via wallet verify.
	nonce, message = challenge()
	if _, err := auth.WalletVerify(ctx, address, ChainEVM, nonce, evmSign(t, priv, message)); err != nil {
		t.Fatalf("wallet login after bind = %v", err)
	}
}

func TestBindWalletIdentitySuspendedAccount(t *testing.T) {
	store := NewMemStore()
	auth := newTestAuth(t, store)
	ctx := context.Background()
	priv, address := evmTestKey(t)

	account, _, err := auth.Register(ctx, domain.ProviderAccount, "susp@example.com", "susp-password")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := auth.SetAccountStatus(ctx, account.ID, domain.AccountStatusSuspended); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	nonce, message, _, err := auth.WalletChallenge(ctx, address, ChainEVM)
	if err != nil {
		t.Fatalf("challenge: %v", err)
	}
	if _, err := auth.BindWalletIdentity(ctx, account.ID, address, ChainEVM, nonce, evmSign(t, priv, message)); !errors.Is(err, ErrAccountSuspended) {
		t.Fatalf("suspended bind = %v, want ErrAccountSuspended", err)
	}
}

// HTTP wiring: challenge -> sign -> POST /v1/profile/identities with
// the gateway-injected X-Account-Id binds the address; a second
// account answers 409 IdentityConflict; provider != wallet -> 422.
func TestBindIdentityHTTP(t *testing.T) {
	mux, _ := newTestServer(t)
	ctx := context.Background()
	_ = ctx
	priv, address := evmTestKey(t)

	var reg map[string]any
	postJSONDecode(t, mux, "/v1/auth/register",
		`{"provider":"account","provider_uid":"http-bind@example.com","credential":{"password":"http-bind-password"}}`,
		201, &reg)
	accountID := reg["account_id"].(string)

	var ch map[string]any
	postJSONDecode(t, mux, "/v1/auth/login/wallet/challenge",
		`{"address":"`+address+`","chain":"evm"}`, 200, &ch)
	nonce := ch["nonce"].(string)
	message := ch["message"].(string)

	body := `{"provider":"wallet","address":"` + address + `","chain":"evm","nonce":"` + nonce + `","signature":"` + evmSign(t, priv, message) + `"}`
	postJSONWithAccount(t, mux, "/v1/profile/identities", body, accountID, 200)

	// provider closed set
	postJSONWithAccount(t, mux, "/v1/profile/identities",
		`{"provider":"wechat","address":"`+address+`","chain":"evm","nonce":"x","signature":"y"}`,
		accountID, 400)

	// conflict from another account
	var reg2 map[string]any
	postJSONDecode(t, mux, "/v1/auth/register",
		`{"provider":"account","provider_uid":"http-bind2@example.com","credential":{"password":"http-bind-password"}}`,
		201, &reg2)
	var ch2 map[string]any
	postJSONDecode(t, mux, "/v1/auth/login/wallet/challenge",
		`{"address":"`+address+`","chain":"evm"}`, 200, &ch2)
	body2 := `{"provider":"wallet","address":"` + address + `","chain":"evm","nonce":"` + ch2["nonce"].(string) + `","signature":"` + evmSign(t, priv, ch2["message"].(string)) + `"}`
	postJSONWithAccount(t, mux, "/v1/profile/identities", body2, reg2["account_id"].(string), 409)
}

// Guard: the ed25519 fallback path (chain != evm) is untouched by the
// chain dispatch.
func TestChainVerifierFallback(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	address := base64.RawURLEncoding.EncodeToString(pub)
	sig := base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, []byte("nonce-x")))
	v := NewChainVerifier()
	if err := v.Verify("tron", address, "nonce-x", "ignored-message", sig); err != nil {
		t.Fatalf("fallback verify = %v, want nil", err)
	}
	if err := v.Verify(ChainEVM, address, "nonce-x", "ignored-message", sig); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("evm with ed25519 material = %v, want ErrBadSignature", err)
	}
}
