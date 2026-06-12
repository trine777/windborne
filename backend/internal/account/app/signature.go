package app

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

// SignatureVerifier checks that the wallet login signature over the
// issued nonce was produced by the holder of the given address.
//
// The L3 tech_design pins the recover-and-compare flow but leaves the
// chain/curve set to the adapter (secp256k1 ecrecover for EVM/TRON is a
// P1 adapter; no secp256k1 dependency ships in v0.2). The v0.2 default
// below treats the address as an encoded ed25519 public key.
type SignatureVerifier interface {
	Verify(chain, address, nonce, signature string) error
}

var ErrBadSignature = errors.New("signature verification failed")

// Ed25519Verifier is the v0.2 implementation: address = base64url/std/
// hex-encoded raw ed25519 public key, signature = base64url/std/hex
// signature over the nonce bytes.
type Ed25519Verifier struct{}

func (Ed25519Verifier) Verify(_, address, nonce, signature string) error {
	pub, err := decodeFlexible(address)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return ErrBadSignature
	}
	sig, err := decodeFlexible(signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return ErrBadSignature
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), []byte(nonce), sig) {
		return ErrBadSignature
	}
	return nil
}

func decodeFlexible(raw string) ([]byte, error) {
	if b, err := base64.RawURLEncoding.DecodeString(raw); err == nil {
		return b, nil
	}
	if b, err := base64.StdEncoding.DecodeString(raw); err == nil {
		return b, nil
	}
	return hex.DecodeString(raw)
}
