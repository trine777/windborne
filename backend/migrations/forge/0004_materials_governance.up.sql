-- Transformer-paradigm materials governance (forge_order_loop_spec §8.4):
-- quality-source category + IP grading, plus self-written quality-source
-- seed ore. IP boundary unchanged: NailForge warehouse/ and theory_formal/
-- content has zero entry; every seed below is written for this repository.

ALTER TABLE materials
  ADD COLUMN category text NOT NULL DEFAULT 'generic'
    CONSTRAINT materials_category_check
    CHECK (category IN ('quality_source','domain_reference','generic')),
  ADD COLUMN ip_grade text NOT NULL DEFAULT 'commercial'
    CONSTRAINT materials_ip_grade_check
    CHECK (ip_grade IN ('commercial','internal_only'));

-- Quality-source seeds (category=quality_source): human-curated domain
-- judgment the transformer distils into nails. The first seed deliberately
-- covers the e2e smoke intent ("summarises my daily notes into actionable
-- items") so the smoke forge retrieves real ore.
INSERT INTO materials (id, source, external_id, title, description, content, tags, category, ip_grade) VALUES
  ('00000000-0000-4000-8000-000000000004', 'seed', 'qs-notes-distillation',
   'Daily notes distillation judgment rules',
   'Quality source: how to summarise daily notes into actionable items without losing commitments or inventing tasks.',
   'Judgment rules for distilling daily notes into actionable items: (1) an actionable item must name an owner, a verb and a due signal; notes without any of the three are journal context, not actions. (2) Deadlines mentioned relative ("by Friday", "next sprint") are normalised to absolute dates using the note''s own date, never today''s. (3) Duplicate mentions of the same commitment collapse into one item keeping the earliest deadline and the most specific owner. (4) Priority is triaged by blocking effect first (does someone wait on this?), stated urgency second, effort last. (5) Questions in notes become follow-up items only when addressed to the note author; rhetorical or third-party questions are dropped. (6) Never fabricate an action that the notes do not state or directly imply; when a note is ambiguous, carry it as "needs clarification" instead of guessing.',
   ARRAY['notes','summarization','actionable-items'], 'quality_source', 'commercial'),
  ('00000000-0000-4000-8000-000000000005', 'seed', 'qs-presentation-narrative',
   'Presentation narrative arc judgment rules',
   'Quality source: structuring a slide deck as one argument, audience-first ordering, one message per slide.',
   'Judgment rules for presentation structure: (1) the deck is one argument -- write the single-sentence takeaway first and delete any slide that does not advance it. (2) One message per slide; the slide title states the message as a claim, not a topic label. (3) Order sections by what the audience must accept next, not by the order work was done. (4) Every quantitative claim pairs with its evidence on the same slide or an appendix pointer; never split a claim from its support across the narrative. (5) Open with the decision being asked for when presenting to decision makers; open with context only for unfamiliar audiences. (6) Budget one slide per two minutes of speaking time; overflow goes to appendix, never to smaller fonts.',
   ARRAY['presentation','narrative','slides'], 'quality_source', 'commercial'),
  ('00000000-0000-4000-8000-000000000006', 'seed', 'qs-expense-reporting-caliber',
   'Expense reporting caliber rules',
   'Quality source: accounting-period boundaries, refund netting and caliber declarations for expense summaries.',
   'Caliber rules for expense reporting: (1) declare the accounting period up front and include only records dated inside it; late-recorded entries belonging to a prior period are listed separately as back-bookings, never mixed into the main figure. (2) Refunds net against their original expense category in the period the refund lands; a netted negative line stays visible, not silently removed. (3) State the basis (cash vs accrual) once and apply it to every line; mixing bases in one summary is an error. (4) Currency conversions cite the rate source and date. (5) Totals reconcile: category subtotals must sum to the headline figure exactly, and any excluded record is enumerated with a reason.',
   ARRAY['expense','accounting','caliber'], 'quality_source', 'commercial'),
  ('00000000-0000-4000-8000-000000000007', 'seed', 'qs-internal-forge-calibration',
   'Internal forge calibration notes',
   'Internal-only reference: calibration observations from windborne forge experiment rounds; must never enter a commercial nail.',
   'Internal calibration notes (internal_only -- excluded from the forge retrieval surface): two blind-evaluation rounds showed model-authored domain content scores below the no-nail baseline; protocol fields leaking into human deliverables and frozen wrong calibers were the dominant defects. Use these notes to tune audit prompts, not as nail content.',
   ARRAY['internal','calibration'], 'quality_source', 'internal_only')
ON CONFLICT (source, external_id) DO NOTHING;
