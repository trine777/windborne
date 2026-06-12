package entitlement

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/migraterunner"
)

// newIntegrationPool migrates entitlement_db and truncates the tables.
// Guarded by TEST_ENTITLEMENT_DB_URL (skipped when unset).
func newIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_ENTITLEMENT_DB_URL")
	if dsn == "" {
		t.Skip("TEST_ENTITLEMENT_DB_URL not set; skipping entitlement Postgres integration tests")
	}
	if err := migraterunner.Up(dsn, "entitlement"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(context.Background(),
		`TRUNCATE entitlements, asset_access_log, outbox, dead_events`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return pool
}

func TestPGRepositoryGrantIsIdempotentAndEmitsOutboxOnce(t *testing.T) {
	pool := newIntegrationPool(t)
	repo := NewPGRepository(pool)
	ctx := context.Background()
	accountID := NewUUID()
	now := time.Now().UTC()

	first, created, err := repo.Grant(ctx, accountID, KindAsset, "skills/asset-1.tar", now)
	if err != nil {
		t.Fatalf("first grant: %v", err)
	}
	if !created {
		t.Fatal("first grant reported created=false")
	}

	second, created, err := repo.Grant(ctx, accountID, KindAsset, "skills/asset-1.tar", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("replay grant: %v", err)
	}
	if created {
		t.Fatal("replay grant reported created=true")
	}
	if second.ID != first.ID {
		t.Fatalf("replay returned ID %q, want %q", second.ID, first.ID)
	}

	var outboxCount int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM outbox WHERE event_type = 'AssetGranted'`).Scan(&outboxCount); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	if outboxCount != 1 {
		t.Fatalf("AssetGranted outbox rows = %d, want 1 (replay must not re-emit)", outboxCount)
	}

	ent, ok, err := repo.Find(ctx, accountID, KindAsset, "skills/asset-1.tar")
	if err != nil || !ok {
		t.Fatalf("find: ok=%v err=%v", ok, err)
	}
	if !ent.Active() || ent.ValidityFrom != nil || ent.ValidityTo != nil {
		t.Fatalf("entitlement = %#v, want active + NULL validity (perpetual)", ent)
	}
}

func TestPGRepositoryAccessLogAppendsRowAndOutboxAtomically(t *testing.T) {
	pool := newIntegrationPool(t)
	repo := NewPGRepository(pool)
	ctx := context.Background()
	accountID := NewUUID()

	for i := 0; i < 2; i++ {
		if _, err := repo.AppendAccessLog(ctx, accountID, "skills/asset-1.tar", time.Now().UTC()); err != nil {
			t.Fatalf("append access log: %v", err)
		}
	}

	var logCount, outboxCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM asset_access_log WHERE account_id = $1`, accountID).Scan(&logCount); err != nil {
		t.Fatalf("count log: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM outbox WHERE event_type = 'AssetAccessIssued'`).Scan(&outboxCount); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	if logCount != 2 || outboxCount != 2 {
		t.Fatalf("log=%d outbox=%d, want 2/2 (one event per access fact)", logCount, outboxCount)
	}
}

func TestPGRepositoryListsPageWithKeysetCursor(t *testing.T) {
	pool := newIntegrationPool(t)
	repo := NewPGRepository(pool)
	ctx := context.Background()
	accountID := NewUUID()
	base := time.Now().UTC().Truncate(time.Second)

	refs := []string{"a", "b", "c"}
	for i, ref := range refs {
		if _, _, err := repo.Grant(ctx, accountID, KindAsset, ref, base.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("grant %s: %v", ref, err)
		}
	}

	firstPage, err := repo.ListEntitlements(ctx, accountID, nil, 2)
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if len(firstPage) != 3 {
		t.Fatalf("first page rows = %d, want limit+1 = 3", len(firstPage))
	}
	if !firstPage[0].GrantedAt.After(firstPage[1].GrantedAt) {
		t.Fatalf("not newest-first: %v then %v", firstPage[0].GrantedAt, firstPage[1].GrantedAt)
	}

	cursor := &httpapi.Cursor{CreatedAt: firstPage[1].GrantedAt, ID: firstPage[1].ID}
	secondPage, err := repo.ListEntitlements(ctx, accountID, cursor, 2)
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if len(secondPage) != 1 || secondPage[0].Ref != firstPage[2].Ref {
		t.Fatalf("second page = %#v, want exactly the remaining row %q", secondPage, firstPage[2].Ref)
	}
}
