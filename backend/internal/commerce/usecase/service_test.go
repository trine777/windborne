package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/commerce/repository"
	"github.com/windborne/backend/internal/shared/events"
)

type fakePayments struct {
	err    error
	result IntentResult
	calls  int
}

func (f *fakePayments) CreateIntent(_ context.Context, orderNo, expectedAmount, provider string) (IntentResult, error) {
	f.calls++
	if f.err != nil {
		return IntentResult{}, f.err
	}
	if f.result.IntentID == "" {
		f.result = IntentResult{
			IntentID: "11111111-2222-3333-4444-555555555555",
			PayInfo: domain.PayInfo{
				PayAmount: expectedAmount,
				QR:        "wxp://pay-" + orderNo + "-" + provider,
				IsAuto:    1,
				ExpiresAt: time.Date(2026, 6, 11, 8, 30, 0, 0, time.UTC),
			},
		}
	}
	return f.result, nil
}

func newTestService(t *testing.T, payments PaymentIntents) (*Service, *repository.Memory) {
	t.Helper()
	repo := repository.NewMemory()
	if err := repo.SeedProducts(context.Background(), SeedCatalogue()); err != nil {
		t.Fatalf("SeedProducts: %v", err)
	}
	now := time.Date(2026, 6, 11, 8, 0, 0, 0, time.UTC)
	svc := New(repo, payments, nil, 35*time.Minute).WithClock(func() time.Time { return now })
	return svc, repo
}

func TestCreateOrderRejectsInvalidProvider(t *testing.T) {
	svc, _ := newTestService(t, &fakePayments{})
	_, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedCreditsPackID,
		Provider:  "paypal",
	})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err = %v, want validation", err)
	}
}

func TestCreateOrderStoresPlacedSnapshotAndPayInfo(t *testing.T) {
	payments := &fakePayments{}
	svc, repo := newTestService(t, payments)

	order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedCreditsPackID,
		Provider:  domain.ProviderWechatVMQ,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.Status != domain.OrderStatusPlaced || order.Amount != "600.00" || order.Currency != "CNY" {
		t.Fatalf("order = %#v", order)
	}
	if order.PayInfo == nil || order.PayInfo.QR == "" || order.PayInfo.PayAmount != "600.00" {
		t.Fatalf("pay_info = %#v", order.PayInfo)
	}
	if order.Snapshot.ID != SeedCreditsPackID {
		t.Fatalf("snapshot = %#v", order.Snapshot)
	}
	if payments.calls != 1 {
		t.Fatalf("CreateIntent calls = %d", payments.calls)
	}
	placed := repo.EventsOfType(events.EventOrderPlaced)
	if len(placed) != 1 {
		t.Fatalf("OrderPlaced events = %d", len(placed))
	}
}

func TestCreateOrderProviderFailureLeavesPlacedOrderAnd503(t *testing.T) {
	payments := &fakePayments{err: &IntentCreateError{Reason: "slot_exhausted", Cause: errors.New("503")}}
	svc, repo := newTestService(t, payments)

	_, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedNailPackID,
		Provider:  domain.ProviderUSDTBTCPay,
	})
	if !errors.Is(err, domain.ErrProviderUnavailable) {
		t.Fatalf("err = %v, want ErrProviderUnavailable", err)
	}
	// The bare placed order stays for the sweep; OrderPlaced never emitted.
	if got := len(repo.EventsOfType(events.EventOrderPlaced)); got != 0 {
		t.Fatalf("OrderPlaced events = %d, want 0", got)
	}
	orders, err := repo.ListOrders(context.Background(), repository.ListQuery{AccountID: "acct-1", Limit: 10})
	if err != nil || len(orders) != 1 || orders[0].Status != domain.OrderStatusPlaced {
		t.Fatalf("orders = %#v err=%v", orders, err)
	}
}

func TestMarkPaidFulfillsOnceAndIsIdempotent(t *testing.T) {
	svc, repo := newTestService(t, &fakePayments{})
	order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedNailPackID,
		Provider:  domain.ProviderUSDTBTCPay,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}

	first, err := svc.MarkPaid(context.Background(), order.OrderNo, "100.000123")
	if err != nil {
		t.Fatalf("MarkPaid first: %v", err)
	}
	second, err := svc.MarkPaid(context.Background(), order.OrderNo, "100.000123")
	if err != nil {
		t.Fatalf("MarkPaid second: %v", err)
	}
	if first.Status != domain.OrderStatusFulfilled || second.Status != domain.OrderStatusFulfilled {
		t.Fatalf("statuses = %s/%s", first.Status, second.Status)
	}
	if first.PaidAt == nil || second.PaidAt == nil || !first.PaidAt.Equal(*second.PaidAt) {
		t.Fatalf("paid_at not idempotent: first=%v second=%v", first.PaidAt, second.PaidAt)
	}
	fulfilled := repo.EventsOfType(events.EventOrderFulfilled)
	if len(fulfilled) != 1 {
		t.Fatalf("OrderFulfilled events = %d, want 1 (fulfil-once)", len(fulfilled))
	}
	var payload events.OrderFulfilled
	if err := json.Unmarshal(fulfilled[0].Payload, &payload); err != nil {
		t.Fatalf("decode OrderFulfilled: %v", err)
	}
	if payload.Kind != domain.FulfilKindFile || payload.AssetRef == nil || *payload.AssetRef == "" {
		t.Fatalf("nail_pack payload = %#v, want kind=file with asset_ref", payload)
	}
	if payload.Ref != order.OrderNo {
		t.Fatalf("ref = %s, want order_no", payload.Ref)
	}
}

func TestCreditsPackFulfilWithAmountRMB(t *testing.T) {
	svc, repo := newTestService(t, &fakePayments{})
	order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedCreditsPackID,
		Provider:  domain.ProviderWechatVMQ,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if _, err := svc.MarkPaid(context.Background(), order.OrderNo, "600.00"); err != nil {
		t.Fatalf("MarkPaid: %v", err)
	}
	fulfilled := repo.EventsOfType(events.EventOrderFulfilled)
	if len(fulfilled) != 1 {
		t.Fatalf("OrderFulfilled events = %d", len(fulfilled))
	}
	var payload events.OrderFulfilled
	if err := json.Unmarshal(fulfilled[0].Payload, &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Kind != domain.FulfilKindCredits || payload.AmountRMB == nil || *payload.AmountRMB != "600.00" {
		t.Fatalf("credits payload = %#v", payload)
	}
}

func TestCreateOrderCustomAmountPricesAndCredits(t *testing.T) {
	payments := &fakePayments{}
	svc, repo := newTestService(t, payments)

	// A custom ¥888 recharge against the credits_pack base SKU: the order
	// is priced at the custom amount, and the settle-time fulfilment
	// carries that amount so the ladder credits 8折 (floor(88800*5/4)).
	order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedCreditsPack100ID,
		Provider:  domain.ProviderWechatVMQ,
		Amount:    "888",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.Amount != "888.00" {
		t.Fatalf("order.Amount = %q, want 888.00", order.Amount)
	}
	if order.PayInfo == nil || order.PayInfo.PayAmount != "888.00" {
		t.Fatalf("pay_info = %#v, want pay_amount 888.00", order.PayInfo)
	}
	if _, err := svc.MarkPaid(context.Background(), order.OrderNo, "888.00"); err != nil {
		t.Fatalf("MarkPaid: %v", err)
	}
	fulfilled := repo.EventsOfType(events.EventOrderFulfilled)
	if len(fulfilled) != 1 {
		t.Fatalf("OrderFulfilled events = %d", len(fulfilled))
	}
	var payload events.OrderFulfilled
	if err := json.Unmarshal(fulfilled[0].Payload, &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.AmountRMB == nil || *payload.AmountRMB != "888.00" {
		t.Fatalf("amount_rmb = %#v, want 888.00 (credits derived server-side)", payload.AmountRMB)
	}
}

func TestCreateOrderRejectsTooSmallCustomAmount(t *testing.T) {
	svc, _ := newTestService(t, &fakePayments{})
	_, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedCreditsPack100ID,
		Provider:  domain.ProviderWechatVMQ,
		Amount:    "4.99",
	})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err = %v, want validation", err)
	}
}

func TestCreateOrderRejectsCustomAmountOnNailPack(t *testing.T) {
	svc, _ := newTestService(t, &fakePayments{})
	// Tamper guard: a custom amount on a non credits_pack product is
	// rejected (the ¥5000 nail pack price is fixed).
	_, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedNailPackID,
		Provider:  domain.ProviderWechatVMQ,
		Amount:    "10",
	})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err = %v, want validation", err)
	}
}

func TestCreateOrderNailPackTestPriceOverride(t *testing.T) {
	svc, _ := newTestService(t, &fakePayments{})
	// Test hook: charge the nail pack ¥5 for an end-to-end payment walkthrough.
	t.Setenv("ENV", "dev")
	t.Setenv("PAYMENT_TEST_NAILPACK_PRICE_RMB", "5.00")
	order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedNailPackID,
		Provider:  domain.ProviderWechatVMQ,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.Amount != "5.00" {
		t.Fatalf("order.Amount = %q, want 5.00 (test override)", order.Amount)
	}
	if order.PayInfo == nil || order.PayInfo.PayAmount != "5.00" {
		t.Fatalf("pay_info = %#v, want pay_amount 5.00", order.PayInfo)
	}
	// Grant is unaffected: the snapshot keeps the full ¥5000 nail pack product.
	if order.Snapshot.Price != "5000.00" {
		t.Fatalf("snapshot price = %q, want 5000.00 (grant unchanged)", order.Snapshot.Price)
	}
}

func TestCreateOrderNailPackTestPriceOverrideFailsClosedOutsideDev(t *testing.T) {
	for _, env := range []string{"prod", "", "production"} {
		t.Run("env="+env, func(t *testing.T) {
			svc, _ := newTestService(t, &fakePayments{})
			t.Setenv("ENV", env)
			t.Setenv("PAYMENT_TEST_NAILPACK_PRICE_RMB", "5.00")

			order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
				AccountID: "acct-1",
				ProductID: SeedNailPackID,
				Provider:  domain.ProviderWechatVMQ,
			})
			if err != nil {
				t.Fatalf("CreateOrder: %v", err)
			}
			if order.Amount != "5000.00" {
				t.Fatalf("order.Amount = %q, want 5000.00 outside dev", order.Amount)
			}
			if order.PayInfo == nil || order.PayInfo.PayAmount != "5000.00" {
				t.Fatalf("pay_info = %#v, want pay_amount 5000.00 outside dev", order.PayInfo)
			}
		})
	}
}

func TestCreateOrderNailPackRealPriceWhenOverrideUnset(t *testing.T) {
	svc, _ := newTestService(t, &fakePayments{})
	t.Setenv("PAYMENT_TEST_NAILPACK_PRICE_RMB", "") // explicit off
	order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedNailPackID,
		Provider:  domain.ProviderWechatVMQ,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.Amount != "5000.00" {
		t.Fatalf("order.Amount = %q, want 5000.00 (override unset)", order.Amount)
	}
}

func TestPreviewRechargeQuote(t *testing.T) {
	svc, _ := newTestService(t, &fakePayments{})
	q, err := svc.PreviewRecharge("600")
	if err != nil {
		t.Fatalf("PreviewRecharge: %v", err)
	}
	if q.Credits != 75_000 || q.DiscountLabel != "8折" || q.ForgeTimes != 150 {
		t.Fatalf("quote = %#v", q)
	}
}

func TestExpireOnlyFlipsPlacedOrders(t *testing.T) {
	svc, _ := newTestService(t, &fakePayments{})
	order, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1",
		ProductID: SeedCreditsPackID,
		Provider:  domain.ProviderWechatVMQ,
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	expired, err := svc.Expire(context.Background(), order.OrderNo)
	if err != nil || expired.Status != domain.OrderStatusExpired {
		t.Fatalf("expire = %#v err=%v", expired, err)
	}

	// A fulfilled order is never rolled back by a late expire.
	order2, _ := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1", ProductID: SeedCreditsPackID, Provider: domain.ProviderWechatVMQ,
	})
	if _, err := svc.MarkPaid(context.Background(), order2.OrderNo, ""); err != nil {
		t.Fatalf("MarkPaid: %v", err)
	}
	after, err := svc.Expire(context.Background(), order2.OrderNo)
	if err != nil || after.Status != domain.OrderStatusFulfilled {
		t.Fatalf("expire after fulfil = %#v err=%v", after, err)
	}
}

func TestSweepExpiredFlipsStalePlacedOrders(t *testing.T) {
	payments := &fakePayments{}
	repo := repository.NewMemory()
	if err := repo.SeedProducts(context.Background(), SeedCatalogue()); err != nil {
		t.Fatalf("SeedProducts: %v", err)
	}
	created := time.Date(2026, 6, 11, 8, 0, 0, 0, time.UTC)
	svc := New(repo, payments, nil, 35*time.Minute).WithClock(func() time.Time { return created })
	if _, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		AccountID: "acct-1", ProductID: SeedCreditsPackID, Provider: domain.ProviderWechatVMQ,
	}); err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}

	// Not yet past TTL: nothing swept.
	svc.WithClock(func() time.Time { return created.Add(10 * time.Minute) })
	if n, err := svc.SweepExpiredOnce(context.Background()); err != nil || n != 0 {
		t.Fatalf("early sweep = %d err=%v", n, err)
	}
	// Past TTL upper bound: swept.
	svc.WithClock(func() time.Time { return created.Add(36 * time.Minute) })
	if n, err := svc.SweepExpiredOnce(context.Background()); err != nil || n != 1 {
		t.Fatalf("sweep = %d err=%v", n, err)
	}
}
