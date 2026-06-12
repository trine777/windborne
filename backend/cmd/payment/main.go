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
		adapter := chooseAdapter(rt)
		svc := usecase.New(repo, adapter, usecase.NewMetrics(rt.Metrics), usecase.Config{
			IntentTTLCNY:    rt.Cfg.IntentTTLCNY,
			IntentTTLUSDT:   rt.Cfg.IntentTTLUSDT,
			FXUSDTCNY:       rt.Cfg.FXUSDTCNY,
			AmountLockGrace: rt.Cfg.AmountLockGrace,
			SpeedPolicy:     rt.Cfg.BTCPaySpeedPolicy,
		})

		handler := paymenthttp.New(svc, repository.NewPGIdem(rt.Pool), rt.Outbox.Stats, rt.Logger,
			rt.Cfg.VMQKey, rt.Cfg.BTCPayWebhookSecret, func(endpoint string) {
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

// chooseAdapter selects the provider implementation per rail: a real
// HTTP adapter when its secrets are configured, otherwise (outside prod)
// the in-memory mock. In prod missing secrets already fail config.Load.
func chooseAdapter(rt *service.Runtime) provider.Adapter {
	cfg := rt.Cfg
	notifyURL := strings.TrimRight(cfg.PublicBaseURL, "/") + "/webhooks/wechat"

	var vmq provider.Adapter
	if cfg.VMQBaseURL != "" && cfg.VMQKey != "" {
		vmq = provider.NewVMQ(cfg.VMQBaseURL, cfg.VMQKey, notifyURL)
	} else {
		rt.Logger.Warn("vmq secrets missing, using mock provider", slog.String("env", cfg.Env))
		vmq = provider.NewMock()
	}

	var btcpay provider.Adapter
	if cfg.BTCPayURL != "" && cfg.BTCPayStoreID != "" && cfg.BTCPayAPIKey != "" {
		btcpay = provider.NewBTCPay(cfg.BTCPayURL, cfg.BTCPayStoreID, cfg.BTCPayAPIKey, cfg.BTCPaySpeedPolicy)
	} else {
		rt.Logger.Warn("btcpay secrets missing, using mock provider", slog.String("env", cfg.Env))
		btcpay = provider.NewMock()
	}

	return provider.Set{VMQ: vmq, BTCPay: btcpay}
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
