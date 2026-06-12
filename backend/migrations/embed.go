package migrations

import "embed"

// FS embeds per-service SQL migrations into service binaries.
//
//go:embed account/*.sql commerce/*.sql payment/*.sql entitlement/*.sql forge/*.sql admin/*.sql
var FS embed.FS

func Dir(service string) string {
	return service
}
