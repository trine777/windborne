// Admin console service (admin_console_spec): feedback intake +
// operator surfaces. Startup is the standard order minus the NATS steps
// (no events published): ping DB -> migrate up -> listen.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/windborne/backend/internal/admin"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/idem"
	"github.com/windborne/backend/internal/shared/internalclient"
	"github.com/windborne/backend/internal/shared/metrics"
	"github.com/windborne/backend/internal/shared/migraterunner"
	"github.com/windborne/backend/internal/shared/obs"
	"github.com/windborne/backend/internal/shared/postgres"
	"github.com/windborne/backend/internal/shared/service"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := service.Healthcheck(config.ServiceAdmin); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.Load(config.ServiceAdmin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	logger := obs.NewLogger(string(config.ServiceAdmin))
	ctx := context.Background()

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("ping database failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	if cfg.MigrateOnStart {
		if err := migraterunner.Up(cfg.DatabaseURL, "admin"); err != nil {
			logger.Error("migrate up failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	reg := metrics.NewRegistry(string(config.ServiceAdmin))
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", httpapi.Healthz(string(config.ServiceAdmin)))
	mux.Handle("/metrics", reg.Handler())

	handler := admin.New(cfg, admin.NewPGStore(pool), idem.NewStore(pool),
		admin.NewPromClient(cfg.PrometheusURL), logger)
	if cfg.NailforgeURL != "" {
		// Material-request observation proxy (forge_order_loop_spec §10.3).
		handler.SetForgeClient(internalclient.Client{
			BaseURL:       cfg.NailforgeURL,
			InternalToken: cfg.InternalToken,
			HTTPClient:    &http.Client{Timeout: 10 * time.Second},
		})
	}
	if cfg.DiscordFeedbackWebhookURL != "" {
		// Dormant unless DISCORD_FEEDBACK_WEBHOOK_URL is set: relay each
		// new feedback to the operator's Discord channel (distinct from
		// the alertmanager alert webhook).
		handler.SetFeedbackNotifier(admin.NewDiscordNotifier(cfg.DiscordFeedbackWebhookURL, cfg.PublicBaseURL, logger))
		logger.Info("feedback discord relay enabled")
	}
	handler.Register(mux)

	var h http.Handler = mux
	h = admin.GuardAdmin(cfg.AdminToken, h)
	h = guardInternal(cfg.InternalToken, h)
	h = reg.Middleware(h)
	h = obs.RequestLogger(logger, string(config.ServiceAdmin), cfg.LogHashSalt, h)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Info("service listening", slog.String("addr", cfg.HTTPAddr))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

// guardInternal mirrors the shared service mux defense (S4); admin has
// no /internal endpoints today, kept for depth.
func guardInternal(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/internal/") {
			if token == "" || r.Header.Get("X-Internal-Token") != token {
				httpapi.Error(w, http.StatusForbidden, "Forbidden", "internal token required")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
