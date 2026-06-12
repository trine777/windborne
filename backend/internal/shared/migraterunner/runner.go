// Package migraterunner executes embedded golang-migrate SQL migrations
// for one service database during startup (after DB ping, before NATS).
package migraterunner

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	pgx5 "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/windborne/backend/migrations"
)

// Up applies all pending migrations from migrations.FS subdirectory dir
// (account/commerce/payment/entitlement/forge) against databaseURL.
func Up(databaseURL, dir string) error {
	m, db, err := newMigrate(databaseURL, dir)
	if err != nil {
		return err
	}
	defer db.Close()
	defer func() {
		srcErr, dbErr := m.Close()
		_ = srcErr
		_ = dbErr
	}()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up %s: %w", dir, err)
	}
	return nil
}

// Down rolls back all migrations. Test/ops use only.
func Down(databaseURL, dir string) error {
	m, db, err := newMigrate(databaseURL, dir)
	if err != nil {
		return err
	}
	defer db.Close()
	defer m.Close()
	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate down %s: %w", dir, err)
	}
	return nil
}

// Steps applies n migrations forward (n>0) or backward (n<0). Manual
// rollback path of ops_and_deploy §0.1 step 4 -- never run automatically.
func Steps(databaseURL, dir string, n int) error {
	m, db, err := newMigrate(databaseURL, dir)
	if err != nil {
		return err
	}
	defer db.Close()
	defer m.Close()
	if err := m.Steps(n); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate steps %d %s: %w", n, dir, err)
	}
	return nil
}

func newMigrate(databaseURL, dir string) (*migrate.Migrate, *sql.DB, error) {
	src, err := iofs.New(migrations.FS, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("open embedded migrations %s: %w", dir, err)
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}
	driver, err := pgx5.WithInstance(db, &pgx5.Config{})
	if err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("migrate driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("migrate instance: %w", err)
	}
	return m, db, nil
}
