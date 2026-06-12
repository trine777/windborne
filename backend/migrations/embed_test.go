package migrations

import (
	"io/fs"
	"strings"
	"testing"

	sharedmigrations "github.com/windborne/backend/internal/shared/migrations"
)

func TestEmbeddedMigrationsArePaired(t *testing.T) {
	for _, service := range []string{"account", "commerce", "payment", "entitlement", "forge", "admin"} {
		t.Run(service, func(t *testing.T) {
			pairs, err := sharedmigrations.ListPairs(FS, Dir(service))
			if err != nil {
				t.Fatalf("ListPairs: %v", err)
			}
			if len(pairs) == 0 {
				t.Fatal("no migrations embedded")
			}
		})
	}
}

func TestCoreMigrationsContainWireTables(t *testing.T) {
	tests := map[string][]string{
		"account":     {"CREATE TABLE outbox", "CREATE TABLE dead_events"},
		"commerce":    {"CREATE TABLE outbox", "CREATE TABLE dead_events"},
		"entitlement": {"CREATE TABLE outbox", "CREATE TABLE dead_events"},
		"forge":       {"CREATE TABLE outbox", "CREATE TABLE dead_events"},
		"payment":     {"CREATE TABLE outbox", "CREATE TABLE payment_intents"},
	}
	for serviceName, needles := range tests {
		t.Run(serviceName, func(t *testing.T) {
			body := readFirstUp(t, serviceName)
			for _, needle := range needles {
				if !strings.Contains(body, needle) {
					t.Fatalf("%s migration missing %q", serviceName, needle)
				}
			}
		})
	}
}

func readFirstUp(t *testing.T, serviceName string) string {
	t.Helper()
	pairs, err := sharedmigrations.ListPairs(FS, Dir(serviceName))
	if err != nil {
		t.Fatalf("ListPairs: %v", err)
	}
	body, err := fs.ReadFile(FS, pairs[0].Up.Path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	return string(body)
}
