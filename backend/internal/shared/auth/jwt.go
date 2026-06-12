package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	Issuer   = "account"
	Audience = "windborne-gw"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("expired token")
)

type Claims struct {
	Subject   string
	IssuedAt  time.Time
	ExpiresAt time.Time
	JTI       string
	Version   int
}

type keySet struct {
	keys map[string]ed25519.PublicKey
}

func SignAccessToken(privateKey ed25519.PrivateKey, kid string, accountID string, ttl time.Duration, now time.Time) (string, Claims, error) {
	if len(privateKey) != ed25519.PrivateKeySize || kid == "" || accountID == "" || ttl <= 0 {
		return "", Claims{}, ErrInvalidToken
	}
	jti, err := randomID()
	if err != nil {
		return "", Claims{}, err
	}
	claims := Claims{
		Subject:   accountID,
		IssuedAt:  now.UTC(),
		ExpiresAt: now.UTC().Add(ttl),
		JTI:       jti,
		Version:   1,
	}
	header := map[string]any{"alg": "EdDSA", "typ": "JWT", "kid": kid}
	payload := map[string]any{
		"sub": claims.Subject,
		"iat": claims.IssuedAt.Unix(),
		"exp": claims.ExpiresAt.Unix(),
		"iss": Issuer,
		"aud": Audience,
		"jti": claims.JTI,
		"ver": claims.Version,
	}
	headerPart, err := encodeJSON(header)
	if err != nil {
		return "", Claims{}, err
	}
	payloadPart, err := encodeJSON(payload)
	if err != nil {
		return "", Claims{}, err
	}
	signingInput := headerPart + "." + payloadPart
	signature := ed25519.Sign(privateKey, []byte(signingInput))
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), claims, nil
}

func VerifyAccessToken(token string, publicKeys string, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodePart(parts[0], &header); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if header.Alg != "EdDSA" || header.Kid == "" {
		return Claims{}, ErrInvalidToken
	}
	keys, err := ParsePublicKeys(publicKeys)
	if err != nil {
		return Claims{}, err
	}
	pub, ok := keys.keys[header.Kid]
	if !ok {
		return Claims{}, ErrInvalidToken
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), signature) {
		return Claims{}, ErrInvalidToken
	}
	var payload struct {
		Subject   string `json:"sub"`
		IssuedAt  int64  `json:"iat"`
		ExpiresAt int64  `json:"exp"`
		Issuer    string `json:"iss"`
		Audience  string `json:"aud"`
		JTI       string `json:"jti"`
		Version   int    `json:"ver"`
	}
	if err := decodePart(parts[1], &payload); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if payload.Subject == "" || payload.Issuer != Issuer || payload.Audience != Audience || payload.Version != 1 {
		return Claims{}, ErrInvalidToken
	}
	expiresAt := time.Unix(payload.ExpiresAt, 0).UTC()
	if !now.UTC().Before(expiresAt) {
		return Claims{}, ErrExpiredToken
	}
	return Claims{
		Subject:   payload.Subject,
		IssuedAt:  time.Unix(payload.IssuedAt, 0).UTC(),
		ExpiresAt: expiresAt,
		JTI:       payload.JTI,
		Version:   payload.Version,
	}, nil
}

func ParsePrivateKey(raw string) (ed25519.PrivateKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("private key is required")
	}
	if block, _ := pem.Decode([]byte(raw)); block != nil {
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		key, ok := parsed.(ed25519.PrivateKey)
		if !ok {
			return nil, errors.New("private key is not ed25519")
		}
		return key, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		decoded, err = base64.RawURLEncoding.DecodeString(raw)
	}
	if err != nil {
		return nil, err
	}
	if len(decoded) == ed25519.SeedSize {
		return ed25519.NewKeyFromSeed(decoded), nil
	}
	if len(decoded) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid ed25519 private key length")
	}
	return ed25519.PrivateKey(decoded), nil
}

func PublicKeySetFromPrivate(privateKey ed25519.PrivateKey, kid string) string {
	return kid + ":" + base64.StdEncoding.EncodeToString(privateKey.Public().(ed25519.PublicKey))
}

func KeyID(publicKey ed25519.PublicKey) string {
	sum := sha256.Sum256(publicKey)
	return base64.RawURLEncoding.EncodeToString(sum[:8])
}

func ParsePublicKeys(raw string) (keySet, error) {
	keys := make(map[string]ed25519.PublicKey)
	for _, field := range strings.FieldsFunc(raw, func(r rune) bool { return r == '\n' || r == ',' || r == ';' }) {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		kid, keyRaw, ok := strings.Cut(field, ":")
		if !ok || kid == "" || keyRaw == "" {
			return keySet{}, fmt.Errorf("invalid public key entry")
		}
		key, err := parsePublicKeyValue(keyRaw)
		if err != nil {
			return keySet{}, err
		}
		keys[kid] = key
	}
	if len(keys) == 0 {
		return keySet{}, errors.New("public keys are required")
	}
	return keySet{keys: keys}, nil
}

func parsePublicKeyValue(raw string) (ed25519.PublicKey, error) {
	if block, _ := pem.Decode([]byte(raw)); block != nil {
		parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		key, ok := parsed.(ed25519.PublicKey)
		if !ok {
			return nil, errors.New("public key is not ed25519")
		}
		return key, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		decoded, err = base64.RawURLEncoding.DecodeString(raw)
	}
	if err != nil {
		return nil, err
	}
	if len(decoded) != ed25519.PublicKeySize {
		return nil, errors.New("invalid ed25519 public key length")
	}
	return ed25519.PublicKey(decoded), nil
}

func encodeJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func decodePart(part string, v any) error {
	b, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func randomID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
