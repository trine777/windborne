package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/windborne/backend/internal/shared/config"
)

func TestNewMuxInstallsHealthzAndMetrics(t *testing.T) {
	cfg := config.Config{Service: config.ServiceAccount}
	mux := NewMux(cfg, nil)

	for _, path := range []string{"/healthz", "/metrics"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
	}
}

func TestRunStartupUsesOpsOrderForStatefulServices(t *testing.T) {
	var got []string
	appendStep := func(name string) func(context.Context, config.Config) error {
		return func(context.Context, config.Config) error {
			got = append(got, name)
			return nil
		}
	}
	err := RunStartup(context.Background(), config.Config{Service: config.ServiceAccount, MigrateOnStart: true}, StartupHooks{
		PingDB:          appendStep("ping database"),
		MigrateUp:       appendStep("migrate up"),
		ConnectNATS:     appendStep("connect nats"),
		EnsureJetStream: appendStep("ensure jetstream"),
		StartBackground: appendStep("start background workers"),
	})
	if err != nil {
		t.Fatalf("RunStartup: %v", err)
	}
	want := []string{"ping database", "migrate up", "connect nats", "ensure jetstream", "start background workers"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("startup order = %#v, want %#v", got, want)
	}
}

func TestRunStartupSkipsMigrationWhenDisabled(t *testing.T) {
	var got []string
	appendStep := func(name string) func(context.Context, config.Config) error {
		return func(context.Context, config.Config) error {
			got = append(got, name)
			return nil
		}
	}
	err := RunStartup(context.Background(), config.Config{Service: config.ServiceAccount, MigrateOnStart: false}, StartupHooks{
		PingDB:          appendStep("ping database"),
		MigrateUp:       func(context.Context, config.Config) error { return errors.New("must not run") },
		ConnectNATS:     appendStep("connect nats"),
		EnsureJetStream: appendStep("ensure jetstream"),
		StartBackground: appendStep("start background workers"),
	})
	if err != nil {
		t.Fatalf("RunStartup: %v", err)
	}
	want := []string{"ping database", "connect nats", "ensure jetstream", "start background workers"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("startup order = %#v, want %#v", got, want)
	}
}

func TestRunStartupSkipsInfrastructureForGateway(t *testing.T) {
	fail := func(context.Context, config.Config) error { return errors.New("should not run") }
	err := RunStartup(context.Background(), config.Config{Service: config.ServiceGateway}, StartupHooks{
		PingDB:          fail,
		MigrateUp:       fail,
		ConnectNATS:     fail,
		EnsureJetStream: fail,
		StartBackground: fail,
	})
	if err != nil {
		t.Fatalf("RunStartup gateway: %v", err)
	}
}

func TestRunStartupRequiresHooksForStatefulServices(t *testing.T) {
	err := RunStartup(context.Background(), config.Config{Service: config.ServiceAccount}, StartupHooks{})
	if err == nil {
		t.Fatal("RunStartup returned nil without hooks")
	}
}

func TestNewMuxInstallsServiceRoutes(t *testing.T) {
	cfg := config.Config{Service: config.ServiceAccount, InternalToken: "secret"}
	mux := NewMux(cfg, func(m *http.ServeMux, cfg config.Config) {
		m.HandleFunc("/custom", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/custom", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("custom status = %d", rec.Code)
	}
}

func TestNewMuxGuardsInternalRoutes(t *testing.T) {
	cfg := config.Config{Service: config.ServiceAccount, InternalToken: "secret"}
	mux := NewMux(cfg, func(m *http.ServeMux, cfg config.Config) {
		m.HandleFunc("/internal/profile", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/internal/profile", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("unguarded internal status = %d, want 403", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/internal/profile", nil)
	req.Header.Set("X-Internal-Token", "secret")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("guarded internal status = %d, want 204", rec.Code)
	}
}
