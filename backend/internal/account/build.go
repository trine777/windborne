// Package account wires the account service for service.Run: Postgres
// store, auth/wallet services, HTTP surface, and the background jobs
// (TTL sweeper, ledger invariant audit, OrderFulfilled consumer).
package account

import (
	"context"
	"crypto/ed25519"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/windborne/backend/internal/account/app"
	accountpg "github.com/windborne/backend/internal/account/pg"
	sharedauth "github.com/windborne/backend/internal/shared/auth"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/service"
)

const (
	sweepBatch       = 256
	auditInterval    = 24 * time.Hour
	minSweepInterval = 30 * time.Second
	maxSweepInterval = time.Minute
)

// challengeDomain extracts the host from PUBLIC_BASE_URL for the
// wallet challenge message (S-wallet anti-phishing domain binding).
func challengeDomain(baseURL string) string {
	if u, err := url.Parse(baseURL); err == nil && u.Host != "" {
		return u.Host
	}
	return ""
}

// Build is the service.Run builder for the account service.
func Build(rt *service.Runtime, mux *http.ServeMux) ([]func(context.Context), error) {
	privateKey, err := sharedauth.ParsePrivateKey(rt.Cfg.AccountJWTPrivateKey)
	if err != nil {
		return nil, err
	}

	store := accountpg.NewStore(rt.Pool)
	m := app.NewMetrics(rt.Metrics)

	// S11.2 reset-mail channel: SMTP when configured (always in prod —
	// config.Load fail-fasts otherwise), INFO-log fallback in dev.
	var mailer app.Mailer
	switch {
	case rt.Cfg.SMTPHost != "":
		mailer = app.SMTPMailer{
			Host:     rt.Cfg.SMTPHost,
			Port:     rt.Cfg.SMTPPort,
			Username: rt.Cfg.SMTPUser,
			Password: rt.Cfg.SMTPPass,
			From:     rt.Cfg.SMTPFrom,
			BaseURL:  rt.Cfg.PublicBaseURL,
		}
	case rt.Cfg.Env == "dev":
		mailer = app.LogMailer{Logger: rt.Logger}
	}

	auth := app.NewAuthService(store, m, rt.Logger, app.AuthConfig{
		PrivateKey:    privateKey,
		KeyID:         sharedauth.KeyID(privateKey.Public().(ed25519.PublicKey)),
		AccessTTL:     rt.Cfg.JWTAccessTTL,
		RefreshTTL:    rt.Cfg.RefreshTTL,
		NonceTTL:      rt.Cfg.NonceTTL,
		ResetTokenTTL: rt.Cfg.ResetTokenTTL,
		PasswordParams: app.PasswordParams{
			Memory:  rt.Cfg.Argon2Memory,
			Time:    rt.Cfg.Argon2Time,
			Threads: rt.Cfg.Argon2Threads,
		},
		LockoutThreshold: rt.Cfg.LoginLockoutThreshold,
		LockoutDuration:  time.Duration(rt.Cfg.LoginLockoutMinutes) * time.Minute,
		Mailer:           mailer,
		ChallengeDomain:  challengeDomain(rt.Cfg.PublicBaseURL),
	})
	wallets := app.NewWalletService(store, m, rt.Logger, rt.Cfg.ReservationTTL)

	app.NewServer(auth, wallets, store, rt.Logger).Install(mux)

	sweeper := func(ctx context.Context) {
		interval := rt.Cfg.ReservationTTL / 15
		if interval < minSweepInterval {
			interval = minSweepInterval
		}
		if interval > maxSweepInterval {
			interval = maxSweepInterval
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				scanned, released, failed := wallets.SweepExpired(ctx, sweepBatch)
				m.JobRan("reservation_ttl_sweep")
				rt.Logger.Info("reservation ttl sweep",
					slog.Int("scanned", scanned),
					slog.Int("released", released),
					slog.Int("failed", failed))
			}
		}
	}

	auditor := func(ctx context.Context) {
		run := func() {
			violations, err := store.AuditLedgerInvariants(ctx)
			if err != nil {
				rt.Logger.Error("ledger invariant audit failed", slog.String("error", err.Error()))
				return
			}
			m.LedgerInvariantViolations.Set(float64(violations))
			m.JobRan("ledger_invariant_audit")
			rt.Logger.Info("ledger invariant audit", slog.Int("violations", violations))
		}
		run()
		ticker := time.NewTicker(auditInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}

	spec, err := bus.ConsumerSpecFor("account-order_fulfilled")
	if err != nil {
		return nil, err
	}
	dead := bus.NewPGDeadEventStore(rt.Pool)
	handler := app.OrderFulfilledHandler(wallets, rt.Logger)
	consumer := func(ctx context.Context) {
		if err := bus.RunConsumer(ctx, rt.NC, spec, dead, rt.Logger, handler); err != nil {
			rt.Logger.Error("order_fulfilled consumer stopped", slog.String("error", err.Error()))
		}
	}

	return []func(context.Context){sweeper, auditor, consumer}, nil
}
