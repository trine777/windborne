package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/windborne/backend/internal/gateway"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/objectstore"
	"github.com/windborne/backend/internal/shared/service"
)

func main() {
	service.Run(config.ServiceGateway, func(rt *service.Runtime, mux *http.ServeMux) ([]func(context.Context), error) {
		handler := gateway.New(rt.Cfg)
		handler.SetMetrics(gateway.NewMetrics(rt.Metrics))

		// Public MCP-binary distribution reads from the shared artifact
		// bucket (mcp_access_spec §9). Read-only here, so no EnsureBucket:
		// the release pipeline creates the objects. Missing creds (dev) =>
		// in-memory store and the route 404s until a release is uploaded.
		cfg := rt.Cfg
		if cfg.MinioAccessKey == "" {
			handler.SetReleaseStore(objectstore.NewMemory())
			rt.Logger.Warn("MINIO_ACCESS_KEY unset; mcp release downloads will 404 until configured")
		} else if store, err := objectstore.NewMinIO(cfg.MinioEndpoint, cfg.MinioPublicEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket); err != nil {
			rt.Logger.Warn("mcp release store unavailable", slog.String("error", err.Error()))
		} else {
			handler.SetReleaseStore(store)
		}

		handler.Register(mux)
		return nil, nil
	})
}
