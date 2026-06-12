-- forge-0007: register the worker's deterministic guard node `lint` in the
-- forge_steps closed set (forge_order_loop_spec §11.4). The worker has
-- reported node=lint since the symbol-coverage guard landed, but the CHECK
-- (and application validNodes) never included it -- a real lint rejection
-- would have 422'd the phase callback into a redelivery loop. The package
-- structure lint reports on the same node, so the set is widened 11 -> 12.
ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','materials','confirm','reserve','fire','lint','earth',
                  'engrave','water','void','escalate','fail_release'));
