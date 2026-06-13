// embed-backfill fills NULL material embeddings in bulk, reusing the
// ingest-side chunking pipeline (nailforge.BackfillEmbeddings) against an
// external embedding endpoint (TEI-compatible POST /embed).
//
// Operational contract (capacity_assessment: bulk embedding never runs on
// the prod host's CPU): pair with a dev-machine embedder, e.g.
//
//	dev :  python3 scripts/embed_backfill_server.py            # 127.0.0.1:8089
//	dev :  ssh -N -R 8089:127.0.0.1:8089 ops@<prod>            # reverse tunnel
//	prod:  ./embed-backfill --dsn "$FORGE_DB_DSN" --embed-url http://127.0.0.1:8089
//
// Idempotent (only embedding IS NULL parents); resumable; --calibrate N
// runs N parents and reports throughput without continuing.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/nailforge"
	"github.com/windborne/backend/internal/shared/embedclient"
)

func main() {
	var (
		dsn       = flag.String("dsn", os.Getenv("FORGE_DB_DSN"), "forge_db DSN (default $FORGE_DB_DSN)")
		embedURL  = flag.String("embed-url", "http://127.0.0.1:8089", "TEI-compatible embedding endpoint")
		model     = flag.String("model", "BAAI/bge-m3", "embedding_model recorded on backfilled rows")
		dim       = flag.Int("dim", 1024, "expected vector dimension (must match vector(N) column)")
		batch       = flag.Int("batch", 200, "parents fetched per keyset round")
		calibrate   = flag.Int("calibrate", 0, "embed N parents, report throughput, exit (0 = full run)")
		concurrency = flag.Int("concurrency", 1, "parallel parents in flight (keep at/below the dev embedder's calibrated capacity)")
	)
	flag.Parse()
	if *dsn == "" {
		log.Fatal("--dsn or $FORGE_DB_DSN required")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	var pending int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM materials WHERE parent_id IS NULL AND embedding IS NULL`).Scan(&pending); err != nil {
		log.Fatalf("count pending: %v", err)
	}
	log.Printf("pending parents (embedding IS NULL): %d", pending)

	embedder := embedclient.NewHTTP(*embedURL, *model, *dim)
	start := time.Now()
	stats, err := nailforge.BackfillEmbeddings(ctx, pool, embedder, *model, *batch, *calibrate, *concurrency, log.Printf)
	elapsed := time.Since(start)
	if err != nil {
		log.Fatalf("backfill aborted after parents=%d chunks=%d failed=%d: %v",
			stats.Parents, stats.Chunks, stats.Failed, err)
	}

	rate := float64(stats.Parents) / elapsed.Minutes()
	log.Printf("done: parents=%d chunks=%d failed=%d elapsed=%s rate=%.1f parents/min",
		stats.Parents, stats.Chunks, stats.Failed, elapsed.Round(time.Second), rate)
	if *calibrate > 0 && stats.Parents > 0 {
		remaining := int64(pending) - stats.Parents
		eta := time.Duration(float64(remaining)/rate) * time.Minute
		fmt.Printf("CALIBRATION rate=%.1f parents/min remaining=%d eta=%s\n",
			rate, remaining, eta.Round(time.Minute))
	}

	var left, chunksTotal int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM materials WHERE parent_id IS NULL AND embedding IS NULL`).Scan(&left)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM materials WHERE parent_id IS NOT NULL`).Scan(&chunksTotal)
	log.Printf("verify: parents still NULL=%d, chunk rows total=%d", left, chunksTotal)
}
