package provider

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Mock is the in-memory provider used by unit tests and dev environments
// without configured provider secrets. It mirrors VMQ/BTCPay semantics
// closely enough for the intent chain: CNY orders echo the price as
// reallyPrice, invoices honour ExpirationMinutes.
type Mock struct {
	mu  sync.Mutex
	Now func() time.Time

	// CreateOrderErr / CreateInvoiceErr force the P5 failure path.
	CreateOrderErr   error
	CreateInvoiceErr error

	// NoCNYAmountLock simulates the official 微信支付 Native rail, which
	// skips the CNY amount lock (out_trade_no disambiguates orders). The
	// zero value keeps the V免签-like behaviour (lock held).
	NoCNYAmountLock bool

	seq      int
	orders   map[string]*OrderStatus     // by providerOrderID
	invoices map[string]*InvoiceStatus   // by invoiceID
}

func NewMock() *Mock {
	return &Mock{
		Now:      time.Now,
		orders:   make(map[string]*OrderStatus),
		invoices: make(map[string]*InvoiceStatus),
	}
}

func (m *Mock) CreateOrder(_ context.Context, payID, price string) (CreateOrderResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.CreateOrderErr != nil {
		return CreateOrderResult{}, m.CreateOrderErr
	}
	m.seq++
	orderID := fmt.Sprintf("mock-vmq-%d", m.seq)
	m.orders[orderID] = &OrderStatus{State: 0, ReallyPrice: price}
	return CreateOrderResult{
		ProviderOrderID: orderID,
		ReallyPrice:     price,
		PayURL:          "wxp://mock/" + payID,
		IsAuto:          0,
		ExpiresAt:       m.Now().UTC().Add(5 * time.Minute),
	}, nil
}

func (m *Mock) NeedsCNYAmountLock() bool { return !m.NoCNYAmountLock }

func (m *Mock) GetOrder(_ context.Context, providerOrderID string) (OrderStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	order, ok := m.orders[providerOrderID]
	if !ok {
		return OrderStatus{}, &Error{Msg: "云端订单编号不存在"}
	}
	return *order, nil
}

func (m *Mock) CreateInvoice(_ context.Context, req CreateInvoiceRequest) (CreateInvoiceResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.CreateInvoiceErr != nil {
		return CreateInvoiceResult{}, m.CreateInvoiceErr
	}
	m.seq++
	invoiceID := fmt.Sprintf("mock-inv-%d", m.seq)
	m.invoices[invoiceID] = &InvoiceStatus{Status: "New", AdditionalStatus: "None"}
	minutes := req.ExpirationMinutes
	if minutes <= 0 {
		minutes = 30
	}
	return CreateInvoiceResult{
		InvoiceID:    invoiceID,
		CheckoutLink: "https://btcpay.mock/i/" + invoiceID,
		ExpiresAt:    m.Now().UTC().Add(time.Duration(minutes) * time.Minute),
	}, nil
}

func (m *Mock) GetInvoice(_ context.Context, invoiceID string) (InvoiceStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	invoice, ok := m.invoices[invoiceID]
	if !ok {
		return InvoiceStatus{}, &Error{Msg: "invoice not found"}
	}
	return *invoice, nil
}

// --- test/dev helpers ---

// MarkOrderPaid simulates the user paying a VMQ order (state 2 =
// paid but notify failed, the poller's main prey).
func (m *Mock) MarkOrderPaid(providerOrderID, reallyPrice string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if order, ok := m.orders[providerOrderID]; ok {
		order.State = 2
		if reallyPrice != "" {
			order.ReallyPrice = reallyPrice
		}
	}
}

// SetOrderState forces a VMQ order state (-1 expired etc.).
func (m *Mock) SetOrderState(providerOrderID string, state int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if order, ok := m.orders[providerOrderID]; ok {
		order.State = state
	}
}

// SetInvoice forces a BTCPay invoice status snapshot.
func (m *Mock) SetInvoice(invoiceID, status, additionalStatus, paidAmount string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.invoices[invoiceID] = &InvoiceStatus{Status: status, AdditionalStatus: additionalStatus, PaidAmount: paidAmount}
}
