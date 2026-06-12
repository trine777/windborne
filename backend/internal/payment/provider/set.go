package provider

import "context"

// Set composes the two real adapters behind the single Adapter port:
// order calls go to the VMQ rail, invoice calls to the BTCPay rail.
type Set struct {
	VMQ    Adapter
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
