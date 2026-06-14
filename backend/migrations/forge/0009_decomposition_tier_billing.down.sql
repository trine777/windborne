-- forge-0009 down: 撤销分解数量阶梯计费 + 选择闸。
ALTER TABLE forge_jobs DROP COLUMN IF EXISTS extra_reservations;
ALTER TABLE forge_jobs DROP COLUMN IF EXISTS decomposition;

ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','materials','clarify','confirm','reserve','fire','lint','earth',
                  'engrave','water','void','escalate','fail_release'));
