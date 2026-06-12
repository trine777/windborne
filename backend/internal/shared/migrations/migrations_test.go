package migrations

import (
	"os"
	"testing"
)

func TestListPairsFindsAccountMigration(t *testing.T) {
	pairs, err := ListPairs(os.DirFS("../../.."), "migrations/account")
	if err != nil {
		t.Fatalf("ListPairs: %v", err)
	}
	if len(pairs) != 1 {
		t.Fatalf("pair count = %d, want 1", len(pairs))
	}
	if pairs[0].Version != "0001_account_wallet_core" {
		t.Fatalf("version = %q", pairs[0].Version)
	}
}
