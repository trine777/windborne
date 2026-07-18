package provider

import "context"

// Unavailable is a production-safe dormant rail. Unlike Mock it never
// provisions a payable order, so a disabled provider cannot accept funds.
type Unavailable struct {
	reason string
}

func NewUnavailable(reason string) *Unavailable {
	return &Unavailable{reason: reason}
}

func (u *Unavailable) err() error {
	reason := u.reason
	if reason == "" {
		reason = "rail disabled"
	}
	return &Error{Msg: reason}
}

func (u *Unavailable) CreateOrder(context.Context, string, string) (CreateOrderResult, error) {
	return CreateOrderResult{}, u.err()
}

func (u *Unavailable) GetOrder(context.Context, string) (OrderStatus, error) {
	return OrderStatus{}, u.err()
}

func (u *Unavailable) CreateInvoice(context.Context, CreateInvoiceRequest) (CreateInvoiceResult, error) {
	return CreateInvoiceResult{}, u.err()
}

func (u *Unavailable) GetInvoice(context.Context, string) (InvoiceStatus, error) {
	return InvoiceStatus{}, u.err()
}
