// materials-import batch-loads the local raw-materials yard
// (data/materials/, git-ignored) into the windborne materials table via
// POST /internal/ops/materials, driven by the committed manifest
// (docs/ops/materials_import_manifest.yaml). See the manifest .md for the
// IP grading rules and operational forms (test vs production stack).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/windborne/backend/internal/materialsimport"
)

func main() {
	var (
		dir         = flag.String("dir", "../data/materials", "local materials directory (populated by scripts/materials_sync.sh)")
		manifest    = flag.String("manifest", "../docs/ops/materials_import_manifest.yaml", "machine-readable import manifest")
		endpoint    = flag.String("endpoint", "", "nailforge-control base URL, e.g. http://nailforge-control:8085")
		token       = flag.String("token", os.Getenv("INTERNAL_TOKEN"), "internal token for /internal/** (default $INTERNAL_TOKEN)")
		dryRun      = flag.Bool("dry-run", false, "walk and summarize without sending any request")
		concurrency = flag.Int("concurrency", 8, "parallel intake workers")
		limit       = flag.Int("limit", 0, "cap entries per group (0 = no cap; smoke runs)")
	)
	flag.Parse()

	m, err := materialsimport.LoadManifest(*manifest)
	if err != nil {
		log.Fatalf("manifest: %v", err)
	}

	if *dryRun {
		var total, chars int64
		for _, g := range m.Groups {
			stats, err := materialsimport.StreamGroup(*dir, g, *limit, nil)
			if err != nil {
				log.Fatalf("group %s: %v", g.Name, err)
			}
			printStats(stats, g)
			total += int64(stats.Entries)
			chars += stats.Chars
		}
		fmt.Printf("\nDRY RUN TOTAL: %d entries, %d content chars, no request sent\n", total, chars)
		return
	}

	if *endpoint == "" || *token == "" {
		log.Fatal("--endpoint and --token (or $INTERNAL_TOKEN) are required unless --dry-run")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	imp := &materialsimport.Importer{
		Endpoint:    strings.TrimRight(*endpoint, "/"),
		Token:       *token,
		Concurrency: *concurrency,
		Logf:        log.Printf,
	}

	exitCode := 0
	for _, g := range m.Groups {
		entries := make(chan materialsimport.Entry, *concurrency*2)
		var streamErr error
		go func() {
			defer close(entries)
			_, streamErr = materialsimport.StreamGroup(*dir, g, *limit, func(e materialsimport.Entry) error {
				select {
				case entries <- e:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			})
		}()
		res, err := imp.Run(ctx, entries)
		if err != nil {
			log.Fatalf("group %s: %v", g.Name, err)
		}
		if streamErr != nil && ctx.Err() == nil {
			log.Fatalf("group %s walk: %v", g.Name, streamErr)
		}
		log.Printf("group %s: upserted=%d failed=%d", g.Name, res.Upserted, res.Failed)
		for _, msg := range res.Errors {
			log.Printf("  fail: %s", msg)
		}
		if res.Failed > 0 {
			exitCode = 1
		}
	}
	os.Exit(exitCode)
}

func printStats(stats materialsimport.GroupStats, g materialsimport.Group) {
	fmt.Printf("group %-20s kind=%-8s entries=%-6d chars=%-11d missing_meta=%d\n",
		stats.Group, g.Kind, stats.Entries, stats.Chars, stats.MissingMeta)
	for _, s := range stats.Samples {
		fmt.Printf("  sample: source=%s external_id=%s category=%s ip_grade=%s title=%q\n",
			s.Source, s.ExternalID, s.Category, s.IPGrade, s.Title)
	}
}
