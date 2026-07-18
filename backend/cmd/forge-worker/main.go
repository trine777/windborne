// forge-worker is not a standard stateful service (no DATABASE_URL): it
// pulls forge.jobs, runs the five-domain pipeline against DeepSeek and
// reports every state change to nailforge-control. Checkpointing rides on
// JetStream redelivery + idempotent control-plane callbacks (SCOPE §3.7).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/windborne/backend/internal/forgeworker"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/internalclient"
	"github.com/windborne/backend/internal/shared/metrics"
	"github.com/windborne/backend/internal/shared/objectstore"
	"github.com/windborne/backend/internal/shared/obs"
	"github.com/windborne/backend/internal/shared/service"
)

func main() {
	// distroless image healthcheck subcommand (ops_and_deploy §1.3).
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := service.Healthcheck(config.ServiceForgeWorker); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "forge-worker:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(config.ServiceForgeWorker)
	if err != nil {
		return err
	}
	requireReal, err := realLLMRequired()
	if err != nil {
		return err
	}
	if requireReal && len(cfg.DeepSeekKeys) == 0 {
		return errors.New("FORGE_REQUIRE_REAL_LLM=true requires DEEPSEEK_KEYS; mock adapter is forbidden")
	}
	logger := obs.NewLogger(string(config.ServiceForgeWorker))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	nc, err := bus.Connect(ctx, cfg.NATSURL)
	if err != nil {
		return fmt.Errorf("nats connect: %w", err)
	}
	defer nc.Drain() //nolint:errcheck

	var store objectstore.Store
	if cfg.MinioAccessKey == "" {
		store = objectstore.NewMemory()
		logger.Warn("MINIO_ACCESS_KEY unset; using in-memory object store")
	} else {
		// Worker only puts/heads blobs; pass the public endpoint anyway so
		// every NewMinIO call site shares one signature.
		minio, err := objectstore.NewMinIO(cfg.MinioEndpoint, cfg.MinioPublicEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket)
		if err != nil {
			return fmt.Errorf("minio client: %w", err)
		}
		if err := minio.EnsureBucket(ctx); err != nil {
			logger.Warn("ensure bucket failed", slog.String("error", err.Error()))
		}
		store = minio
	}

	reg := metrics.NewRegistry(string(config.ServiceForgeWorker))
	wm := forgeworker.NewMetrics(reg)

	var llm forgeworker.DeepSeekClient
	if len(cfg.DeepSeekKeys) == 0 {
		logger.Warn("DEEPSEEK_KEYS unset; using mock DeepSeek adapter")
		llm = &forgeworker.MockDeepSeek{Model: cfg.DeepSeekModel}
	} else {
		llm = &forgeworker.HTTPDeepSeek{
			BaseURL:           cfg.DeepSeekBaseURL,
			Keys:              cfg.DeepSeekKeys,
			Model:             cfg.DeepSeekModel,
			ContextTokenLimit: cfg.LLMContextTokenLimit(),
			HTTPClient:        &http.Client{Timeout: cfg.LLMTimeout},
			MaxInflightPerKey: cfg.RelayMaxInflightPerKey,
			Metrics:           wm,
		}
	}

	// Tier0 moat layer (FORGE_RUNTIME §3): loaded once here, resident for
	// the process lifetime, shared verbatim by every domain prompt.
	tier0, err := forgeworker.LoadTier0(cfg.TheoryDir, cfg.TheorySOPMaxChars, logger)
	if err != nil {
		return fmt.Errorf("load tier0: %w", err)
	}

	pipeline := &forgeworker.Pipeline{
		LLM: llm,
		Control: forgeworker.NewHTTPControlPlane(internalclient.Client{
			BaseURL:       cfg.NailforgeURL,
			InternalToken: cfg.InternalToken,
			HTTPClient:    &http.Client{Timeout: 30 * time.Second},
		}),
		Store:   store,
		Metrics: wm,
		Logger:  logger,
		Tier0:   tier0,
		Cfg: forgeworker.PipelineConfig{
			Model:                  cfg.DeepSeekModel,
			AtomMaxTokens:          cfg.AtomMaxTokens,
			ForgeTokenBudget:       cfg.ForgeTokenBudget,
			FreeForgeTokenBudget:   cfg.FreeForgeTokenBudget,
			MaxReforge:             cfg.MaxReforge,
			ClarifyEnabled:         cfg.ClarifyEnabled,
			ClarifyMaxRounds:       cfg.ClarifyMaxRounds,
			MaterialLimit:          cfg.MaterialLimit,
			AutoAdjustMax:          cfg.AutoAdjustMax,
			GranularityLintEnabled: cfg.GranularityLintEnabled,
			FireAtomicEnabled:      cfg.FireAtomicEnabled,
			FirePlanRetry:          cfg.FirePlanRetry,
			DagLintEnabled:         cfg.DagLintEnabled,
			DecompEnabled:          cfg.DecompEnabled,
			DecompPackagesPerUnit:  cfg.DecompPackagesPerUnit,
			DecompMaxUnits:         cfg.DecompMaxUnits,
		},
	}
	worker := &forgeworker.Worker{
		NC:       nc,
		Pipeline: pipeline,
		Logger:   logger,
		Slots:    cfg.WorkerSlotsPerProc,
	}
	if err := worker.EnsureTopology(ctx); err != nil {
		return fmt.Errorf("ensure topology: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", reg.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	// Quality-source distillation (forge_order_loop_spec §10.4): operator
	// side endpoint riding the worker's resident LLM client + Tier0.
	mux.HandleFunc("POST /internal/distill", forgeworker.DistillHandler(pipeline, cfg.InternalToken))
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server", slog.String("error", err.Error()))
		}
	}()

	logger.Info("forge-worker started",
		slog.String("addr", cfg.HTTPAddr),
		slog.Int("slots", cfg.WorkerSlotsPerProc),
		slog.Bool("mock_llm", len(cfg.DeepSeekKeys) == 0),
		slog.Int("tier0_chars", tier0.Chars),
		slog.Bool("tier0_truncated", tier0.Truncated),
		slog.String("tier0_source", tier0.Source))
	err = worker.Run(ctx)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	return err
}

func realLLMRequired() (bool, error) {
	raw := os.Getenv("FORGE_REQUIRE_REAL_LLM")
	if raw == "" {
		return false, nil
	}
	required, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("FORGE_REQUIRE_REAL_LLM: %w", err)
	}
	return required, nil
}
