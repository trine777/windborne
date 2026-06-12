package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/commerce/repository"
	"github.com/windborne/backend/internal/commerce/usecase"
	"github.com/windborne/backend/internal/shared/migraterunner"
)

// Integration tests run only against a real database:
//
//	TEST_COMMERCE_DB_URL=postgres://... go test ./internal/commerce/repository/
func testRepo(t *testing.T) (*repository.Postgres, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_COMMERCE_DB_URL")
	if url == "" {
		t.Skip("TEST_COMMERCE_DB_URL not set; skipping Postgres integration tests")
	}
	if err := migraterunner.Up(url, "commerce"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	for _, table := range []string{"outbox", "idempotency_keys", "orders", "products"} {
		if _, err := pool.Exec(context.Background(), "DELETE FROM "+table); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
	return repository.NewPostgres(pool), pool
}

const testAccount = "00000000-0000-7000-8000-000000000001"

func placeOrder(t *testing.T, repo *repository.Postgres, product domain.Product, now time.Time) domain.Order {
	t.Helper()
	ctx := context.Background()
	order := domain.Order{
		OrderNo:   domain.NewOrderNo(),
		AccountID: testAccount,
		ProductID: product.ID,
		Kind:      product.Kind,
		Status:    domain.OrderStatusPlaced,
		Amount:    product.Price,
		Currency:  product.Currency,
		Snapshot:  product,
		CreatedAt: now,
	}
	if err := repo.InsertPlacedOrder(ctx, order); err != nil {
		t.Fatalf("InsertPlacedOrder: %v", err)
	}
	attached, err := repo.AttachPayInfo(ctx, order.OrderNo, "00000000-0000-7000-8000-00000000aaaa",
		domain.PayInfo{PayAmount: product.Price, QR: "wxp://x", ExpiresAt: now.Add(5 * time.Minute)}, now)
	if err != nil {
		t.Fatalf("AttachPayInfo: %v", err)
	}
	return attached
}

func TestPGSeedAndOrderLifecycle(t *testing.T) {
	repo, pool := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	// Seeding twice stays idempotent.
	catalogue := usecase.SeedCatalogue()
	if err := repo.SeedProducts(ctx, catalogue); err != nil {
		t.Fatalf("SeedProducts: %v", err)
	}
	if err := repo.SeedProducts(ctx, catalogue); err != nil {
		t.Fatalf("SeedProducts replay: %v", err)
	}
	product, err := repo.Product(ctx, usecase.SeedCreditsPackID)
	if err != nil || !product.Purchasable {
		t.Fatalf("Product = %#v err=%v", product, err)
	}

	order := placeOrder(t, repo, product, now)
	if order.Status != domain.OrderStatusPlaced || order.PayInfo == nil || order.IntentID == "" {
		t.Fatalf("placed order = %#v", order)
	}
	var placedEvents int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM outbox WHERE event_type = 'OrderPlaced'`).Scan(&placedEvents); err != nil || placedEvents != 1 {
		t.Fatalf("OrderPlaced outbox rows = %d err=%v", placedEvents, err)
	}

	// mark-paid + fulfill-once in one tx; replay is a no-op.
	result, err := repo.MarkPaidFulfilled(ctx, order.OrderNo, now)
	if err != nil || !result.PaidNow || !result.FulfilledNow || result.Order.Status != domain.OrderStatusFulfilled {
		t.Fatalf("MarkPaidFulfilled = %#v err=%v", result, err)
	}
	replay, err := repo.MarkPaidFulfilled(ctx, order.OrderNo, now)
	if err != nil || replay.PaidNow || replay.FulfilledNow {
		t.Fatalf("replay = %#v err=%v", replay, err)
	}
	var fulfilledEvents int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM outbox WHERE event_type = 'OrderFulfilled'`).Scan(&fulfilledEvents); err != nil || fulfilledEvents != 1 {
		t.Fatalf("OrderFulfilled outbox rows = %d err=%v", fulfilledEvents, err)
	}
}

func TestPGExpireAndSweep(t *testing.T) {
	repo, _ := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	if err := repo.SeedProducts(ctx, usecase.SeedCatalogue()); err != nil {
		t.Fatalf("SeedProducts: %v", err)
	}
	product, err := repo.Product(ctx, usecase.SeedCreditsPackID)
	if err != nil {
		t.Fatalf("Product: %v", err)
	}

	first := placeOrder(t, repo, product, now.Add(-2*time.Hour))
	second := placeOrder(t, repo, product, now)

	// Targeted expire (PaymentIntentExpired consumer path).
	expired, changed, err := repo.ExpireOrder(ctx, first.OrderNo, now)
	if err != nil || !changed || expired.Status != domain.OrderStatusExpired {
		t.Fatalf("expire = %#v changed=%v err=%v", expired, changed, err)
	}
	// Replay returns unchanged.
	if _, changed, err := repo.ExpireOrder(ctx, first.OrderNo, now); err != nil || changed {
		t.Fatalf("expire replay changed=%v err=%v", changed, err)
	}

	// Backstop sweep flips only stale placed orders.
	third := placeOrder(t, repo, product, now.Add(-90*time.Minute))
	n, err := repo.SweepExpired(ctx, now.Add(-time.Hour), now, 10)
	if err != nil || n != 1 {
		t.Fatalf("sweep = %d err=%v", n, err)
	}
	swept, err := repo.Order(ctx, third.OrderNo)
	if err != nil || swept.Status != domain.OrderStatusExpired {
		t.Fatalf("swept order = %#v err=%v", swept, err)
	}
	fresh, err := repo.Order(ctx, second.OrderNo)
	if err != nil || fresh.Status != domain.OrderStatusPlaced {
		t.Fatalf("fresh order = %#v err=%v", fresh, err)
	}
}

func TestPGPaidOrderByAssetAndListCursor(t *testing.T) {
	repo, _ := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	if err := repo.SeedProducts(ctx, usecase.SeedCatalogue()); err != nil {
		t.Fatalf("SeedProducts: %v", err)
	}
	nailPack, err := repo.Product(ctx, usecase.SeedNailPackID)
	if err != nil {
		t.Fatalf("Product: %v", err)
	}

	order := placeOrder(t, repo, nailPack, now)
	if _, err := repo.PaidOrderByAsset(ctx, testAccount, nailPack.AssetRef); err != domain.ErrNotFound {
		t.Fatalf("by-asset before paid err = %v, want ErrNotFound", err)
	}
	if _, err := repo.MarkPaidFulfilled(ctx, order.OrderNo, now); err != nil {
		t.Fatalf("MarkPaidFulfilled: %v", err)
	}
	found, err := repo.PaidOrderByAsset(ctx, testAccount, nailPack.AssetRef)
	if err != nil || found.OrderNo != order.OrderNo {
		t.Fatalf("by-asset = %#v err=%v", found, err)
	}

	for i := 0; i < 3; i++ {
		placeOrder(t, repo, nailPack, now.Add(time.Duration(i+1)*time.Second))
	}
	page1, err := repo.ListOrders(ctx, repository.ListQuery{Limit: 2})
	if err != nil || len(page1) != 3 { // Limit+1 rows signal another page
		t.Fatalf("page1 = %d err=%v", len(page1), err)
	}
}
