DROP INDEX IF EXISTS uq_forge_steps_phase;
ALTER TABLE forge_jobs
  DROP COLUMN IF EXISTS reservation_kind,
  DROP COLUMN IF EXISTS billing_state;
