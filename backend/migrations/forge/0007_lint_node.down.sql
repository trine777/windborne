-- Down: drop lint rows first (they violate the narrowed set), then restore
-- the 11-node CHECK.
DELETE FROM forge_steps WHERE step = 'lint';

ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','materials','confirm','reserve','fire','earth',
                  'engrave','water','void','escalate','fail_release'));
