package nailforge

// Hybrid retrieval tests (forge_order_loop_spec §9): RRF fusion, the
// degrade-to-FTS contract, category pre-filtering and the ingest-side
// embedding hook (hash idempotency + chunking).

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/windborne/backend/internal/shared/embedclient"
)

func embedFixture(t *testing.T, fake *embedclient.Fake) *fixture {
	t.Helper()
	f := newFixture(t)
	f.svc.embedder = fake
	f.svc.embedModel = "test-model"
	return f
}

func fakeVec(t *testing.T, fake *embedclient.Fake, text string) []float32 {
	t.Helper()
	vecs, err := fake.Embed(context.Background(), []string{text})
	if err != nil {
		t.Fatalf("fake embed: %v", err)
	}
	return vecs[0]
}

func seedMaterial(t *testing.T, f *fixture, externalID, title, content string, vec []float32) Material {
	t.Helper()
	m, err := f.repo.UpsertMaterial(context.Background(), Material{
		ID: NewUUID(), Source: "seed", ExternalID: externalID, Title: title,
		Content: content, Category: MaterialCategoryGeneric, IPGrade: IPGradeCommercial,
		Tags: []string{},
	}, vec)
	if err != nil {
		t.Fatalf("seed %s: %v", externalID, err)
	}
	return m
}

// A document hit by both channels must outrank single-channel hits, and
// the degraded path must still return the FTS hits.
func TestHybridSearchRRFFusion(t *testing.T) {
	fake := &embedclient.Fake{Dim: 8}
	f := embedFixture(t, fake)
	query := "expense report rules"
	qvec := fakeVec(t, fake, query)

	both := seedMaterial(t, f, "both", "expense report caliber", "expense report rules for periods", qvec)
	ftsOnly := seedMaterial(t, f, "fts", "expense spreadsheet", "expense rules without vector", nil)
	vecOnly := seedMaterial(t, f, "vec", "unrelated title", "nothing keyword-matching here", qvec)

	hits, err := f.svc.SearchMaterials(context.Background(), query, "", 10)
	if err != nil {
		t.Fatalf("SearchMaterials: %v", err)
	}
	if len(hits) != 3 {
		t.Fatalf("hits = %d (%+v)", len(hits), hits)
	}
	if hits[0].ID != both.ID {
		t.Fatalf("both-channel doc must rank first, got %+v", hits)
	}
	found := map[string]bool{}
	for _, h := range hits {
		found[h.ID] = true
	}
	if !found[ftsOnly.ID] || !found[vecOnly.ID] {
		t.Fatalf("single-channel docs missing: %+v", hits)
	}
}

func TestHybridSearchDegradesToFTSOnEmbedError(t *testing.T) {
	fake := &embedclient.Fake{Dim: 8, Err: errors.New("connection refused")}
	f := embedFixture(t, fake)
	seedMaterial(t, f, "m1", "parser checklist", "declare inputs and steps", nil)

	hits, err := f.svc.SearchMaterials(context.Background(), "parser checklist", "", 5)
	if err != nil {
		t.Fatalf("degraded search must not error: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("FTS results must survive degradation: %+v", hits)
	}
	if len(fake.Calls) == 0 {
		t.Fatal("embedder must have been attempted")
	}
}

func TestHybridSearchNoEmbedderIsPureFTS(t *testing.T) {
	f := newFixture(t) // embedder nil
	seedMaterial(t, f, "m1", "parser checklist", "declare inputs and steps", nil)
	hits, err := f.svc.SearchMaterials(context.Background(), "parser checklist", "", 5)
	if err != nil || len(hits) != 1 {
		t.Fatalf("FTS-only search: hits=%+v err=%v", hits, err)
	}
}

func TestHybridSearchCategoryPreFilter(t *testing.T) {
	fake := &embedclient.Fake{Dim: 8}
	f := embedFixture(t, fake)
	query := "distillation rules"
	qvec := fakeVec(t, fake, query)

	m, err := f.repo.UpsertMaterial(context.Background(), Material{
		ID: NewUUID(), Source: "seed", ExternalID: "qs", Title: "distillation judgment",
		Content: "distillation rules", Category: MaterialCategoryQualitySource,
		IPGrade: IPGradeCommercial, Tags: []string{},
	}, qvec)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	seedMaterial(t, f, "gen", "distillation generic", "distillation rules generic", qvec)

	hits, err := f.svc.SearchMaterials(context.Background(), query, MaterialCategoryQualitySource, 10)
	if err != nil {
		t.Fatalf("SearchMaterials: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != m.ID {
		t.Fatalf("category pre-filter failed: %+v", hits)
	}

	if _, err := f.svc.SearchMaterials(context.Background(), query, "folklore", 10); err == nil {
		t.Fatal("category outside the closed set must be rejected")
	}
}

func TestHybridSearchVectorChannelHonorsIPBoundary(t *testing.T) {
	fake := &embedclient.Fake{Dim: 8}
	f := embedFixture(t, fake)
	query := "calibration notes"
	qvec := fakeVec(t, fake, query)

	if _, err := f.repo.UpsertMaterial(context.Background(), Material{
		ID: NewUUID(), Source: "seed", ExternalID: "internal", Title: "no keyword overlap",
		Content: "semantic only", Category: MaterialCategoryQualitySource,
		IPGrade: IPGradeInternalOnly, Tags: []string{},
	}, qvec); err != nil {
		t.Fatalf("seed internal: %v", err)
	}
	hits, err := f.svc.SearchMaterials(context.Background(), query, "", 10)
	if err != nil {
		t.Fatalf("SearchMaterials: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("internal_only ore leaked through the vector channel: %+v", hits)
	}
}

// ---- ingest hook (§9.5) ----

func TestIngestEmbedsAndIsHashIdempotent(t *testing.T) {
	fake := &embedclient.Fake{Dim: 8}
	f := embedFixture(t, fake)

	m, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "ops", ExternalID: "ore-1", Title: "title", Content: "short content",
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if f.repo.Embedding(m.ID) == nil {
		t.Fatal("embedding not stored at intake")
	}
	if m.EmbeddingModel != "test-model" || m.ContentHash == "" {
		t.Fatalf("bookkeeping missing: %+v", m)
	}
	callsAfterFirst := len(fake.Calls)

	// Same content: hash unchanged -> no recompute.
	if _, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "ops", ExternalID: "ore-1", Title: "title", Content: "short content",
	}); err != nil {
		t.Fatalf("idempotent upsert: %v", err)
	}
	if len(fake.Calls) != callsAfterFirst {
		t.Fatalf("unchanged content must not re-embed (calls %d -> %d)", callsAfterFirst, len(fake.Calls))
	}

	// Changed content: recompute.
	if _, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "ops", ExternalID: "ore-1", Title: "title", Content: "different content",
	}); err != nil {
		t.Fatalf("changed upsert: %v", err)
	}
	if len(fake.Calls) != callsAfterFirst+1 {
		t.Fatalf("changed content must re-embed (calls = %d)", len(fake.Calls))
	}
}

func TestIngestChunksLongContent(t *testing.T) {
	fake := &embedclient.Fake{Dim: 8}
	f := embedFixture(t, fake)

	para := strings.Repeat("long material body paragraph. ", 30) // ~900 runes
	content := strings.Join([]string{para, para, para, para}, "\n\n")
	m, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "ops", ExternalID: "long-1", Title: "long ore", Content: content,
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	chunks := f.repo.Chunks(m.ID)
	if len(chunks) < 2 {
		t.Fatalf("long ore must be chunked, got %d chunks", len(chunks))
	}
	for i, chunk := range chunks {
		if chunk.Idx != i || chunk.Embedding == nil || chunk.Content == "" {
			t.Fatalf("chunk[%d] malformed: %+v", i, chunk)
		}
		if n := len([]rune(chunk.Content)); n > chunkHardMax {
			t.Fatalf("chunk[%d] too large: %d runes", i, n)
		}
	}
}

func TestIngestDegradesWhenEmbedderDown(t *testing.T) {
	fake := &embedclient.Fake{Dim: 8, Err: errors.New("dial tcp: connection refused")}
	f := embedFixture(t, fake)

	m, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "ops", ExternalID: "ore-down", Title: "title", Content: "body",
	})
	if err != nil {
		t.Fatalf("intake must not fail when embedding is down: %v", err)
	}
	if f.repo.Embedding(m.ID) != nil {
		t.Fatal("no embedding must be stored on the degraded path")
	}
	// FTS still finds it.
	hits, err := f.svc.SearchMaterials(context.Background(), "title", "", 5)
	if err != nil || len(hits) != 1 {
		t.Fatalf("degraded ore must stay FTS-retrievable: %+v err=%v", hits, err)
	}
}

func TestChunkContentPolicy(t *testing.T) {
	if chunkContent("short") != nil {
		t.Fatal("short content must not chunk")
	}
	// One oversized paragraph is hard-split.
	huge := strings.Repeat("x", chunkHardMax*2+10)
	chunks := chunkContent(huge)
	if len(chunks) != 3 {
		t.Fatalf("hard split = %d chunks", len(chunks))
	}
	// Paragraphs pack up to the target.
	para := strings.Repeat("word ", 100) // ~500 runes
	packed := chunkContent(strings.Join([]string{para, para, para, para, para, para, para}, "\n\n"))
	if len(packed) < 2 {
		t.Fatalf("paragraph packing = %d chunks", len(packed))
	}
	for i, chunk := range packed {
		if n := len([]rune(chunk)); n > chunkHardMax {
			t.Fatalf("packed chunk[%d] = %d runes", i, n)
		}
	}
}

func TestRRFFuseOrderingAndScores(t *testing.T) {
	a := MaterialHit{ID: "a"}
	b := MaterialHit{ID: "b"}
	c := MaterialHit{ID: "c"}
	fused := rrfFuse([]MaterialHit{a, b}, []MaterialHit{b, c})
	if len(fused) != 3 || fused[0].ID != "b" {
		t.Fatalf("fused = %+v", fused)
	}
	wantB := 1.0/float64(rrfK+2) + 1.0/float64(rrfK+1)
	if diff := fused[0].Score - wantB; diff > 1e-12 || diff < -1e-12 {
		t.Fatalf("score b = %v want %v", fused[0].Score, wantB)
	}
}
