package mcp

import "testing"

// Reconciliation must catch a recharge whose granted credits don't match the
// authoritative discount ladder -- exactly the class balance==Σdelta misses.
func TestReconcileRecharges(t *testing.T) {
	orders := []map[string]any{
		{"order_no": "ORD-yuan5", "amount": "5.00"},
		{"order_no": "ORD-8zhe", "amount": "600.00"},
		{"order_no": "ORD-65zhe", "amount": "1000.00"},
		{"order_no": "ORD-bad", "amount": "600.00"},
	}
	ledger := []map[string]any{
		{"reason": "recharge", "ref_no": "ORD-yuan5", "delta": float64(500)},       // 原价 ✓ (500*1)
		{"reason": "recharge", "ref_no": "ORD-8zhe", "delta": float64(75000)},      // 8折 ✓ (60000*5/4)
		{"reason": "recharge", "ref_no": "ORD-65zhe", "delta": float64(153846)},    // 6.5折 ✓ (100000*20/13 floor)
		{"reason": "recharge", "ref_no": "ORD-bad", "delta": float64(60000)},       // ✗ should be 75000
		{"reason": "recharge", "ref_no": "manual-grant-x", "delta": float64(5000)}, // 手动授予,无订单
		{"reason": "forge_commit", "ref_no": "f1", "delta": float64(-500)},         // 非充值,忽略
	}
	rec, man, mm := reconcileRecharges(ledger, orders)
	if rec != 3 {
		t.Fatalf("reconciled=%d, want 3", rec)
	}
	if man != 1 {
		t.Fatalf("manual=%d, want 1", man)
	}
	if len(mm) != 1 {
		t.Fatalf("mismatches=%d, want 1: %v", len(mm), mm)
	}
	if mm[0]["ref_no"] != "ORD-bad" {
		t.Fatalf("wrong mismatch ref: %v", mm[0])
	}
	if mm[0]["expected_by_ladder"].(int64) != 75000 || mm[0]["granted"].(int64) != 60000 {
		t.Fatalf("mismatch detail wrong: %v", mm[0])
	}
}
