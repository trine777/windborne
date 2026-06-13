package nailforge

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/embedclient"
	"github.com/windborne/backend/internal/shared/idem"
	"github.com/windborne/backend/internal/shared/internalclient"
	"github.com/windborne/backend/internal/shared/objectstore"
	"github.com/windborne/backend/internal/shared/service"
)

// Build wires the production nailforge-control service onto the shared
// runtime: PG repository, account wallet client, JetStream enqueuer,
// object store, watchdog + reconcile sweeper + E6 consumer.
func Build(rt *service.Runtime, mux *http.ServeMux) ([]func(context.Context), error) {
	repo := NewPGRepository(rt.Pool)
	wallet := NewHTTPWalletClient(internalclient.Client{
		BaseURL:       rt.Cfg.AccountURL,
		InternalToken: rt.Cfg.InternalToken,
	})
	queue, err := NewJetStreamEnqueuer(rt.NC)
	if err != nil {
		return nil, fmt.Errorf("jetstream enqueuer: %w", err)
	}

	var store objectstore.Store
	if rt.Cfg.MinioAccessKey == "" {
		// Dev/test bring-up without MinIO credentials.
		store = objectstore.NewMemory()
		rt.Logger.Warn("MINIO_ACCESS_KEY unset; using in-memory object store")
	} else {
		minio, err := objectstore.NewMinIO(rt.Cfg.MinioEndpoint, rt.Cfg.MinioPublicEndpoint, rt.Cfg.MinioAccessKey, rt.Cfg.MinioSecretKey, rt.Cfg.MinioBucket)
		if err != nil {
			return nil, fmt.Errorf("minio client: %w", err)
		}
		if err := minio.EnsureBucket(context.Background()); err != nil {
			rt.Logger.Warn("ensure bucket failed", slog.String("error", err.Error()))
		}
		store = minio
	}

	// Materials semantic channel (forge_order_loop_spec §9.3): enabled by
	// EMBEDDING_URL; absence means pure-FTS retrieval, runtime failures
	// degrade per search and never block forging.
	var embedder embedclient.Client
	if rt.Cfg.EmbeddingURL != "" {
		// Resilient decorator (robustness review 2026-06-12): circuit
		// breaker keeps the FTS fallback instantaneous when the service
		// is down, the query-vector LRU spares repeat embeds.
		resilient := embedclient.NewResilient(
			embedclient.NewHTTP(rt.Cfg.EmbeddingURL, rt.Cfg.EmbeddingModel, rt.Cfg.EmbeddingDim),
			embedclient.ResilientOpts{})
		rt.Metrics.MustRegister(resilient.Collectors()...)
		embedder = resilient
		rt.Logger.Info("materials semantic channel enabled",
			slog.String("embedding_url", rt.Cfg.EmbeddingURL),
			slog.String("model", rt.Cfg.EmbeddingModel),
			slog.Int("dim", rt.Cfg.EmbeddingDim))
	} else {
		rt.Logger.Info("EMBEDDING_URL unset; materials retrieval is FTS-only")
	}

	svc := NewService(ServiceDeps{
		Repo:       repo,
		Wallet:     wallet,
		Queue:      queue,
		Store:      store,
		Idem:       idem.NewStore(rt.Pool),
		Metrics:    NewMetrics(rt.Metrics),
		Logger:     rt.Logger,
		Cfg:        SettingsFromConfig(rt.Cfg),
		Embedder:   embedder,
		EmbedModel: rt.Cfg.EmbeddingModel,
	})
	svc.OutboxStats = rt.Outbox.Stats
	svc.JobRan = rt.Metrics.JobRan

	NewHandler(svc).Register(mux)

	spec, err := bus.ConsumerSpecFor("forge-credits_released")
	if err != nil {
		return nil, err
	}
	dead := bus.NewPGDeadEventStore(rt.Pool)
	background := []func(context.Context){
		svc.RunWatchdog,
		svc.RunReconcileSweeper,
		svc.RunClarifySweeper,
		func(ctx context.Context) {
			if err := bus.RunConsumer(ctx, rt.NC, spec, dead, rt.Logger, svc.HandleCreditsReleased); err != nil {
				rt.Logger.Error("credits_released consumer stopped", slog.String("error", err.Error()))
			}
		},
	}
	return background, nil
}
