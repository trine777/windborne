package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	commercehttp "github.com/windborne/backend/internal/commerce/http"
	"github.com/windborne/backend/internal/commerce/paymentclient"
	"github.com/windborne/backend/internal/commerce/repository"
	"github.com/windborne/backend/internal/commerce/usecase"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/service"
)

const orderExpireSweepInterval = time.Minute

func main() {
	service.Run(config.ServiceCommerce, func(rt *service.Runtime, mux *http.ServeMux) ([]func(context.Context), error) {
		repo := repository.NewPostgres(rt.Pool)
		if err := repo.SeedProducts(context.Background(), usecase.SeedCatalogue()); err != nil {
			return nil, err
		}

		// Backstop expiry threshold: the longest intent TTL plus slack.
		expireAfter := rt.Cfg.IntentTTLUSDT
		if rt.Cfg.IntentTTLCNY > expireAfter {
			expireAfter = rt.Cfg.IntentTTLCNY
		}
		expireAfter += usecase.DefaultExpireSlack

		payments := paymentclient.New(rt.Cfg.PaymentURL, rt.Cfg.InternalToken)
		svc := usecase.New(repo, payments, usecase.NewMetrics(rt.Metrics), expireAfter)

		handler := commercehttp.New(svc, repository.NewPGIdem(rt.Pool), rt.Outbox.Stats, func(endpoint string) {
			rt.Metrics.IdempotentReplayTotal.WithLabelValues(rt.Metrics.Service, endpoint).Inc()
		})
		handler.Register(mux)

		dead := bus.NewPGDeadEventStore(rt.Pool)
		settledSpec, err := bus.ConsumerSpecFor("commerce-payment_settled")
		if err != nil {
			return nil, err
		}
		expiredSpec, err := bus.ConsumerSpecFor("commerce-payment_intent_expired")
		if err != nil {
			return nil, err
		}

		background := []func(context.Context){
			func(ctx context.Context) {
				if err := bus.RunConsumer(ctx, rt.NC, settledSpec, dead, rt.Logger, usecase.PaymentSettledHandler(svc)); err != nil {
					rt.Logger.Error("payment_settled consumer stopped", slog.String("error", err.Error()))
				}
			},
			func(ctx context.Context) {
				if err := bus.RunConsumer(ctx, rt.NC, expiredSpec, dead, rt.Logger, usecase.PaymentIntentExpiredHandler(svc)); err != nil {
					rt.Logger.Error("payment_intent_expired consumer stopped", slog.String("error", err.Error()))
				}
			},
			func(ctx context.Context) {
				ticker := time.NewTicker(orderExpireSweepInterval)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						if n, err := svc.SweepExpiredOnce(ctx); err != nil {
							rt.Logger.Error("order expire sweep failed", slog.String("error", err.Error()))
						} else if n > 0 {
							rt.Logger.Info("order expire sweep", slog.Int("expired", n))
						}
						rt.Metrics.JobRan("order_expire_sweep")
					}
				}
			},
		}
		return background, nil
	})
}
