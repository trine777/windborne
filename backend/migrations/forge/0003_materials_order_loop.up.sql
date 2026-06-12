-- Order-loop increment (forge_order_loop_spec.md): materials yard (RAG v0.2
-- = Postgres FTS), flag completion fields, final acceptance state, and the
-- node closed-set extension (+materials +confirm).

ALTER TABLE forge_jobs
  ADD COLUMN flags jsonb NOT NULL DEFAULT '{}'::jsonb,
  ADD COLUMN acceptance_state text NOT NULL DEFAULT 'pending'
    CHECK (acceptance_state IN ('pending','accepted','failed'));

ALTER TABLE forge_steps DROP CONSTRAINT forge_steps_step_check;
ALTER TABLE forge_steps ADD CONSTRAINT forge_steps_step_check
  CHECK (step IN ('wind','materials','confirm','reserve','fire','earth',
                  'engrave','water','void','escalate','fail_release'));

-- Materials yard. IP boundary: only market-safe content enters this table;
-- NailForge warehouse/ and theory_formal/ have zero entry. Seeds below are
-- self-written generic engineering samples demonstrating the retrieval shape.
CREATE TABLE materials (
  id          uuid PRIMARY KEY,
  source      text NOT NULL,
  external_id text NOT NULL,
  title       text NOT NULL,
  description text NOT NULL DEFAULT '',
  content     text NOT NULL DEFAULT '',
  tags        text[] NOT NULL DEFAULT '{}',
  fetched_at  timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  tsv tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('simple', coalesce(title,'')), 'A') ||
    setweight(to_tsvector('simple', coalesce(description,'')), 'B') ||
    setweight(to_tsvector('simple', left(coalesce(content,''), 100000)), 'C')
  ) STORED,
  CONSTRAINT uq_materials_source UNIQUE (source, external_id)
);
CREATE INDEX ix_materials_tsv ON materials USING gin (tsv);
CREATE INDEX ix_materials_created ON materials (created_at DESC);

INSERT INTO materials (id, source, external_id, title, description, content, tags) VALUES
  ('00000000-0000-4000-8000-000000000001', 'seed', 'sample-structured-prompting',
   'Structured prompting checklist',
   'Generic checklist for decomposing an agent task into explicit inputs, steps and acceptance criteria.',
   'A reusable skill should declare: intent and scope; inputs with types; numbered execution steps; acceptance criteria; failure handling. Each structured block should coexist with plain-language explanation so a downstream agent can consume it without extra context.',
   ARRAY['prompting','skill-structure']),
  ('00000000-0000-4000-8000-000000000002', 'seed', 'sample-validation-loop',
   'Generate-then-audit loop pattern',
   'Generic pattern: a maker produces an artifact, an independent judge audits it against fixed criteria, bounded retries with critique injection.',
   'Separate the maker role from the judge role. The judge only evaluates and returns structured defects; the maker re-runs with the critique injected. Bound the loop with a maximum retry count and escalate to a human when exhausted.',
   ARRAY['quality','loop']),
  ('00000000-0000-4000-8000-000000000003', 'seed', 'sample-idempotent-callback',
   'Idempotent progress reporting',
   'Generic pattern for reporting pipeline progress flags to a control plane with idempotency keys.',
   'Each pipeline stage reports a structured completion flag keyed by (job, stage, sequence). The control plane merges flags monotonically and a final acceptance step verifies the required flag set is complete before declaring success.',
   ARRAY['reliability','flags'])
ON CONFLICT (source, external_id) DO NOTHING;
