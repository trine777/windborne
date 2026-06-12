-- Chunk rows only exist with the columns this migration added.
DELETE FROM materials WHERE parent_id IS NOT NULL;

DROP INDEX IF EXISTS ix_materials_parent;
DROP INDEX IF EXISTS ix_materials_embedding;

ALTER TABLE materials
  DROP COLUMN chunk_idx,
  DROP COLUMN parent_id,
  DROP COLUMN content_hash,
  DROP COLUMN embedding_model,
  DROP COLUMN embedding;

-- The vector extension is deliberately NOT dropped: it is owned by the
-- superuser (created in init.sh) and dropping it as the migration role
-- would fail in prod; leaving it keeps up->down->up symmetric.
