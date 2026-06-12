-- Runtime billing truth columns (FORGE_DOMAIN_RESOLUTION R2/R7 billing-state
-- endpoint needs a local rebuildable state; expand-only on top of 0001) and
-- the DB-level idempotency floor for worker phase callbacks
-- (api_spec §5.2: idempotency key = (forge_id, node, phase_seq)).
ALTER TABLE forge_jobs
  ADD COLUMN billing_state text NOT NULL DEFAULT 'none'
    CHECK (billing_state IN ('none','reserved','committed','released')),
  ADD COLUMN reservation_kind text
    CHECK (reservation_kind IN ('paid','free'));

CREATE UNIQUE INDEX uq_forge_steps_phase ON forge_steps (job_id, step, ((detail->>'phase_seq')::int));
