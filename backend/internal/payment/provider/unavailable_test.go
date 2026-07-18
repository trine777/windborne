package provider

import (
	"context"
	"testing"
)

func TestUnavailableNeverProvisionsInvoice(t *testing.T) {
	adapter := NewUnavailable("btcpay rail disabled")
	result, err := adapter.CreateInvoice(context.Background(), CreateInvoiceRequest{OrderNo: "ORD-OFF"})
	if err == nil {
		t.Fatal("CreateInvoice returned nil error for a disabled rail")
	}
	if result.InvoiceID != "" || result.CheckoutLink != "" {
		t.Fatalf("CreateInvoice returned payable data for a disabled rail: %+v", result)
	}
}
