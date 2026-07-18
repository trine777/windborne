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
	t.Setenv("DEEPSEEK_BASE_URL", "")
	t.Setenv("DEEPSEEK_MODEL", "")
	t.Setenv("LLM_CONTEXT_WINDOW_TOKENS", "")
	t.Setenv("LLM_CONTEXT_SAFETY_PERCENT", "")
	cfg, err := Load(ServiceAccount)
	if err != nil {
		t.Fatalf("Load account: %v", err)
	}
	if cfg.NATSURL != "nats://nats:4222" {
		t.Fatalf("NATSURL = %q", cfg.NATSURL)
	}
	if cfg.ForgeTokenBudget != 1000000 {
		t.Fatalf("ForgeTokenBudget = %d", cfg.ForgeTokenBudget)
	}
	if cfg.MaxReforge != 2 {
		t.Fatalf("MaxReforge = %d, want 2", cfg.MaxReforge)
	}
	if cfg.DeepSeekModel != "deepseek-v4-pro" || cfg.DeepSeekBaseURL != "https://api.deepseek.com" {
		t.Fatalf("DeepSeek defaults = model:%q base:%q", cfg.DeepSeekModel, cfg.DeepSeekBaseURL)
	}
	if cfg.LLMContextTokenLimit() != 750000 {
		t.Fatalf("LLMContextTokenLimit = %d, want 750000", cfg.LLMContextTokenLimit())
	}
	if cfg.Argon2Memory != 65536 || cfg.Argon2Time != 3 || cfg.Argon2Threads != 2 {
		t.Fatalf("argon2 params = memory:%d time:%d threads:%d", cfg.Argon2Memory, cfg.Argon2Time, cfg.Argon2Threads)
	}
}

func TestLoadForgeWorkerRejectsInvalidContextSafetyPercent(t *testing.T) {
	t.Setenv("ENV", "dev")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("LLM_CONTEXT_SAFETY_PERCENT", "101")
	if _, err := Load(ServiceForgeWorker); err == nil {
		t.Fatal("Load returned nil error for context safety percent above 100")
	}
}

func TestLoadRejectsUnknownEnvironment(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("DATABASE_URL", "postgres://example")
	if _, err := Load(ServiceCommerce); err == nil {
		t.Fatal("Load returned nil error for unknown ENV")
	}
}

func TestLoadProdRejectsPaymentTestPrice(t *testing.T) {
	t.Setenv("ENV", "prod")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("PAYMENT_TEST_NAILPACK_PRICE_RMB", "5.00")
	if _, err := Load(ServiceCommerce); err == nil {
		t.Fatal("Load returned nil error for production payment test price")
	}
}

func TestLoadProdEntitlementRequiresPublicObjectStore(t *testing.T) {
	t.Setenv("ENV", "prod")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("DATABASE_URL", "postgres://example")
	if _, err := Load(ServiceEntitlement); err == nil {
		t.Fatal("Load returned nil error without production object-store config")
	}
	t.Setenv("MINIO_ACCESS_KEY", "access")
	t.Setenv("MINIO_SECRET_KEY", "secret")
	t.Setenv("MINIO_PUBLIC_ENDPOINT", "http://storage.example.com")
	if _, err := Load(ServiceEntitlement); err == nil {
		t.Fatal("Load returned nil error for non-TLS public object-store endpoint")
	}
	t.Setenv("MINIO_PUBLIC_ENDPOINT", "https://storage.example.com")
	if _, err := Load(ServiceEntitlement); err != nil {
		t.Fatalf("Load with production object-store config: %v", err)
	}
}

func TestLoadDecompositionIsFailClosedInProduction(t *testing.T) {
	t.Setenv("ENV", "dev")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	cfg, err := Load(ServiceForgeWorker)
	if err != nil {
		t.Fatalf("Load dev worker defaults: %v", err)
	}
	if cfg.DecompEnabled {
		t.Fatal("DecompEnabled default = true, want false until delivery parity")
	}

	t.Setenv("ENV", "prod")
	t.Setenv("FORGE_DECOMP_ENABLED", "true")
	t.Setenv("DEEPSEEK_KEYS", "key")
	t.Setenv("MINIO_ACCESS_KEY", "access")
	t.Setenv("MINIO_SECRET_KEY", "secret")
	if _, err := Load(ServiceForgeWorker); err == nil {
		t.Fatal("Load returned nil error for production tiered decomposition")
	}
}

func TestLoadAtomicFireIsFailClosedInProduction(t *testing.T) {
	t.Setenv("ENV", "prod")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("DEEPSEEK_KEYS", "key")
	t.Setenv("MINIO_ACCESS_KEY", "access")
	t.Setenv("MINIO_SECRET_KEY", "secret")
	t.Setenv("FORGE_FIRE_ATOMIC", "true")
	if _, err := Load(ServiceForgeWorker); err == nil {
		t.Fatal("Load returned nil error for production atomic fire preview")
	}
}

// S11.2/S11.3: production account must not report healthy while the
// registration and password-recovery mail channel is unavailable.
func TestLoadRequiresSMTPInProdAccount(t *testing.T) {
	t.Setenv("ENV", "prod")
	t.Setenv("PUBLIC_BASE_URL", "https://example.com")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "test-key")
	if _, err := Load(ServiceAccount); err == nil {
		t.Fatal("Load account without SMTP returned nil error")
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

func TestLoadHonorsMigrateOnStartFalse(t *testing.T) {
	t.Setenv("ENV", "dev")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "test-key")
	t.Setenv("MIGRATE_ON_START", "false")
	cfg, err := Load(ServiceAccount)
	if err != nil {
		t.Fatalf("Load account: %v", err)
	}
	if cfg.MigrateOnStart {
		t.Fatal("MigrateOnStart = true, want false")
	}
}

// CNY rail in prod: a complete WECHATPAY_* set satisfies the rail without
// VMQ keys; a partial set fails fast listing the missing WECHATPAY_* keys;
// no WECHATPAY_* at all falls back to requiring the VMQ pair.
func TestLoadPaymentCNYRailRequirements(t *testing.T) {
	setBase := func(t *testing.T) {
		t.Setenv("ENV", "prod")
		t.Setenv("PUBLIC_BASE_URL", "https://example.com")
		t.Setenv("DATABASE_URL", "postgres://example")
		t.Setenv("INTERNAL_TOKEN", "dev-token")
	}

	t.Run("vmq fallback required without wechatpay", func(t *testing.T) {
		setBase(t)
		if _, err := Load(ServicePayment); err == nil {
			t.Fatal("Load returned nil error without any CNY rail keys")
		}
		t.Setenv("VMQ_BASE_URL", "https://vmq.example.com")
		t.Setenv("VMQ_KEY", "vmq-key")
		if _, err := Load(ServicePayment); err != nil {
			t.Fatalf("Load with VMQ pair: %v", err)
		}
	})

	t.Run("complete wechatpay set satisfies the rail", func(t *testing.T) {
		setBase(t)
		t.Setenv("WECHATPAY_MCHID", "1900000001")
		t.Setenv("WECHATPAY_APPID", "wx0123456789abcdef")
		t.Setenv("WECHATPAY_MCH_SERIAL", "SER01")
		t.Setenv("WECHATPAY_MCH_PRIVATE_KEY", "pem")
		t.Setenv("WECHATPAY_APIV3_KEY", "0123456789abcdef0123456789abcdef")
		t.Setenv("WECHATPAY_WXPUB_KEY", "pem")
		t.Setenv("WECHATPAY_WXPUB_KEY_ID", "PUB_KEY_ID_X")
		cfg, err := Load(ServicePayment)
		if err != nil {
			t.Fatalf("Load with full WECHATPAY_* set: %v", err)
		}
		if !cfg.WechatPayConfigured() {
			t.Fatal("WechatPayConfigured() = false with full set")
		}
	})

	t.Run("partial wechatpay set fails fast", func(t *testing.T) {
		setBase(t)
		t.Setenv("VMQ_BASE_URL", "https://vmq.example.com")
		t.Setenv("VMQ_KEY", "vmq-key")
		t.Setenv("WECHATPAY_MCHID", "1900000001") // rest of the set missing
		if _, err := Load(ServicePayment); err == nil {
			t.Fatal("Load returned nil error with a partial WECHATPAY_* set")
		}
	})
}

func TestLoadPaymentDormantUSDTRails(t *testing.T) {
	setCNY := func(t *testing.T) {
		t.Setenv("ENV", "prod")
		t.Setenv("PUBLIC_BASE_URL", "https://example.com")
		t.Setenv("DATABASE_URL", "postgres://example")
		t.Setenv("INTERNAL_TOKEN", "dev-token")
		t.Setenv("VMQ_BASE_URL", "https://vmq.example.com")
		t.Setenv("VMQ_KEY", "vmq-key")
	}

	t.Run("disabled by default", func(t *testing.T) {
		setCNY(t)
		cfg, err := Load(ServicePayment)
		if err != nil {
			t.Fatalf("Load with dormant USDT rails: %v", err)
		}
		if cfg.BTCPayEnabled || cfg.BSCEnabled {
			t.Fatalf("USDT flags = btcpay:%v bsc:%v, want both false", cfg.BTCPayEnabled, cfg.BSCEnabled)
		}
	})

	t.Run("btcpay enable requires complete credentials", func(t *testing.T) {
		setCNY(t)
		t.Setenv("BTCPAY_ENABLED", "true")
		if _, err := Load(ServicePayment); err == nil {
			t.Fatal("Load returned nil error with BTCPAY_ENABLED and no credentials")
		}
		t.Setenv("BTCPAY_URL", "https://btcpay.example.com")
		t.Setenv("BTCPAY_STORE_ID", "store")
		t.Setenv("BTCPAY_API_KEY", "key")
		t.Setenv("BTCPAY_WEBHOOK_SECRET", "secret")
		if _, err := Load(ServicePayment); err != nil {
			t.Fatalf("Load with enabled BTCPay: %v", err)
		}
	})

	t.Run("bsc enable requires rpc and address pool", func(t *testing.T) {
		setCNY(t)
		t.Setenv("BSC_ENABLED", "true")
		if _, err := Load(ServicePayment); err == nil {
			t.Fatal("Load returned nil error with BSC_ENABLED and no dependencies")
		}
		t.Setenv("BSC_RPC_URL", "https://bsc.example.com")
		t.Setenv("BSC_USDT_ADDRESSES", "0xabc")
		if _, err := Load(ServicePayment); err != nil {
			t.Fatalf("Load with enabled BSC: %v", err)
		}
	})
}

func TestLoadRequiresAccountPrivateKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("INTERNAL_TOKEN", "dev-token")
	t.Setenv("ACCOUNT_JWT_PRIVATE_KEY", "")
	if _, err := Load(ServiceAccount); err == nil {
		t.Fatal("Load returned nil error without ACCOUNT_JWT_PRIVATE_KEY")
	}
}
