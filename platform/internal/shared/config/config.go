// Package config 集中读取环境变量，所有服务共用。
package config

import (
	"os"
)

type Config struct {
	Service     string // 当前服务名（account/commerce/...）
	HTTPAddr    string // 监听地址，如 :8081
	DatabaseURL string // 本服务独立的 Postgres DSN
	NatsURL     string // NATS 事件总线地址
	PublicBase  string // 对外可达基址（拼支付回调/跳转）

	// 内部服务地址（gateway 与服务间 REST 调用用）
	AccountURL     string
	CommerceURL    string
	PaymentURL     string
	EntitlementURL string

	// 微信 · V免签
	VmqBaseURL string
	VmqKey     string

	// USDT · BTCPay
	BTCPayURL           string
	BTCPayStoreID       string
	BTCPayAPIKey        string
	BTCPayWebhookSecret string
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// Load 读取配置；service 为服务名，用于默认端口与库名。
func Load(service string) Config {
	return Config{
		Service:     service,
		HTTPAddr:    env("HTTP_ADDR", ":8080"),
		DatabaseURL: env("DATABASE_URL", ""),
		NatsURL:     env("NATS_URL", "nats://127.0.0.1:4222"),
		PublicBase:  env("PUBLIC_BASE_URL", "http://localhost:8080"),

		AccountURL:     env("ACCOUNT_URL", "http://localhost:8081"),
		CommerceURL:    env("COMMERCE_URL", "http://localhost:8082"),
		PaymentURL:     env("PAYMENT_URL", "http://localhost:8083"),
		EntitlementURL: env("ENTITLEMENT_URL", "http://localhost:8084"),

		VmqBaseURL: env("VMQ_BASE_URL", ""),
		VmqKey:     env("VMQ_KEY", ""),

		BTCPayURL:           env("BTCPAY_URL", ""),
		BTCPayStoreID:       env("BTCPAY_STORE_ID", ""),
		BTCPayAPIKey:        env("BTCPAY_API_KEY", ""),
		BTCPayWebhookSecret: env("BTCPAY_WEBHOOK_SECRET", ""),
	}
}
