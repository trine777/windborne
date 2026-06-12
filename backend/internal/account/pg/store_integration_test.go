package pg

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/account/app"
	"github.com/windborne/backend/internal/account/domain"
	"github.com/windborne/backend/internal/shared/migraterunner"
)

// Integration tests run only against a real database:
//
//	TEST_ACCOUNT_DB_URL=postgres://... go test ./internal/account/pg/
func testStore(t *testing.T) (*Store, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_ACCOUNT_DB_URL")
	if url == "" {
		t.Skip("TEST_ACCOUNT_DB_URL not set; skipping Postgres integration tests")
	}
	if err := migraterunner.Up(url, "account"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	for _, table := range []string{
		"outbox", "credit_ledger", "reservations", "refresh_tokens",
		"one_time_tokens", "nonces", "credentials", "identities", "wallets", "accounts",
	} {
		if _, err := pool.Exec(context.Background(), "DELETE FROM "+table); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
	return NewStore(pool), pool
}

func newID(t *testing.T, n int) string {
	t.Helper()
	return fmt.Sprintf("00000000-0000-7000-8000-%012d", n)
}

func TestPGAccountIdentityCredentialRoundTrip(t *testing.T) {
	store, _ := testStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	accountID := newID(t, 1)

	err := store.InTx(ctx, func(tx app.Tx) error {
		if err := tx.InsertAccount(ctx, domain.Account{ID: accountID, Status: domain.AccountStatusActive, CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
		if err := tx.InsertIdentity(ctx, domain.Identity{ID: newID(t, 2), AccountID: accountID, Provider: domain.ProviderAccount, ProviderUID: "it@example.com", LinkedAt: now}); err != nil {
			return err
		}
		if err := tx.UpsertPasswordCredential(ctx, domain.Credential{ID: newID(t, 3), AccountID: accountID, Kind: "password", Hash: "$argon2id$test", CreatedAt: now}); err != nil {
			return err
		}
		return tx.EnsureWallet(ctx, accountID, 1, now)
	})
	if err != nil {
		t.Fatalf("setup tx: %v", err)
	}

	// uq_identity_provider -> ErrIdentityConflict
	err = store.InTx(ctx, func(tx app.Tx) error {
		return tx.InsertIdentity(ctx, domain.Identity{ID: newID(t, 4), AccountID: accountID, Provider: domain.ProviderAccount, ProviderUID: "it@example.com", LinkedAt: now})
	})
	if !errors.Is(err, app.ErrIdentityConflict) {
		t.Fatalf("duplicate identity = %v, want ErrIdentityConflict", err)
	}

	account, err := store.GetAccount(ctx, accountID)
	if err != nil || account.Status != domain.AccountStatusActive {
		t.Fatalf("get account = %+v err=%v", account, err)
	}
	identities, err := store.ListIdentities(ctx, accountID)
	if err != nil || len(identities) != 1 || identities[0].ProviderUID != "it@example.com" {
		t.Fatalf("identities = %+v err=%v", identities, err)
	}

	// credential upsert replaces the password row
	err = store.InTx(ctx, func(tx app.Tx) error {
		return tx.UpsertPasswordCredential(ctx, domain.Credential{ID: newID(t, 5), AccountID: accountID, Kind: "password", Hash: "$argon2id$new", CreatedAt: now})
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	err = store.InTx(ctx, func(tx app.Tx) error {
		cred, err := tx.GetPasswordCredential(ctx, accountID)
		if err != nil {
			return err
		}
		if cred.Hash != "$argon2id$new" {
			return fmt.Errorf("hash = %s", cred.Hash)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("get credential: %v", err)
	}

	// non-uuid id -> ErrNotFound (22P02 translation)
	if _, err := store.GetAccount(ctx, "not-a-uuid"); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("non-uuid get = %v, want ErrNotFound", err)
	}
}

func TestPGWalletServiceFlowWithOutbox(t *testing.T) {
	store, pool := testStore(t)
	ctx := context.Background()
	accountID := newID(t, 10)
	svc := app.NewWalletService(store, nil, nil, time.Minute)

	if _, _, _, err := svc.Credit(ctx, accountID, 1000, "order_1"); err != nil {
		t.Fatalf("credit: %v", err)
	}
	// dedup floor: same ref_no replays the prior fact
	if _, _, replayed, err := svc.Credit(ctx, accountID, 1000, "order_1"); err != nil || !replayed {
		t.Fatalf("credit replay = %v replayed=%v", err, replayed)
	}

	res, _, err := svc.ReservePaid(ctx, accountID, 400, "forge_1")
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if _, _, err := svc.ReservePaid(ctx, accountID, 9999, "forge_2"); !errors.Is(err, domain.ErrInsufficient) {
		t.Fatalf("over-reserve = %v, want ErrInsufficient", err)
	}
	if _, _, err := svc.Commit(ctx, res.ID, domain.ReservationKindPaid); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if _, _, err := svc.Release(ctx, res.ID, nil, app.ReleaseCauseForgeFail, app.ReleaseCauseForgeFail); !errors.Is(err, domain.ErrResNotHeld) {
		t.Fatalf("release after commit = %v, want ErrResNotHeld", err)
	}

	wallet, err := store.GetWallet(ctx, accountID)
	if err != nil || wallet.Balance != 600 || wallet.Reserved != 0 {
		t.Fatalf("wallet = %+v err=%v", wallet, err)
	}

	// outbox rows committed atomically with the state changes
	var outboxCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM outbox`).Scan(&outboxCount); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	if outboxCount != 3 { // WalletCredited, CreditsReserved, CreditsCommitted
		t.Fatalf("outbox rows = %d, want 3", outboxCount)
	}

	// invariant audit is clean
	violations, err := store.AuditLedgerInvariants(ctx)
	if err != nil || violations != 0 {
		t.Fatalf("audit = %d err=%v", violations, err)
	}

	// ledger keyset pagination
	if _, _, _, err := svc.Credit(ctx, accountID, 10, "order_2"); err != nil {
		t.Fatalf("credit 2: %v", err)
	}
	page1, err := store.LedgerPage(ctx, accountID, nil, "", 2)
	if err != nil || len(page1) != 3 { // limit+1 probe
		t.Fatalf("page1 = %d err=%v, want 3 rows (limit+1)", len(page1), err)
	}
	last := page1[1]
	page2, err := store.LedgerPage(ctx, accountID, &last.CreatedAt, last.ID, 2)
	if err != nil || len(page2) != 1 {
		t.Fatalf("page2 = %d err=%v, want 1 row", len(page2), err)
	}
}

func TestPGRefreshRotationAndNonces(t *testing.T) {
	store, _ := testStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	accountID := newID(t, 20)
	familyID := newID(t, 21)

	err := store.InTx(ctx, func(tx app.Tx) error {
		if err := tx.InsertAccount(ctx, domain.Account{ID: accountID, Status: domain.AccountStatusActive, CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
		return tx.InsertRefresh(ctx, domain.RefreshToken{
			ID: newID(t, 22), AccountID: accountID, FamilyID: familyID,
			TokenHash: "hash-1", IssuedAt: now, ExpiresAt: now.Add(time.Hour),
		})
	})
	if err != nil {
		t.Fatalf("insert refresh: %v", err)
	}

	// uq_refresh_hash
	err = store.InTx(ctx, func(tx app.Tx) error {
		return tx.InsertRefresh(ctx, domain.RefreshToken{
			ID: newID(t, 23), AccountID: accountID, FamilyID: familyID,
			TokenHash: "hash-1", IssuedAt: now, ExpiresAt: now.Add(time.Hour),
		})
	})
	if !errors.Is(err, app.ErrDuplicate) {
		t.Fatalf("duplicate hash = %v, want ErrDuplicate", err)
	}

	err = store.InTx(ctx, func(tx app.Tx) error {
		if err := tx.InsertRefresh(ctx, domain.RefreshToken{
			ID: newID(t, 24), AccountID: accountID, FamilyID: familyID,
			TokenHash: "hash-2", IssuedAt: now, ExpiresAt: now.Add(time.Hour),
		}); err != nil {
			return err
		}
		if err := tx.MarkRefreshRotated(ctx, newID(t, 22), newID(t, 24)); err != nil {
			return err
		}
		return tx.RevokeRefreshFamily(ctx, familyID, now)
	})
	if err != nil {
		t.Fatalf("rotate+revoke: %v", err)
	}
	err = store.InTx(ctx, func(tx app.Tx) error {
		token, err := tx.FindRefreshByHash(ctx, "hash-1")
		if err != nil {
			return err
		}
		if token.RotatedTo != newID(t, 24) || token.RevokedAt == nil {
			return fmt.Errorf("token = %+v", token)
		}
		token2, err := tx.FindRefreshByHash(ctx, "hash-2")
		if err != nil {
			return err
		}
		if token2.RevokedAt == nil {
			return fmt.Errorf("family member not revoked: %+v", token2)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify rotation: %v", err)
	}

	// nonce consume-once
	err = store.InTx(ctx, func(tx app.Tx) error {
		return tx.InsertNonce(ctx, domain.Nonce{Address: "addr1", Value: "n1", IssuedAt: now, ExpiresAt: now.Add(time.Minute)})
	})
	if err != nil {
		t.Fatalf("insert nonce: %v", err)
	}
	err = store.InTx(ctx, func(tx app.Tx) error {
		return tx.ConsumeNonce(ctx, "addr1", "n1", now)
	})
	if err != nil {
		t.Fatalf("consume nonce: %v", err)
	}
	err = store.InTx(ctx, func(tx app.Tx) error {
		return tx.ConsumeNonce(ctx, "addr1", "n1", now)
	})
	if !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("double consume = %v, want ErrNotFound", err)
	}
}

func TestPGExpiredReservationsSweep(t *testing.T) {
	store, _ := testStore(t)
	ctx := context.Background()
	accountID := newID(t, 30)
	svc := app.NewWalletService(store, nil, nil, time.Nanosecond) // immediate expiry

	if _, _, _, err := svc.Credit(ctx, accountID, 1000, "order_1"); err != nil {
		t.Fatalf("credit: %v", err)
	}
	if _, _, err := svc.ReservePaid(ctx, accountID, 500, "forge_1"); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	time.Sleep(5 * time.Millisecond)

	scanned, released, failed := svc.SweepExpired(ctx, 100)
	if scanned != 1 || released != 1 || failed != 0 {
		t.Fatalf("sweep = %d/%d/%d", scanned, released, failed)
	}
	wallet, err := store.GetWallet(ctx, accountID)
	if err != nil || wallet.Reserved != 0 || wallet.Balance != 1000 {
		t.Fatalf("wallet after sweep = %+v err=%v", wallet, err)
	}
}
