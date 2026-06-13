DROP TABLE IF EXISTS forge_clarify_turns;
DROP TABLE IF EXISTS forge_attachments;

ALTER TABLE forge_jobs DROP CONSTRAINT forge_jobs_status_check;
ALTER TABLE forge_jobs ADD CONSTRAINT forge_jobs_status_check
  CHECK (status IN ('pending','queued','forging','done','failed','rejected'));

-- revert forge_steps node set to the forge-0007 (lint) closed set.
ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','materials','confirm','reserve','fire','lint','earth',
                  'engrave','water','void','escalate','fail_release'));
