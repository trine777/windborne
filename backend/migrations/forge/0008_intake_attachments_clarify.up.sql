-- forge-0008: forge intake增量 (设计正本 docs/eng_spec/forge_intake_attachments_clarify.md)
--   A. 附件上传  -> forge_attachments (用户带入的额外原料/上下文)
--   B. 意图澄清  -> forge_clarify_turns + forge_jobs.status 闭集扩 'clarifying'

-- B. status 闭集扩 clarifying (pending -> queued -> (clarifying <-> queued) ->
--    forging -> done|failed|rejected). 既有 CHECK 名见 0001_forge_core.up.sql。
ALTER TABLE forge_jobs DROP CONSTRAINT forge_jobs_status_check;
ALTER TABLE forge_jobs ADD CONSTRAINT forge_jobs_status_check
  CHECK (status IN ('pending','queued','clarifying','forging','done','failed','rejected'));

-- B. forge_steps 节点闭集扩 'clarify' (意图澄清路由节点, forge_order_loop_spec §12.2).
--    worker 在 wind+materials 后跑 clarify 路由并以 node=clarify 上报 phase 回调;
--    与 forge-0007 lint 同源教训——节点未入 CHECK 则真实澄清会 400 该回调使
--    maybeClarify fail-open 直通, 澄清形同虚设。节点集 12 -> 13。
ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','materials','clarify','confirm','reserve','fire','lint','earth',
                  'engrave','water','void','escalate','fail_release'));

-- A. 附件: 上传先于 forge 受理, 故 forge_id 可空, 受理时原子绑定。
--    归属 = account_id (越权读/删返 ErrNotFound, 不泄存在性)。
--    kind: text=正文已抽取喂流水线; binary=只记元信息 (LLM 不机读 pdf/图片)。
CREATE TABLE forge_attachments (
  id             uuid PRIMARY KEY,
  draft_id       uuid NOT NULL,
  account_id     uuid NOT NULL,
  forge_id       uuid REFERENCES forge_jobs(id),
  filename       text NOT NULL,
  content_type   text NOT NULL,
  size_bytes     bigint NOT NULL,
  object_key     text NOT NULL,
  kind           text NOT NULL CHECK (kind IN ('text','binary')),
  extracted_text text,
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_forge_attachments_draft ON forge_attachments (draft_id);
CREATE INDEX ix_forge_attachments_forge ON forge_attachments (forge_id);
CREATE INDEX ix_forge_attachments_account ON forge_attachments (account_id);

-- B. 澄清回合: 每次 worker 提问落一行 pending, 用户回答翻 answered/skipped,
--    超时 sweeper 翻 expired。questions = LLM 生成的 1..N 个针对性问题。
CREATE TABLE forge_clarify_turns (
  id          uuid PRIMARY KEY,
  forge_id    uuid NOT NULL REFERENCES forge_jobs(id),
  turn_seq    int NOT NULL,
  questions   jsonb NOT NULL DEFAULT '[]'::jsonb,
  answer      text,
  status      text NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','answered','skipped','expired')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  answered_at timestamptz,
  CONSTRAINT uq_forge_clarify_turn UNIQUE (forge_id, turn_seq)
);
CREATE INDEX ix_forge_clarify_pending ON forge_clarify_turns (forge_id)
  WHERE status = 'pending';
