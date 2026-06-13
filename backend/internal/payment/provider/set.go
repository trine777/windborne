package provider

import "context"

// Set composes the two real adapters behind the single Adapter port:
// order calls go to the CNY/wechat rail (official 微信支付 APIv3 or VMQ),
// invoice calls to the BTCPay rail.
type Set struct {
	VMQ    Adapter // CNY rail slot (WechatPay or VMQ adapter)
	BTCPay Adapter
}

func (s Set) CreateOrder(ctx context.Context, payID, price string) (CreateOrderResult, error) {
	return s.VMQ.CreateOrder(ctx, payID, price)
}

func (s Set) GetOrder(ctx context.Context, providerOrderID string) (OrderStatus, error) {
	return s.VMQ.GetOrder(ctx, providerOrderID)
}

func (s Set) CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (CreateInvoiceResult, error) {
	return s.BTCPay.CreateInvoice(ctx, req)
}

func (s Set) GetInvoice(ctx context.Context, invoiceID string) (InvoiceStatus, error) {
	return s.BTCPay.GetInvoice(ctx, invoiceID)
}

// NeedsCNYAmountLock forwards the CNY rail's amount-lock requirement from
// the wired adapter (VMQ vs official 微信支付). An adapter that does not
// implement CNYAmountLocker defaults to needing the lock — the historical
// CNY behaviour.
func (s Set) NeedsCNYAmountLock() bool {
	if r, ok := s.VMQ.(CNYAmountLocker); ok {
		return r.NeedsCNYAmountLock()
	}
	return true
}
