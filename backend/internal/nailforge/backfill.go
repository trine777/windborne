package nailforge

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/shared/embedclient"
)

// BackfillStats summarizes one BackfillEmbeddings run.
type BackfillStats struct {
	Parents int64 // parents embedded + written
	Chunks  int64 // chunk rows written
	Failed  int64 // parents skipped after embed/write failure (picked up by a later run)
}

// backfillEmbedTimeout bounds one embed call (parent + up to maxChunks
// chunks). The batch backfill path tolerates a slower remote embedder
// than the ingest hook's 60s (dev-machine over an SSH tunnel); the
// embedclient itself retries 3x with backoff inside this window.
const backfillEmbedTimeout = 5 * time.Minute

// BackfillEmbeddings walks parent ore rows with a NULL embedding and
// computes parent vector + chunk rows using the exact ingest-side
// pipeline (embedMaterial semantics: same parentText assembly, same
// chunkContent boundaries, same maxChunks cap).
//
// Deliberately NOT run through nailforge-control: the 47k-row bulk
// embedding load must never compete with the production stack
// (capacity_assessment discipline: batch embedding stays off the prod
// host; this pairs with a dev-machine embedder via
// scripts/embed_backfill_server.py and an SSH reverse tunnel).
//
// Crash-safety contract (robustness review 2026-06-12):
//   - per-parent atomic write: parent UPDATE + chunk rows land in ONE
//     transaction -- a kill at any instant leaves either a fully
//     backfilled parent or an untouched (still NULL) one, never a parent
//     vector without its chunks;
//   - idempotent + resumable: only `embedding IS NULL` parents are
//     selected, so an interrupted run (process kill, tunnel drop, dev
//     machine sleep) resumes where it left off with no duplicates;
//   - failures (embed exhausted retries / write error) are logged to the
//     skip list, the keyset cursor advances, the run never wedges;
//   - concurrency is a knob (default 1) so the dev-machine embedder is
//     never driven past its calibrated capacity.
func BackfillEmbeddings(ctx context.Context, pool *pgxpool.Pool, embedder embedclient.Client,
	model string, batch, limit, concurrency int, logf func(string, ...any)) (BackfillStats, error) {

	if logf == nil {
		logf = func(string, ...any) {}
	}
	if concurrency < 1 {
		concurrency = 1
	}
	var stats BackfillStats
	// Keyset cursor over uuid PKs; the zero uuid sorts before any v4 id.
	cursor := "00000000-0000-0000-0000-000000000000"
	start := time.Now()
	var logged int64

	for {
		done := stats.Parents + stats.Failed
		if limit > 0 && done >= int64(limit) {
			break
		}
		fetch := batch
		if limit > 0 && int64(limit)-done < int64(fetch) {
			fetch = int(int64(limit) - done)
		}
		parents, err := selectNullParents(ctx, pool, cursor, fetch)
		if err != nil {
			return stats, err
		}
		if len(parents) == 0 {
			break
		}
		cursor = parents[len(parents)-1].ID

		// Worker pool over this batch; each parent is one embed call +
		// one atomic tx, so workers never share partial state.
		sem := make(chan struct{}, concurrency)
		var wg sync.WaitGroup
		for _, m := range parents {
			wg.Add(1)
			sem <- struct{}{}
			go func(m Material) {
				defer wg.Done()
				defer func() { <-sem }()
				n, err := backfillOne(ctx, pool, embedder, model, m)
				if err != nil {
					atomic.AddInt64(&stats.Failed, 1)
					logf("SKIP %s (%s/%s): %v", m.ID, m.Source, m.ExternalID, err)
					return
				}
				p := atomic.AddInt64(&stats.Parents, 1)
				atomic.AddInt64(&stats.Chunks, int64(n))
				if p/1000 > atomic.LoadInt64(&logged) {
					atomic.StoreInt64(&logged, p/1000)
					elapsed := time.Since(start)
					logf("progress: parents=%d chunks=%d failed=%d elapsed=%s rate=%.1f/min",
						p, atomic.LoadInt64(&stats.Chunks), atomic.LoadInt64(&stats.Failed),
						elapsed.Round(time.Second), float64(p)/elapsed.Minutes())
				}
			}(m)
		}
		wg.Wait()
		if ctx.Err() != nil {
			return stats, ctx.Err()
		}
	}
	return stats, nil
}

func selectNullParents(ctx context.Context, pool *pgxpool.Pool, cursor string, limit int) ([]Material, error) {
	rows, err := pool.Query(ctx,
		`SELECT id, source, external_id, title, description, content, category, ip_grade,
		        created_at, review_status, origin
		   FROM materials
		  WHERE parent_id IS NULL AND embedding IS NULL AND id > $1::uuid
		  ORDER BY id
		  LIMIT $2`, cursor, limit)
	if err != nil {
		return nil, fmt.Errorf("select batch: %w", err)
	}
	defer rows.Close()
	var parents []Material
	for rows.Next() {
		var m Material
		if err := rows.Scan(&m.ID, &m.Source, &m.ExternalID, &m.Title, &m.Description,
			&m.Content, &m.Category, &m.IPGrade, &m.CreatedAt, &m.ReviewStatus, &m.Origin); err != nil {
			return nil, fmt.Errorf("scan batch: %w", err)
		}
		parents = append(parents, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("batch rows: %w", err)
	}
	return parents, nil
}

// backfillOne mirrors Service.embedMaterial for a single parent, then
// writes parent vector + chunk rows in one transaction (the SQL mirrors
// UpsertMaterial's embedding columns and ReplaceMaterialChunks' row
// shape; a separate-tx write like the intake path would leave a parent
// vector without chunks if killed in between -- unacceptable for a bulk
// run that is expected to be killed and resumed).
func backfillOne(ctx context.Context, pool *pgxpool.Pool,
	embedder embedclient.Client, model string, m Material) (int, error) {

	parentText := m.Title + "\n" + m.Description + "\n" + capRunes(m.Content, parentEmbedContentCap)
	chunkTexts := chunkContent(m.Content)
	if len(chunkTexts) > maxChunks {
		chunkTexts = chunkTexts[:maxChunks]
	}
	texts := append([]string{parentText}, chunkTexts...)

	embedCtx, cancel := context.WithTimeout(ctx, backfillEmbedTimeout)
	defer cancel()
	vecs, err := embedder.Embed(embedCtx, texts)
	if err != nil {
		return 0, err
	}
	if len(vecs) != len(texts) {
		return 0, fmt.Errorf("embed returned %d vectors for %d texts", len(vecs), len(texts))
	}

	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE materials SET embedding = $1::vector, embedding_model = $2 WHERE id = $3`,
			vectorLiteral(vecs[0]), model, m.ID); err != nil {
			return fmt.Errorf("update parent: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM materials WHERE parent_id = $1`, m.ID); err != nil {
			return fmt.Errorf("delete stale chunks: %w", err)
		}
		for i, text := range chunkTexts {
			vec := vectorLiteral(vecs[i+1])
			if _, err := tx.Exec(ctx,
				`INSERT INTO materials (id, source, external_id, title, description, content, tags,
				                        category, ip_grade, created_at, parent_id, chunk_idx,
				                        embedding, embedding_model, content_hash,
				                        review_status, origin)
				 VALUES ($1,$2,$3,$4,'',$5,'{}',$6,$7,$8,$9,$10,$11::vector,$12,'',$13,$14)`,
				NewUUID(), m.Source, fmt.Sprintf("%s#%d", m.ExternalID, i),
				fmt.Sprintf("%s (part %d)", m.Title, i+1), text,
				m.Category, m.IPGrade, m.CreatedAt, m.ID, i,
				&vec, model,
				defaultString(m.ReviewStatus, ReviewApproved),
				defaultString(m.Origin, OriginHuman)); err != nil {
				return fmt.Errorf("insert chunk %d: %w", i, err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(chunkTexts), nil
}
