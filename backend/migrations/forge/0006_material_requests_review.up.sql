-- forge-0006: universal quality-source supply loop (forge_order_loop_spec §10).
-- (a) materials review gate: machine-distilled ore never reaches the forge
--     retrieval surface before owner review; existing rows (human-curated)
--     default to approved.
-- (b) material_requests: aggregated re-ore tickets discovered by the confirm
--     supervisor (gap reporting), prioritized by seen_count.

ALTER TABLE materials
  ADD COLUMN review_status text NOT NULL DEFAULT 'approved'
    CONSTRAINT materials_review_status_check
    CHECK (review_status IN ('approved','pending_review','rejected')),
  ADD COLUMN origin text NOT NULL DEFAULT 'human'
    CONSTRAINT materials_origin_check
    CHECK (origin IN ('human','machine_distilled')),
  ADD COLUMN distilled_from uuid[],
  ADD COLUMN origin_request_id uuid;

CREATE TABLE material_requests (
  id uuid PRIMARY KEY,
  domain text NOT NULL,
  gap_key text NOT NULL,
  gap_label text NOT NULL DEFAULT '',
  detail text NOT NULL DEFAULT '',
  status text NOT NULL DEFAULT 'open'
    CHECK (status IN ('open','fulfilled','dismissed')),
  seen_count int NOT NULL DEFAULT 1,
  last_forge_id uuid,
  fulfilled_by uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- Aggregation dedup: at most one OPEN ticket per (domain, gap_key); repeat
-- reports bump seen_count. Closed tickets are history; a recurrence after
-- fulfilled/dismissed opens a fresh row (new signal).
CREATE UNIQUE INDEX uq_material_requests_open
  ON material_requests (domain, gap_key) WHERE status = 'open';

CREATE INDEX idx_material_requests_status_seen
  ON material_requests (status, seen_count DESC);
