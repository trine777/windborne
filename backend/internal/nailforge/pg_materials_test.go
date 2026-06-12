package nailforge

// Postgres integration tests for the hybrid materials surface
// (forge_order_loop_spec §9): guarded by TEST_FORGE_DB_URL like the other
// pg_repository tests. The target database must have the pgvector
// extension available (use the pgvector/pgvector:pg17 image).

import (
	"context"
	"testing"
	"time"
)

func cleanMaterials(t *testing.T, repo *PGRepository) {
	t.Helper()
	// Chunk rows first (FK), then everything (seeds included are re-added
	// by migrations only on fresh DBs; tests must not rely on them).
	if _, err := repo.pool.Exec(context.Background(),
		`DELETE FROM materials WHERE parent_id IS NOT NULL`); err != nil {
		t.Fatalf("clean chunks: %v", err)
	}
	if _, err := repo.pool.Exec(context.Background(), `DELETE FROM materials`); err != nil {
		t.Fatalf("clean materials: %v", err)
	}
}

func unitVec(dim, hot int) []float32 {
	v := make([]float32, dim)
	v[hot%dim] = 1
	return v
}

func TestPGMaterialsHybridSurface(t *testing.T) {
	repo := newIntegrationRepo(t)
	cleanMaterials(t, repo)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	mk := func(externalID, title, content, category, grade string, vec []float32) Material {
		t.Helper()
		m, err := repo.UpsertMaterial(ctx, Material{
			ID: NewUUID(), Source: "it", ExternalID: externalID, Title: title,
			Content: content, Tags: []string{}, Category: category, IPGrade: grade,
			CreatedAt: now, ContentHash: ContentHash(title, "", content),
			EmbeddingModel: "it-model",
		}, vec)
		if err != nil {
			t.Fatalf("upsert %s: %v", externalID, err)
		}
		return m
	}

	qvec := unitVec(1024, 7)
	semantic := mk("sem", "no keyword overlap", "totally different words", MaterialCategoryQualitySource, IPGradeCommercial, qvec)
	keyword := mk("kw", "checklist ore", "checklist content for retrieval", MaterialCategoryGeneric, IPGradeCommercial, nil)
	internal := mk("int", "internal semantics", "hidden", MaterialCategoryQualitySource, IPGradeInternalOnly, qvec)

	// FTS channel: keyword doc only, parent rows only.
	ftsHits, err := repo.SearchMaterialsFTS(ctx, "checklist", "", 10)
	if err != nil || len(ftsHits) != 1 || ftsHits[0].ID != keyword.ID {
		t.Fatalf("fts hits = %+v err=%v", ftsHits, err)
	}

	// Vector channel: semantic doc found, internal_only filtered.
	vecHits, err := repo.SearchMaterialsVector(ctx, qvec, "", 10)
	if err != nil {
		t.Fatalf("vector search: %v", err)
	}
	if len(vecHits) != 1 || vecHits[0].ID != semantic.ID {
		t.Fatalf("vector hits = %+v", vecHits)
	}
	if vecHits[0].Score < 0.99 {
		t.Fatalf("identical vector must score ~1, got %v", vecHits[0].Score)
	}
	_ = internal

	// Category pre-filter inside the vector channel.
	vecHits, err = repo.SearchMaterialsVector(ctx, qvec, MaterialCategoryGeneric, 10)
	if err != nil || len(vecHits) != 0 {
		t.Fatalf("category-filtered vector hits = %+v err=%v", vecHits, err)
	}

	// MaterialMeta + nil-embedding upsert preserves the stored vector.
	id, hash, err := repo.MaterialMeta(ctx, "it", "sem")
	if err != nil || id != semantic.ID || hash != semantic.ContentHash {
		t.Fatalf("meta = %s/%s err=%v", id, hash, err)
	}
	if _, err := repo.UpsertMaterial(ctx, semantic, nil); err != nil {
		t.Fatalf("nil-embedding upsert: %v", err)
	}
	vecHits, err = repo.SearchMaterialsVector(ctx, qvec, "", 10)
	if err != nil || len(vecHits) != 1 {
		t.Fatalf("embedding lost after nil upsert: %+v err=%v", vecHits, err)
	}
}

func TestPGMaterialChunksFoldToParent(t *testing.T) {
	repo := newIntegrationRepo(t)
	cleanMaterials(t, repo)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	parent := Material{
		ID: NewUUID(), Source: "it", ExternalID: "long", Title: "long ore",
		Content: "parent body", Tags: []string{}, Category: MaterialCategoryQualitySource,
		IPGrade: IPGradeCommercial, CreatedAt: now, EmbeddingModel: "it-model",
		ContentHash: "h1",
	}
	if _, err := repo.UpsertMaterial(ctx, parent, unitVec(1024, 1)); err != nil {
		t.Fatalf("parent upsert: %v", err)
	}
	chunkVec := unitVec(1024, 9)
	if err := repo.ReplaceMaterialChunks(ctx, parent, []MaterialChunk{
		{Idx: 0, Content: "chunk zero", Embedding: unitVec(1024, 5)},
		{Idx: 1, Content: "chunk one", Embedding: chunkVec},
	}); err != nil {
		t.Fatalf("replace chunks: %v", err)
	}

	// A chunk-vector query folds back to the parent row.
	hits, err := repo.SearchMaterialsVector(ctx, chunkVec, "", 10)
	if err != nil {
		t.Fatalf("vector search: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != parent.ID || hits[0].Title != "long ore" {
		t.Fatalf("chunk hit must fold to parent: %+v", hits)
	}

	// Chunk rows stay invisible to FTS and the ops list.
	ftsHits, err := repo.SearchMaterialsFTS(ctx, "chunk", "", 10)
	if err != nil || len(ftsHits) != 0 {
		t.Fatalf("chunks leaked into FTS: %+v err=%v", ftsHits, err)
	}
	list, err := repo.ListMaterials(ctx, nil, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("chunks leaked into ops list: %d err=%v", len(list), err)
	}

	// Replace rewrites the set.
	if err := repo.ReplaceMaterialChunks(ctx, parent, []MaterialChunk{
		{Idx: 0, Content: "chunk new", Embedding: unitVec(1024, 3)},
	}); err != nil {
		t.Fatalf("re-replace chunks: %v", err)
	}
	var n int
	if err := repo.pool.QueryRow(ctx,
		`SELECT count(*) FROM materials WHERE parent_id = $1`, parent.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("chunk rows = %d err=%v", n, err)
	}
}
