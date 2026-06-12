-- Hybrid retrieval L1 (forge_order_loop_spec §9.2): pgvector semantic
-- channel. The vector extension is created by deploy/postgres/init.sh as
-- superuser (pgvector is NOT a trusted extension); the IF NOT EXISTS here
-- is the dryrun/dev fallback where the migration role is itself superuser,
-- and a harmless no-op in prod where init.sh already created it.
CREATE EXTENSION IF NOT EXISTS vector;

-- embedding dimension is pinned to BGE-M3 dense (1024); switching models
-- with a different dimension requires a new migration rebuilding the index.
-- parent_id IS NULL = parent ore row; non-NULL = chunk row of a long ore
-- (external_id carries a "#<idx>" suffix to keep the UNIQUE constraint).
ALTER TABLE materials
  ADD COLUMN embedding vector(1024),
  ADD COLUMN embedding_model text NOT NULL DEFAULT '',
  ADD COLUMN content_hash text NOT NULL DEFAULT '',
  ADD COLUMN parent_id uuid REFERENCES materials(id) ON DELETE CASCADE,
  ADD COLUMN chunk_idx int NOT NULL DEFAULT 0;

CREATE INDEX ix_materials_embedding ON materials USING hnsw (embedding vector_cosine_ops);
CREATE INDEX ix_materials_parent ON materials (parent_id) WHERE parent_id IS NOT NULL;
