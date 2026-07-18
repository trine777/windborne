package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	paymenthttp "github.com/windborne/backend/internal/payment/http"
	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/payment/repository"
	"github.com/windborne/backend/internal/payment/usecase"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/service"
)

const (
	intentSweepInterval    = 30 * time.Second
	hotWalletGaugeInterval = 60 * time.Second
)

func main() {
	service.Run(config.ServicePayment, func(rt *service.Runtime, mux *http.ServeMux) ([]func(context.Context), error) {
		repo := repository.NewPostgres(rt.Pool)
		adapter, wechatVerifier, err := chooseAdapter(rt)
		if err != nil {
			return nil, err
		}
		svc := usecase.New(repo, adapter, usecase.NewMetrics(rt.Metrics), usecase.Config{
			IntentTTLCNY:     rt.Cfg.IntentTTLCNY,
			IntentTTLUSDT:    rt.Cfg.IntentTTLUSDT,
			FXUSDTCNY:        rt.Cfg.FXUSDTCNY,
			AmountLockGrace:  rt.Cfg.AmountLockGrace,
			SpeedPolicy:      rt.Cfg.BTCPaySpeedPolicy,
			BSCAddresses:     rt.Cfg.BSCUSDTAddresses,
			BSCConfirmations: rt.Cfg.BSCConfirmations,
		})
		// BSC is dormant by operator decision. Re-enabling requires the
		// explicit flag in addition to the RPC endpoint and address pool.
		if rt.Cfg.BSCEnabled && rt.Cfg.BSCConfigured() {
			svc.WithBSC(provider.NewBSC(rt.Cfg.BSCRPCURL, rt.Cfg.BSCUSDTContract))
			rt.Logger.Info("usdt bsc rail enabled",
				slog.Int("pool_size", len(rt.Cfg.BSCUSDTAddresses)),
				slog.Int("confirmations", rt.Cfg.BSCConfirmations))
		} else {
			rt.Logger.Info("usdt bsc rail disabled")
		}

		handler := paymenthttp.New(svc, repository.NewPGIdem(rt.Pool), rt.Outbox.Stats, rt.Logger,
			rt.Cfg.VMQKey, rt.Cfg.BTCPayWebhookSecret, wechatVerifier, func(endpoint string) {
				rt.Metrics.IdempotentReplayTotal.WithLabelValues(rt.Metrics.Service, endpoint).Inc()
			})
		handler.Register(mux)

		pollInterval := rt.Cfg.ProviderPollInterval
		if pollInterval <= 0 {
			pollInterval = 30 * time.Second
		}

		background := []func(context.Context){
			loop(intentSweepInterval, func(ctx context.Context) {
				if n, err := svc.SweepIntentsOnce(ctx); err != nil {
					rt.Logger.Error("intent ttl sweep failed", slog.String("error", err.Error()))
				} else if n > 0 {
					rt.Logger.Info("intent ttl sweep", slog.Int("expired", n))
				}
				rt.Metrics.JobRan("intent_ttl_sweep")
			}),
			loop(pollInterval, func(ctx context.Context) {
				stats, err := svc.PollOnce(ctx)
				if err != nil {
					rt.Logger.Error("provider poll failed", slog.String("error", err.Error()))
				} else if stats.Scanned > 0 {
					rt.Logger.Info("provider poll round",
						slog.Int("scanned", stats.Scanned),
						slog.Int("settled", stats.Settled),
						slog.Int("quarantined", stats.Quarantined),
						slog.Int("expired", stats.Expired),
						slog.Int("errors", stats.Errors))
				}
				rt.Metrics.JobRan("provider_poll_reconciler")
			}),
			loop(hotWalletGaugeInterval, func(ctx context.Context) {
				if err := svc.RefreshHotWalletGauge(ctx); err != nil {
					rt.Logger.Error("hot wallet gauge refresh failed", slog.String("error", err.Error()))
				}
				rt.Metrics.JobRan("hot_wallet_gauge")
			}),
		}
		return background, nil
	})
}

// chooseAdapter selects the provider implementation per rail. CNY rail
// precedence: official 微信支付 APIv3 (WECHATPAY_* complete) > V免签
// (VMQ_*) > mock (outside prod). The USDT rail is dormant unless the explicit
// BTCPAY_ENABLED gate and complete credentials are present. The returned verifier is
// non-nil only on the official rail (serves POST /webhooks/wechatpay).
func chooseAdapter(rt *service.Runtime) (provider.Adapter, *provider.WechatVerifier, error) {
	cfg := rt.Cfg
	publicBase := strings.TrimRight(cfg.PublicBaseURL, "/")

	var wechat provider.Adapter
	var wechatVerifier *provider.WechatVerifier
	switch {
	case cfg.WechatPayConfigured():
		adapter, err := provider.NewWechatPay(provider.WechatPayConfig{
			BaseURL:        cfg.WechatPayBaseURL,
			MchID:          cfg.WechatPayMchID,
			AppID:          cfg.WechatPayAppID,
			MchSerialNo:    cfg.WechatPayMchSerial,
			MchPrivateKey:  cfg.WechatPayMchKey,
			APIv3Key:       cfg.WechatPayAPIv3Key,
			WxPubKey:       cfg.WechatPayWxPubKey,
			WxPubKeySerial: cfg.WechatPayWxPubKeyID,
			Description:    cfg.WechatPayDescription,
			NotifyURL:      publicBase + "/webhooks/wechatpay",
			Expiry:         cfg.IntentTTLCNY,
		})
		if err != nil {
			return nil, nil, err
		}
		rt.Logger.Info("cny rail: official wechatpay adapter", slog.String("mchid", cfg.WechatPayMchID))
		wechat = adapter
		wechatVerifier = adapter.Verifier()
	case cfg.VMQBaseURL != "" && cfg.VMQKey != "":
		rt.Logger.Info("cny rail: vmq adapter (wechatpay credentials not set)")
		wechat = provider.NewVMQ(cfg.VMQBaseURL, cfg.VMQKey, publicBase+"/webhooks/wechat")
	default:
		rt.Logger.Warn("wechatpay/vmq secrets missing, using mock provider", slog.String("env", cfg.Env))
		wechat = provider.NewMock()
	}

	var btcpay provider.Adapter
	if cfg.BTCPayEnabled && cfg.BTCPayConfigured() {
		btcpay = provider.NewBTCPay(cfg.BTCPayURL, cfg.BTCPayStoreID, cfg.BTCPayAPIKey, cfg.BTCPaySpeedPolicy)
		rt.Logger.Info("usdt btcpay rail enabled")
	} else {
		rt.Logger.Info("usdt btcpay rail disabled")
		btcpay = provider.NewUnavailable("btcpay rail disabled")
	}

	return provider.Set{VMQ: wechat, BTCPay: btcpay}, wechatVerifier, nil
}

func loop(interval time.Duration, round func(context.Context)) func(context.Context) {
	return func(ctx context.Context) {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				round(ctx)
			}
		}
	}
}
