package app

import (
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"

	secpecdsa "github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
	"golang.org/x/crypto/sha3"
)

// ChainEVM is the chain tag for EIP-1193 injected wallets (MetaMask,
// Binance Web3 Wallet, ...): secp256k1 keys, 0x hex addresses,
// personal_sign (EIP-191) signatures.
const ChainEVM = "evm"

var evmAddressPattern = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// EVMVerifier recovers the secp256k1 public key from an EIP-191
// personal_sign signature over the canonical challenge message and
// compares the derived address (keccak256(pubkey)[12:]) with the
// claimed one. No external chain access is needed.
type EVMVerifier struct{}

func (EVMVerifier) Verify(_, address, _, message, signature string) error {
	if !evmAddressPattern.MatchString(address) {
		return ErrBadSignature
	}
	sig, err := hex.DecodeString(strings.TrimPrefix(signature, "0x"))
	if err != nil || len(sig) != 65 {
		return ErrBadSignature
	}
	// eth signature layout is r||s||v; decred RecoverCompact wants
	// v||r||s with v in 27/28 (uncompressed-key recovery codes).
	v := sig[64]
	if v < 27 {
		v += 27
	}
	if v != 27 && v != 28 {
		return ErrBadSignature
	}
	compact := make([]byte, 65)
	compact[0] = v
	copy(compact[1:], sig[:64])

	pub, _, err := secpecdsa.RecoverCompact(compact, personalSignHash(message))
	if err != nil {
		return ErrBadSignature
	}
	if !strings.EqualFold(evmAddress(pub.SerializeUncompressed()), address) {
		return ErrBadSignature
	}
	return nil
}

// personalSignHash is the EIP-191 v0x45 envelope:
// keccak256("\x19Ethereum Signed Message:\n" + len(message) + message).
func personalSignHash(message string) []byte {
	h := sha3.NewLegacyKeccak256()
	fmt.Fprintf(h, "\x19Ethereum Signed Message:\n%d%s", len(message), message)
	return h.Sum(nil)
}

// evmAddress derives the 0x address from a 65-byte uncompressed
// secp256k1 public key: keccak256(pubkey[1:])[12:].
func evmAddress(uncompressed []byte) string {
	h := sha3.NewLegacyKeccak256()
	h.Write(uncompressed[1:])
	return "0x" + hex.EncodeToString(h.Sum(nil)[12:])
}

// normalizeWalletAddress validates and canonicalizes the address for
// the chain: EVM addresses must be 0x + 40 hex and are stored
// lowercase (identities.provider_uid is the uniqueness key, INV: one
// address belongs to at most one account).
func normalizeWalletAddress(chain, address string) (string, error) {
	address = strings.TrimSpace(address)
	if chain == ChainEVM {
		if !evmAddressPattern.MatchString(address) {
			return "", ErrValidation
		}
		return strings.ToLower(address), nil
	}
	if address == "" {
		return "", ErrValidation
	}
	return address, nil
}

// buildWalletMessage is the canonical challenge text both sides sign /
// verify: domain + address + nonce + expiry (S-wallet: anti-phishing
// domain binding, replay scoping via the single-use nonce, explicit
// validity window).
func buildWalletMessage(domain, address, nonce string, expiresAt time.Time) string {
	return fmt.Sprintf(
		"%s 想要验证你的钱包地址所有权。\n\n地址: %s\nNonce: %s\n过期时间: %s\n\n本次签名仅用于身份验证，不会发起链上交易，也不产生任何费用。",
		domain, address, nonce, expiresAt.UTC().Format(time.RFC3339))
}
