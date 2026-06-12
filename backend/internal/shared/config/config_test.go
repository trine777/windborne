package config

import (
	"testing"
	"time"
)

func TestLoadRequiresInternalToken(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "test-key")
	t.Setenv("INTERNAL_TOKEN", "")
	if _, err := Load(ServiceAccount); err == nil {
		t.Fatal("Load returned nil error without INTERNAL_TOKEN")
	}
}

func TestLoadAllowsGatewayWithoutDatabase(t *testing.T) {
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("GATEWAY_JWT_PUBLIC_KEYS", "kid:test")
	t.Setenv("DATABASE_URL", "")
	cfg, err := Load(ServiceGateway)
	if err != nil {
		t.Fatalf("Load gateway: %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("gateway addr = %q", cfg.HTTPAddr)
	}
}

func TestLoadRequiresGatewayKeys(t *testing.T) {
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("GATEWAY_JWT_PUBLIC_KEYS", "")
	if _, err := Load(ServiceGateway); err == nil {
		t.Fatal("Load returned nil error without GATEWAY_JWT_PUBLIC_KEYS")
	}
}

func TestLoadParsesTTLs(t *testing.T) {
	t.Setenv("ENV", "dev")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "test-key")
	t.Setenv("JWT_ACCESS_TTL", "60")
	t.Setenv("REFRESH_TTL", "1h")
	cfg, err := Load(ServiceAccount)
	if err != nil {
		t.Fatalf("Load account: %v", err)
	}
	if cfg.JWTAccessTTL != time.Minute {
		t.Fatalf("JWTAccessTTL = %s", cfg.JWTAccessTTL)
	}
	if cfg.RefreshTTL != time.Hour {
		t.Fatalf("RefreshTTL = %s", cfg.RefreshTTL)
	}
}

func TestLoadUsesSpecDefaults(t *testing.T) {
	t.Setenv("ENV", "dev")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "test-key")
	cfg, err := Load(ServiceAccount)
	if err != nil {
		t.Fatalf("Load account: %v", err)
	}
	if cfg.NATSURL != "nats://nats:4222" {
		t.Fatalf("NATSURL = %q", cfg.NATSURL)
	}
	if cfg.ForgeTokenBudget != 400000 {
		t.Fatalf("ForgeTokenBudget = %d", cfg.ForgeTokenBudget)
	}
	if cfg.Argon2Memory != 65536 || cfg.Argon2Time != 3 || cfg.Argon2Threads != 2 {
		t.Fatalf("argon2 params = memory:%d time:%d threads:%d", cfg.Argon2Memory, cfg.Argon2Time, cfg.Argon2Threads)
	}
}

// S11.2: the reset-mail channel is mandatory in prod, dev falls back
// to the INFO-log mailer.
func TestLoadRequiresSMTPInProdAccount(t *testing.T) {
	t.Setenv("ENV", "prod")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "test-key")
	if _, err := Load(ServiceAccount); err == nil {
		t.Fatal("Load returned nil error without SMTP keys in prod")
	}
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_USER", "mailer@example.com")
	t.Setenv("SMTP_PASS", "secret")
	cfg, err := Load(ServiceAccount)
	if err != nil {
		t.Fatalf("Load account with SMTP: %v", err)
	}
	if cfg.SMTPFrom != "mailer@example.com" {
		t.Fatalf("SMTPFrom = %q, want fallback to SMTP_USER", cfg.SMTPFrom)
	}
	if cfg.SMTPPort != 587 {
		t.Fatalf("SMTPPort = %d, want 587", cfg.SMTPPort)
	}
}

func TestLoadRequiresAccountPrivateKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "")
	if _, err := Load(ServiceAccount); err == nil {
		t.Fatal("Load returned nil error without ACCOUNT_JWT_PRIVATE_KEY")
	}
}
