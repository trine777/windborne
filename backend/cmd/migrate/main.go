// Command migrate is the manual migration tool behind `make migrate-<svc>`
// (ops_and_deploy §0.1 step 4). Startup migrations run automatically in
// each service; this exists only for human-driven rollback/inspection.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/windborne/backend/internal/shared/migraterunner"
)

var dirs = map[string]string{
	"account":      "account",
	"commerce":     "commerce",
	"payment":      "payment",
	"entitlement":  "entitlement",
	"nailforge":    "forge",
	"forge":        "forge",
	"forge-worker": "forge-worker",
	"admin":        "admin",
}

func main() {
	service := flag.String("service", "", "service name (account|commerce|payment|entitlement|nailforge|forge-worker)")
	direction := flag.String("direction", "up", "up|down")
	steps := flag.Int("steps", 0, "limit to N steps (0 = all)")
	dsn := flag.String("dsn", os.Getenv("DATABASE_URL"), "database URL (default $DATABASE_URL)")
	flag.Parse()

	dir, ok := dirs[*service]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown service %q\n", *service)
		os.Exit(2)
	}
	if *dsn == "" {
		fmt.Fprintln(os.Stderr, "missing --dsn / DATABASE_URL")
		os.Exit(2)
	}

	var err error
	switch {
	case *steps > 0 && *direction == "down":
		err = migraterunner.Steps(*dsn, dir, -*steps)
	case *steps > 0:
		err = migraterunner.Steps(*dsn, dir, *steps)
	case *direction == "down":
		err = migraterunner.Down(*dsn, dir)
	default:
		err = migraterunner.Up(*dsn, dir)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("migrate %s %s ok\n", *direction, dir)
}
