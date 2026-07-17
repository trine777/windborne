package service

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
)

type RouteInstaller func(*http.ServeMux, config.Config)

type StartupHooks struct {
	PingDB          func(context.Context, config.Config) error
	MigrateUp       func(context.Context, config.Config) error
	ConnectNATS     func(context.Context, config.Config) error
	EnsureJetStream func(context.Context, config.Config) error
	StartBackground func(context.Context, config.Config) error
}

func Main(service config.ServiceName, install RouteInstaller) {
	MainWithHooks(service, install, StartupHooks{})
}

func MainWithHooks(service config.ServiceName, install RouteInstaller, hooks StartupHooks) {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := Healthcheck(service); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.Load(service)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := RunStartup(ctx, cfg, hooks); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	mux := NewMux(cfg, install)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func RunStartup(ctx context.Context, cfg config.Config, hooks StartupHooks) error {
	if cfg.Service == config.ServiceGateway {
		return nil
	}
	type startupStep struct {
		name string
		fn   func(context.Context, config.Config) error
	}
	steps := []startupStep{
		{"ping database", hooks.PingDB},
	}
	if cfg.MigrateOnStart {
		steps = append(steps, startupStep{"migrate up", hooks.MigrateUp})
	}
	steps = append(steps,
		startupStep{"connect nats", hooks.ConnectNATS},
		startupStep{"ensure jetstream", hooks.EnsureJetStream},
		startupStep{"start background workers", hooks.StartBackground},
	)
	for _, step := range steps {
		if step.fn == nil {
			return fmt.Errorf("%s: startup hook is not wired", step.name)
		}
		if err := step.fn(ctx, cfg); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return nil
}

func NewMux(cfg config.Config, install RouteInstaller) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", httpapi.Healthz(string(cfg.Service)))
	mux.HandleFunc("/metrics", httpapi.Metrics())
	if install != nil {
		install(mux, cfg)
	}
	return guardInternal(cfg.InternalToken, mux)
}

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

func Healthcheck(service config.ServiceName) error {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = config.DefaultAddr(service)
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "" || host == "::" {
		host = "127.0.0.1"
	}
	url := "http://" + net.JoinHostPort(host, port) + "/healthz"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck status %d", resp.StatusCode)
	}
	return nil
}
