DROP TABLE materials;

ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','reserve','fire','earth','engrave','water','void','escalate','fail_release'));

ALTER TABLE forge_jobs
  DROP COLUMN acceptance_state,
  DROP COLUMN flags;
