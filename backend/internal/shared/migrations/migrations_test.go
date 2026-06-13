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
	if len(pairs) != 2 {
		t.Fatalf("pair count = %d, want 2", len(pairs))
	}
	if pairs[0].Version != "0001_account_wallet_core" {
		t.Fatalf("version[0] = %q", pairs[0].Version)
	}
	if pairs[1].Version != "0002_email_verification" {
		t.Fatalf("version[1] = %q", pairs[1].Version)
	}
}
