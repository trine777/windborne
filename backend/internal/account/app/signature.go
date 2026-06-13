package app

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

// SignatureVerifier checks that the wallet login/bind signature was
// produced by the holder of the given address.
//
// nonce is the raw single-use challenge value; message is the canonical
// human-readable challenge text (domain + address + nonce + expiry,
// built by buildWalletMessage). Which of the two is the signed payload
// is an adapter decision: the EVM adapter signs message (EIP-191
// personal_sign), the v0.2 ed25519 default signs the nonce bytes.
type SignatureVerifier interface {
	Verify(chain, address, nonce, message, signature string) error
}

var ErrBadSignature = errors.New("signature verification failed")

// ChainVerifier dispatches on the request chain: "evm" (MetaMask /
// Binance Web3 Wallet, EIP-1193 injected) goes to EVMVerifier
// (secp256k1 ecrecover); everything else falls back to the v0.2
// ed25519 default. TRON (TronLink signMessageV2) stays a P1 adapter.
type ChainVerifier struct {
	EVM      SignatureVerifier
	Fallback SignatureVerifier
}

func NewChainVerifier() ChainVerifier {
	return ChainVerifier{EVM: EVMVerifier{}, Fallback: Ed25519Verifier{}}
}

func (v ChainVerifier) Verify(chain, address, nonce, message, signature string) error {
	if chain == ChainEVM {
		return v.EVM.Verify(chain, address, nonce, message, signature)
	}
	return v.Fallback.Verify(chain, address, nonce, message, signature)
}

// Ed25519Verifier is the v0.2 default implementation: address =
// base64url/std/hex-encoded raw ed25519 public key, signature =
// base64url/std/hex signature over the nonce bytes.
type Ed25519Verifier struct{}

func (Ed25519Verifier) Verify(_, address, nonce, _, signature string) error {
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
