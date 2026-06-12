package domain

import (
	"encoding/json"
	"testing"
)

func TestOrderJSONDoesNotExposeAccountID(t *testing.T) {
	order := Order{
		OrderNo:   "ORD-1",
		AccountID: "acct-1",
		Status:    OrderStatusPlaced,
		Amount:    "5.00",
		Currency:  "CNY",
	}
	body, err := json.Marshal(order)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(body) == "" {
		t.Fatal("empty body")
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if _, ok := decoded["account_id"]; ok {
		t.Fatalf("account_id leaked in JSON: %s", string(body))
	}
	if decoded["status"] != OrderStatusPlaced {
		t.Fatalf("status = %v, want %s", decoded["status"], OrderStatusPlaced)
	}
}
