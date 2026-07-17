package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/metrics"
	"github.com/windborne/backend/internal/shared/migraterunner"
	"github.com/windborne/backend/internal/shared/obs"
	"github.com/windborne/backend/internal/shared/postgres"
)

// Runtime carries the real infrastructure handles for one service
// process after the ops_and_deploy startup order completed:
// ping DB -> migrate up -> connect NATS -> ensure JetStream.
type Runtime struct {
	Cfg     config.Config
	Logger  *slog.Logger
	Metrics *metrics.Registry
	Pool    *pgxpool.Pool
	NC      *nats.Conn
	Outbox  *bus.PGOutboxStore
}

// Builder installs routes and returns background jobs to run for the
// lifetime of the process (sweepers, consumers, relay extras).
type Builder func(rt *Runtime, mux *http.ServeMux) (background []func(context.Context), err error)

// MigrationsDir maps a service to its embedded migrations subdirectory.
func MigrationsDir(service config.ServiceName) string {
	if service == config.ServiceNailforge {
		return "forge"
	}
	return string(service)
}

// Run is the production entrypoint: full startup order, embedded outbox
// relay, Prometheus /metrics, request logging, and internal-token guard.
func Run(name config.ServiceName, build Builder) {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := Healthcheck(name); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.Load(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	logger := obs.NewLogger(string(name))
	ctx := context.Background()

	rt, background, handler, err := buildRuntime(ctx, cfg, logger, build)
	if err != nil {
		logger.Error("startup failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer closeRuntime(rt)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	for _, job := range background {
		go job(runCtx)
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Info("service listening", slog.String("addr", cfg.HTTPAddr))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func buildRuntime(ctx context.Context, cfg config.Config, logger *slog.Logger, build Builder) (*Runtime, []func(context.Context), http.Handler, error) {
	rt := &Runtime{
		Cfg:     cfg,
		Logger:  logger,
		Metrics: metrics.NewRegistry(string(cfg.Service)),
	}

	var background []func(context.Context)

	if cfg.Service != config.ServiceGateway {
		pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("ping database: %w", err)
		}
		rt.Pool = pool

		if cfg.MigrateOnStart {
			if err := migraterunner.Up(cfg.DatabaseURL, MigrationsDir(cfg.Service)); err != nil {
				return nil, nil, nil, fmt.Errorf("migrate up: %w", err)
			}
		}

		nc, err := bus.Connect(ctx, cfg.NATSURL)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("connect nats: %w", err)
		}
		rt.NC = nc

		if err := bus.EnsureTopology(ctx, nc, cfg.Service); err != nil {
			return nil, nil, nil, fmt.Errorf("ensure jetstream: %w", err)
		}

		rt.Outbox = bus.NewPGOutboxStore(pool)
		publisher, err := bus.NewJetStreamPublisher(nc)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("jetstream publisher: %w", err)
		}
		relay := bus.NewRelay(string(cfg.Service), rt.Outbox, publisher, logger)
		relay.OnStats = func() {
			statsCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if unsent, oldest, err := rt.Outbox.Stats(statsCtx); err == nil {
				rt.Metrics.SetOutboxStats(unsent, oldest)
			}
			rt.Metrics.JobRan("outbox_relay")
		}
		background = append(background, relay.Run)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", httpapi.Healthz(string(cfg.Service)))
	mux.Handle("/metrics", rt.Metrics.Handler())

	extra, err := build(rt, mux)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("install routes: %w", err)
	}
	background = append(background, extra...)

	var handler http.Handler = mux
	handler = guardInternal(cfg.InternalToken, handler)
	handler = rt.Metrics.Middleware(handler)
	handler = obs.RequestLogger(logger, string(cfg.Service), cfg.LogHashSalt, handler)
	return rt, background, handler, nil
}

func closeRuntime(rt *Runtime) {
	if rt.NC != nil {
		rt.NC.Close()
	}
	if rt.Pool != nil {
		rt.Pool.Close()
	}
}
