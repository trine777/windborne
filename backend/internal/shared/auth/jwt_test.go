package auth

import (
	"crypto/ed25519"
	"testing"
	"time"
)

func TestSignAndVerifyAccessToken(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	kid := "kid1"
	token, signedClaims, err := SignAccessToken(privateKey, kid, "acct_1", time.Minute, now)
	if err != nil {
		t.Fatalf("SignAccessToken: %v", err)
	}

	claims, err := VerifyAccessToken(token, PublicKeySetFromPrivate(privateKey, kid), now.Add(30*time.Second))
	if err != nil {
		t.Fatalf("VerifyAccessToken: %v", err)
	}
	if claims.Subject != "acct_1" || claims.JTI != signedClaims.JTI || claims.Version != 1 {
		t.Fatalf("claims = %#v signed=%#v", claims, signedClaims)
	}
}

func TestVerifyRejectsExpiredToken(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	token, _, err := SignAccessToken(privateKey, "kid1", "acct_1", time.Minute, now)
	if err != nil {
		t.Fatalf("SignAccessToken: %v", err)
	}
	if _, err := VerifyAccessToken(token, PublicKeySetFromPrivate(privateKey, "kid1"), now.Add(time.Minute)); err != ErrExpiredToken {
		t.Fatalf("VerifyAccessToken err = %v, want ErrExpiredToken", err)
	}
}

func TestVerifyRejectsUnknownKid(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	_, otherPrivate, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey other: %v", err)
	}
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	token, _, err := SignAccessToken(privateKey, "kid1", "acct_1", time.Minute, now)
	if err != nil {
		t.Fatalf("SignAccessToken: %v", err)
	}
	if _, err := VerifyAccessToken(token, PublicKeySetFromPrivate(otherPrivate, "kid2"), now); err != ErrInvalidToken {
		t.Fatalf("VerifyAccessToken err = %v, want ErrInvalidToken", err)
	}
}
