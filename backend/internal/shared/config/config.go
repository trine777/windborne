// Package config implements the typed configuration layer of
// config_reference.md: container-internal key names, defaults, and
// per-service fail-fast validation listing every missing required key.
package config

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ServiceName string

const (
	ServiceGateway     ServiceName = "gateway"
	ServiceAccount     ServiceName = "account"
	ServiceCommerce    ServiceName = "commerce"
	ServicePayment     ServiceName = "payment"
	ServiceEntitlement ServiceName = "entitlement"
	ServiceNailforge   ServiceName = "nailforge-control"
	ServiceForgeWorker ServiceName = "forge-worker"
	ServiceAdmin       ServiceName = "admin"
)

type Config struct {
	Service  ServiceName
	Env      string // dev|prod
	LogLevel string

	HTTPAddr       string
	DatabaseURL    string
	NATSURL        string
	InternalToken  string
	PublicBaseURL  string
	MigrateOnStart bool

	// Service mesh base URLs (compose DNS).
	AccountURL     string
	CommerceURL    string
	PaymentURL     string
	EntitlementURL string
	NailforgeURL   string
	AdminURL       string

	// Auth (account + gateway).
	AccountJWTPrivateKey  string
	GatewayJWTPublicKeys  string
	JWTAccessTTL          time.Duration
	RefreshTTL            time.Duration
	Argon2Memory          uint32
	Argon2Time            uint32
	Argon2Threads         uint8
	LoginLockoutThreshold int
	LoginLockoutMinutes   int
	NonceTTL              time.Duration
	ReservationTTL        time.Duration
	ResetTokenTTL         time.Duration

	// Password-reset mail (SECURITY_DESIGN S11.2; account only).
	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	// Gateway rate limits (req/min/IP).
	RateLimitGlobal int
	RateLimitLogin  int

	// Object store. MinioPublicEndpoint is the presign-only public host
	// (OPEN_ISSUES §7.5); empty = sign against MinioEndpoint (dev/test).
	MinioEndpoint       string
	MinioPublicEndpoint string
	MinioAccessKey      string
	MinioSecretKey      string
	MinioBucket         string
	SignedURLTTL        time.Duration

	// Payment providers. The CNY rail prefers the official 微信支付 APIv3
	// adapter (WECHATPAY_* complete) and falls back to V免签 (VMQ_*).
	WechatPayBaseURL     string
	WechatPayMchID       string
	WechatPayAppID       string
	WechatPayMchSerial   string
	WechatPayMchKey      string // merchant API certificate private key (PEM or base64 DER)
	WechatPayAPIv3Key    string
	WechatPayWxPubKey    string // 微信支付公钥 (PEM or base64 DER)
	WechatPayWxPubKeyID  string // "PUB_KEY_ID_..."
	WechatPayDescription string
	VMQBaseURL           string
	VMQKey               string
	BTCPayEnabled        bool
	BTCPayURL            string
	BTCPayStoreID        string
	BTCPayAPIKey         string
	BTCPayWebhookSecret  string
	BTCPaySpeedPolicy    string
	// Self-hosted BSC rail (BEP-20 USDT; payment_integration_spec §2A).
	// Kept dormant unless the explicit feature flag and both dependencies
	// are configured.
	BSCEnabled           bool
	BSCRPCURL            string
	BSCUSDTContract      string
	BSCUSDTAddresses     []string
	BSCConfirmations     int
	FXUSDTCNY            int
	IntentTTLCNY         time.Duration
	IntentTTLUSDT        time.Duration
	ProviderPollInterval time.Duration
	AmountLockGrace      time.Duration

	// Materials embedding channel (forge_order_loop_spec §9.3; consumed by
	// nailforge-control). Empty EmbeddingURL = semantic channel disabled
	// (pure-FTS retrieval); unavailability at runtime degrades, never blocks.
	EmbeddingURL   string
	EmbeddingModel string
	EmbeddingDim   int

	// Nailforge control plane.
	ForgeTokenBudget       int
	FreeForgeTokenBudget   int
	AtomMaxTokens          int
	TokenGateBaseTokens    int
	TokenGateInputFactor   int
	IntentMaxChars         int
	MaxReforge             int
	MaterialLimit          int
	AutoAdjustMax          int
	GranularityLintEnabled bool
	FireAtomicEnabled      bool // 火升级:多步原子 fire(不一次喷)
	FirePlanRetry          int  // fire 原子计划自重规划上限
	DagLintEnabled         bool // 火升级第3层:dag.yaml 可执行 composition 确定性 lint
	// Decomposition tier billing + selection gate (forge_order_loop_spec
	// §13.4). DecompEnabled gates the whole feature (false = legacy single
	// 500 forge, no gate). DecompPackagesPerUnit packages map to one 500
	// reservation unit; DecompMaxUnits caps the tier (3 = 1500 ceiling).
	DecompEnabled               bool
	DecompPackagesPerUnit       int
	DecompMaxUnits              int
	EngraveGrace                time.Duration
	AcceptDeadline              time.Duration
	QueueDeadline               time.Duration
	MaxActiveSessionsPerAccount int

	// Forge intake (forge-0008): attachment upload limits + intent
	// clarification (clarify) knobs.
	AttachmentMaxBytes int64
	AttachmentMaxCount int
	ClarifyEnabled     bool
	ClarifyMaxRounds   int
	ClarifyDeadline    time.Duration

	// Forge worker.
	DeepSeekBaseURL        string
	DeepSeekKeys           []string
	DeepSeekModel          string
	RelayMaxInflightPerKey int
	LLMTimeout             time.Duration
	LLMContextWindowTokens int // provider-advertised total context window
	LLMContextSafetyPct    int // usable percentage; input + max output must fit
	WorkerSlotsPerProc     int
	TheorySOPMaxChars      int    // Tier0 resident full-text cap (chars)
	TheoryDir              string // optional Tier0 hot-override dir (empty = embedded)

	// Admin console (admin_console_spec §7).
	AdminToken    string
	PrometheusURL string

	// Feedback -> Discord relay (admin). Dormant credential channel: an
	// empty URL disables the push entirely (feedback still persists);
	// deliberately distinct from the alertmanager DISCORD_WEBHOOK_URL so
	// user feedback never shares the system-alert channel.
	DiscordFeedbackWebhookURL string

	// Observability.
	TraceSampleRate float64
	LogHashSalt     string
}

// Load reads the container-internal environment for one service and
// fail-fasts listing every missing required key (config_reference §0-4).
func Load(service ServiceName) (Config, error) {
	cfg := Config{
		Service:        service,
		Env:            env("ENV", "prod"),
		LogLevel:       env("LOG_LEVEL", "INFO"),
		HTTPAddr:       env("HTTP_ADDR", DefaultAddr(service)),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		NATSURL:        env("NATS_URL", "nats://nats:4222"),
		InternalToken:  os.Getenv("INTERNAL_TOKEN"),
		PublicBaseURL:  env("PUBLIC_BASE_URL", "http://localhost:8080"),
		MigrateOnStart: boolEnv("MIGRATE_ON_START", true),

		AccountURL:     env("ACCOUNT_URL", "http://account:8081"),
		CommerceURL:    env("COMMERCE_URL", "http://commerce:8082"),
		PaymentURL:     env("PAYMENT_URL", "http://payment:8083"),
		EntitlementURL: env("ENTITLEMENT_URL", "http://entitlement:8084"),
		NailforgeURL:   env("NAILFORGE_URL", "http://nailforge-control:8085"),
		AdminURL:       env("ADMIN_URL", "http://admin:8087"),

		AccountJWTPrivateKey:  os.Getenv("ACCOUNT_JWT_PRIVATE_KEY"),
		GatewayJWTPublicKeys:  os.Getenv("GATEWAY_JWT_PUBLIC_KEYS"),
		JWTAccessTTL:          secondsEnv("JWT_ACCESS_TTL", 900),
		RefreshTTL:            durationEnv("REFRESH_TTL", 720*time.Hour),
		Argon2Memory:          uint32(intEnv("ARGON2_MEMORY", 65536)),
		Argon2Time:            uint32(intEnv("ARGON2_TIME", 3)),
		Argon2Threads:         uint8(intEnv("ARGON2_THREADS", 2)),
		LoginLockoutThreshold: intEnv("LOGIN_LOCKOUT_THRESHOLD", 5),
		LoginLockoutMinutes:   intEnv("LOGIN_LOCKOUT_MINUTES", 15),
		NonceTTL:              durationEnv("NONCE_TTL", 5*time.Minute),
		ReservationTTL:        durationEnv("RESERVATION_TTL", 40*time.Minute),
		ResetTokenTTL:         durationEnv("RESET_TOKEN_TTL", 30*time.Minute),

		SMTPHost: os.Getenv("SMTP_HOST"),
		SMTPPort: intEnv("SMTP_PORT", 587),
		SMTPUser: os.Getenv("SMTP_USER"),
		SMTPPass: os.Getenv("SMTP_PASS"),
		SMTPFrom: os.Getenv("SMTP_FROM"),

		RateLimitGlobal: intEnv("RATE_LIMIT_GLOBAL", 100),
		RateLimitLogin:  intEnv("RATE_LIMIT_LOGIN", 5),

		MinioEndpoint:       env("MINIO_ENDPOINT", "http://minio:9000"),
		MinioPublicEndpoint: os.Getenv("MINIO_PUBLIC_ENDPOINT"),
		MinioAccessKey:      os.Getenv("MINIO_ACCESS_KEY"),
		MinioSecretKey:      os.Getenv("MINIO_SECRET_KEY"),
		MinioBucket:         env("MINIO_BUCKET", "windborne-artifacts"),
		SignedURLTTL:        durationEnv("SIGNED_URL_TTL", 10*time.Minute),

		WechatPayBaseURL:     env("WECHATPAY_BASE_URL", "https://api.mch.weixin.qq.com"),
		WechatPayMchID:       os.Getenv("WECHATPAY_MCHID"),
		WechatPayAppID:       os.Getenv("WECHATPAY_APPID"),
		WechatPayMchSerial:   os.Getenv("WECHATPAY_MCH_SERIAL"),
		WechatPayMchKey:      os.Getenv("WECHATPAY_MCH_PRIVATE_KEY"),
		WechatPayAPIv3Key:    os.Getenv("WECHATPAY_APIV3_KEY"),
		WechatPayWxPubKey:    os.Getenv("WECHATPAY_WXPUB_KEY"),
		WechatPayWxPubKeyID:  os.Getenv("WECHATPAY_WXPUB_KEY_ID"),
		WechatPayDescription: env("WECHATPAY_DESCRIPTION", "windborne 数字商品"),
		VMQBaseURL:           os.Getenv("VMQ_BASE_URL"),
		VMQKey:               os.Getenv("VMQ_KEY"),
		BTCPayEnabled:        boolEnv("BTCPAY_ENABLED", false),
		BTCPayURL:            os.Getenv("BTCPAY_URL"),
		BTCPayStoreID:        os.Getenv("BTCPAY_STORE_ID"),
		BTCPayAPIKey:         os.Getenv("BTCPAY_API_KEY"),
		BTCPayWebhookSecret:  os.Getenv("BTCPAY_WEBHOOK_SECRET"),
		BTCPaySpeedPolicy:    env("BTCPAY_SPEED_POLICY", "LowMediumSpeed"),
		BSCEnabled:           boolEnv("BSC_ENABLED", false),
		BSCRPCURL:            os.Getenv("BSC_RPC_URL"),
		BSCUSDTContract:      env("BSC_USDT_CONTRACT", "0x55d398326f99059fF775485246999027B3197955"),
		BSCUSDTAddresses:     listEnv("BSC_USDT_ADDRESSES"),
		BSCConfirmations:     intEnv("BSC_CONFIRMATIONS", 15),
		FXUSDTCNY:            intEnv("FX_USDT_CNY", 6),
		IntentTTLCNY:         durationEnv("INTENT_TTL_CNY", 5*time.Minute),
		IntentTTLUSDT:        durationEnv("INTENT_TTL_USDT", 30*time.Minute),
		ProviderPollInterval: durationEnv("PROVIDER_POLL_INTERVAL", 30*time.Second),
		AmountLockGrace:      durationEnv("AMOUNT_LOCK_GRACE", 24*time.Hour),

		EmbeddingURL:   os.Getenv("EMBEDDING_URL"),
		EmbeddingModel: env("EMBEDDING_MODEL", "BAAI/bge-m3"),
		EmbeddingDim:   intEnv("EMBEDDING_DIM", 1024),

		ForgeTokenBudget:       intEnv("FORGE_TOKEN_BUDGET", 1000000),
		FreeForgeTokenBudget:   intEnv("FREE_FORGE_TOKEN_BUDGET", 1000000),
		AtomMaxTokens:          intEnv("ATOM_MAX_TOKENS", 32000),
		TokenGateBaseTokens:    intEnv("TOKEN_GATE_BASE_TOKENS", 150000),
		TokenGateInputFactor:   intEnv("TOKEN_GATE_INPUT_FACTOR", 50),
		IntentMaxChars:         intEnv("INTENT_MAX_CHARS", 4000),
		MaxReforge:             intEnv("MAX_REFORGE", 2),
		MaterialLimit:          intEnv("FORGE_MATERIAL_LIMIT", 20),
		AutoAdjustMax:          intEnv("AUTO_ADJUST_MAX", 2),
		GranularityLintEnabled: boolEnv("FORGE_GRANULARITY_LINT", true),
		FireAtomicEnabled:      boolEnv("FORGE_FIRE_ATOMIC", false),
		FirePlanRetry:          intEnv("FIRE_PLAN_RETRY", 2),
		DagLintEnabled:         boolEnv("FORGE_DAG_LINT", false),
		// Tiered decomposition is fail-closed until one billed package maps to
		// one independently downloadable artifact. Dev can opt in for contract
		// tests; production rejects the preview feature below.
		DecompEnabled:               boolEnv("FORGE_DECOMP_ENABLED", false),
		DecompPackagesPerUnit:       intEnv("FORGE_DECOMP_PACKAGES_PER_UNIT", 5),
		DecompMaxUnits:              intEnv("FORGE_DECOMP_MAX_UNITS", 3),
		EngraveGrace:                durationEnv("ENGRAVE_GRACE", time.Minute),
		AcceptDeadline:              durationEnv("ACCEPT_DEADLINE", 5*time.Minute),
		QueueDeadline:               durationEnv("QUEUE_DEADLINE", 15*time.Minute),
		AttachmentMaxBytes:          int64(intEnv("FORGE_ATTACHMENT_MAX_BYTES", 5<<20)),
		AttachmentMaxCount:          intEnv("FORGE_ATTACHMENT_MAX_COUNT", 5),
		ClarifyEnabled:              boolEnv("CLARIFY_ENABLED", true),
		ClarifyMaxRounds:            intEnv("CLARIFY_MAX_ROUNDS", 1),
		ClarifyDeadline:             durationEnv("CLARIFY_DEADLINE", 24*time.Hour),
		MaxActiveSessionsPerAccount: intEnv("MAX_ACTIVE_SESSIONS_PER_ACCOUNT", 3),

		DeepSeekBaseURL:        env("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekKeys:           listEnv("DEEPSEEK_KEYS"),
		DeepSeekModel:          env("DEEPSEEK_MODEL", "deepseek-v4-pro"),
		RelayMaxInflightPerKey: intEnv("RELAY_MAX_INFLIGHT_PER_KEY", 4),
		LLMTimeout:             secondsEnv("LLM_TIMEOUT_S", 900),
		LLMContextWindowTokens: intEnv("LLM_CONTEXT_WINDOW_TOKENS", 1000000),
		LLMContextSafetyPct:    intEnv("LLM_CONTEXT_SAFETY_PERCENT", 75),
		WorkerSlotsPerProc:     intEnv("WORKER_SLOTS_PER_PROC", 8),
		TheorySOPMaxChars:      intEnv("THEORY_SOP_MAX_CHARS", 600000),
		TheoryDir:              os.Getenv("THEORY_DIR"),

		AdminToken:                os.Getenv("ADMIN_TOKEN"),
		PrometheusURL:             env("PROMETHEUS_URL", "http://prometheus:9090"),
		DiscordFeedbackWebhookURL: os.Getenv("DISCORD_FEEDBACK_WEBHOOK_URL"),

		TraceSampleRate: floatEnv("TRACE_SAMPLE_RATE", 0.1),
		LogHashSalt:     env("OBS_HASH_SALT", "windborne-obs"),
	}

	if cfg.SMTPFrom == "" {
		cfg.SMTPFrom = cfg.SMTPUser
	}
	cfg.Env = strings.ToLower(strings.TrimSpace(cfg.Env))
	if cfg.Env != "dev" && cfg.Env != "prod" {
		return Config{}, fmt.Errorf("ENV must be exactly dev or prod, got %q", cfg.Env)
	}
	if cfg.Env == "prod" {
		if strings.TrimSpace(os.Getenv("PAYMENT_TEST_NAILPACK_PRICE_RMB")) != "" {
			return Config{}, errors.New("PAYMENT_TEST_NAILPACK_PRICE_RMB is forbidden when ENV=prod")
		}
		if cfg.DecompEnabled && (service == ServiceNailforge || service == ServiceForgeWorker) {
			return Config{}, errors.New("FORGE_DECOMP_ENABLED is not production-safe until billed packages are delivered independently")
		}
		if cfg.FireAtomicEnabled && service == ServiceForgeWorker {
			return Config{}, errors.New("FORGE_FIRE_ATOMIC is not production-safe until canonical step rendering passes deterministic lint")
		}
	}

	if missing := missingRequired(cfg); len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required config for %s: %s", service, strings.Join(missing, ", "))
	}
	if cfg.Env == "prod" && (service == ServiceEntitlement || service == ServiceNailforge) &&
		!strings.HasPrefix(strings.ToLower(cfg.MinioPublicEndpoint), "https://") {
		return Config{}, errors.New("MINIO_PUBLIC_ENDPOINT must use https in production")
	}
	if cfg.Env == "prod" && (service == ServiceAccount || service == ServicePayment) &&
		!strings.HasPrefix(strings.ToLower(cfg.PublicBaseURL), "https://") {
		return Config{}, errors.New("PUBLIC_BASE_URL must use https in production")
	}
	if service == ServiceForgeWorker {
		if cfg.LLMContextWindowTokens <= 0 {
			return Config{}, errors.New("LLM_CONTEXT_WINDOW_TOKENS must be positive")
		}
		if cfg.LLMContextSafetyPct <= 0 || cfg.LLMContextSafetyPct > 100 {
			return Config{}, errors.New("LLM_CONTEXT_SAFETY_PERCENT must be in 1..100")
		}
	}
	return cfg, nil
}

// LLMContextTokenLimit returns the operator-approved share of the provider's
// total context window. The limit covers estimated input plus requested output.
func (c Config) LLMContextTokenLimit() int {
	return c.LLMContextWindowTokens * c.LLMContextSafetyPct / 100
}

// WechatPayConfigured reports whether the full official 微信支付 APIv3
// credential set is present (payment chooseAdapter precedence).
func (c Config) WechatPayConfigured() bool {
	return c.WechatPayMchID != "" && c.WechatPayAppID != "" && c.WechatPayMchSerial != "" &&
		c.WechatPayMchKey != "" && c.WechatPayAPIv3Key != "" &&
		c.WechatPayWxPubKey != "" && c.WechatPayWxPubKeyID != ""
}

// WechatPayPartiallyConfigured reports whether at least one WECHATPAY_*
// credential is set (used to fail fast on incomplete prod sets).
func (c Config) WechatPayPartiallyConfigured() bool {
	return c.WechatPayMchID != "" || c.WechatPayAppID != "" || c.WechatPayMchSerial != "" ||
		c.WechatPayMchKey != "" || c.WechatPayAPIv3Key != "" ||
		c.WechatPayWxPubKey != "" || c.WechatPayWxPubKeyID != ""
}

// BTCPayConfigured reports whether the dormant BTCPay rail has all of its
// credentials. BTCPayEnabled remains the independent operator-controlled gate.
func (c Config) BTCPayConfigured() bool {
	return c.BTCPayURL != "" && c.BTCPayStoreID != "" && c.BTCPayAPIKey != "" && c.BTCPayWebhookSecret != ""
}

// BSCConfigured reports whether the dormant BSC rail has both runtime
// dependencies. BSCEnabled remains the independent operator-controlled gate.
func (c Config) BSCConfigured() bool {
	return c.BSCRPCURL != "" && len(c.BSCUSDTAddresses) > 0
}

// missingRequired enforces the per-service required ("✓") column of
// config_reference.md, listing every missing key at once.
func missingRequired(cfg Config) []string {
	missing := map[string]bool{}
	need := func(key, value string) {
		if value == "" {
			missing[key] = true
		}
	}

	need("INTERNAL_TOKEN", cfg.InternalToken)
	switch cfg.Service {
	case ServiceGateway:
		need("GATEWAY_JWT_PUBLIC_KEYS", cfg.GatewayJWTPublicKeys)
	case ServiceAccount:
		need("DATABASE_URL", cfg.DatabaseURL)
		need("ACCOUNT_JWT_PRIVATE_KEY", cfg.AccountJWTPrivateKey)
		if cfg.Env == "prod" {
			need("SMTP_HOST", cfg.SMTPHost)
			need("SMTP_USER", cfg.SMTPUser)
			need("SMTP_PASS", cfg.SMTPPass)
			need("SMTP_FROM", cfg.SMTPFrom)
		}
	case ServiceCommerce:
		need("DATABASE_URL", cfg.DatabaseURL)
	case ServiceEntitlement, ServiceNailforge:
		need("DATABASE_URL", cfg.DatabaseURL)
		if cfg.Env == "prod" {
			need("MINIO_ACCESS_KEY", cfg.MinioAccessKey)
			need("MINIO_SECRET_KEY", cfg.MinioSecretKey)
			need("MINIO_PUBLIC_ENDPOINT", cfg.MinioPublicEndpoint)
		}
	case ServicePayment:
		need("DATABASE_URL", cfg.DatabaseURL)
		// Provider secrets are required in prod; dev/test may run with
		// mock providers (config_reference §8 + ops mock contract).
		// CNY rail: official 微信支付 (WECHATPAY_*) is preferred; when any
		// WECHATPAY_* key is set the whole set must be complete, otherwise
		// the V免签 pair is required as the fallback rail.
		if cfg.Env == "prod" {
			if cfg.WechatPayPartiallyConfigured() {
				need("WECHATPAY_MCHID", cfg.WechatPayMchID)
				need("WECHATPAY_APPID", cfg.WechatPayAppID)
				need("WECHATPAY_MCH_SERIAL", cfg.WechatPayMchSerial)
				need("WECHATPAY_MCH_PRIVATE_KEY", cfg.WechatPayMchKey)
				need("WECHATPAY_APIV3_KEY", cfg.WechatPayAPIv3Key)
				need("WECHATPAY_WXPUB_KEY", cfg.WechatPayWxPubKey)
				need("WECHATPAY_WXPUB_KEY_ID", cfg.WechatPayWxPubKeyID)
			} else {
				need("VMQ_BASE_URL (or the WECHATPAY_* set)", cfg.VMQBaseURL)
				need("VMQ_KEY (or the WECHATPAY_* set)", cfg.VMQKey)
			}
		}
		if cfg.BTCPayEnabled {
			need("BTCPAY_URL", cfg.BTCPayURL)
			need("BTCPAY_STORE_ID", cfg.BTCPayStoreID)
			need("BTCPAY_API_KEY", cfg.BTCPayAPIKey)
			need("BTCPAY_WEBHOOK_SECRET", cfg.BTCPayWebhookSecret)
		}
		if cfg.BSCEnabled {
			need("BSC_RPC_URL", cfg.BSCRPCURL)
			if len(cfg.BSCUSDTAddresses) == 0 {
				missing["BSC_USDT_ADDRESSES"] = true
			}
		}
	case ServiceForgeWorker:
		if cfg.Env == "prod" && len(cfg.DeepSeekKeys) == 0 {
			missing["DEEPSEEK_KEYS"] = true
		}
		if cfg.Env == "prod" {
			need("MINIO_ACCESS_KEY", cfg.MinioAccessKey)
			need("MINIO_SECRET_KEY", cfg.MinioSecretKey)
		}
	case ServiceAdmin:
		need("DATABASE_URL", cfg.DatabaseURL)
		need("ADMIN_TOKEN", cfg.AdminToken)
	}

	out := make([]string, 0, len(missing))
	for key := range missing {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func intEnv(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

func boolEnv(key string, fallback bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return v
}

func floatEnv(key string, fallback float64) float64 {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return v
}

func listEnv(key string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func secondsEnv(key string, fallback int) time.Duration {
	return time.Duration(intEnv(key, fallback)) * time.Second
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return v
}

func DefaultAddr(service ServiceName) string {
	switch service {
	case ServiceGateway:
		return ":8080"
	case ServiceAccount:
		return ":8081"
	case ServiceCommerce:
		return ":8082"
	case ServicePayment:
		return ":8083"
	case ServiceEntitlement:
		return ":8084"
	case ServiceNailforge:
		return ":8085"
	case ServiceForgeWorker:
		return ":8090"
	case ServiceAdmin:
		return ":8087"
	default:
		return ":8080"
	}
}
