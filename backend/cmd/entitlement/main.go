package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/windborne/backend/internal/entitlement"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/internalclient"
	"github.com/windborne/backend/internal/shared/objectstore"
	"github.com/windborne/backend/internal/shared/service"
)

func main() {
	service.Run(config.ServiceEntitlement, func(rt *service.Runtime, mux *http.ServeMux) ([]func(context.Context), error) {
		cfg := rt.Cfg

		store, err := objectstore.NewMinIO(cfg.MinioEndpoint, cfg.MinioPublicEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket)
		if err != nil {
			return nil, err
		}

		repo := entitlement.NewPGRepository(rt.Pool)
		commerceOrders := entitlement.NewCommerceOrdersClient(internalclient.Client{
			BaseURL:       cfg.CommerceURL,
			InternalToken: cfg.InternalToken,
		})
		svc := entitlement.NewService(repo, store, commerceOrders, entitlement.NewMetrics(rt.Metrics), cfg.SignedURLTTL)
		entitlement.InstallRoutes(svc, rt.Outbox, rt.Logger)(mux, cfg)

		spec, err := bus.ConsumerSpecFor(entitlement.ConsumerDurable)
		if err != nil {
			return nil, err
		}
		dead := bus.NewPGDeadEventStore(rt.Pool)
		consumer := func(ctx context.Context) {
			if err := bus.RunConsumer(ctx, rt.NC, spec, dead, rt.Logger, svc.HandleOrderFulfilled); err != nil {
				rt.Logger.Error("order_fulfilled consumer stopped", slog.String("error", err.Error()))
			}
		}
		return []func(context.Context){consumer}, nil
	})
}
