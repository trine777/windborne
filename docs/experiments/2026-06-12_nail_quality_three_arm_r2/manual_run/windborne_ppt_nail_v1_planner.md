<!-- 留档注明（2026-06-12 站主裁定）：本枚 v1 nail 意图偏航——锻成了 deck *planner*（产大纲+逐页要点+讲者备注的文本蓝图），而站主要的是直接生产可演示成品（自包含 HTML deck）的 nail。偏航归因：提交 intent 时未写明交付形态，wind 澄清阶段也未发出「交付形态问询」（plan vs 成品），与第一轮已登记的"口径问询"缺陷同源（OPEN_ISSUES §7.12）。替代版本见同目录 windborne_ppt_nail.md（forge 9731b889）。本文件仅留档，勿用于手动评测。 -->

# Presentation Deck Planner – Forge Nail

## Intent & Scope

**What it does:**  
This nail transforms a short presentation brief (topic, audience, desired length, tone) into a complete, structured slide deck plan. The plan includes an outline, one key message per slide, body content (1–3 paragraphs), and speaker notes for every slide. The output is a ready‑to‑use blueprint that a human or AI can turn into actual slides.

**When to apply:**  
- You have a clear presentation goal and need a structured outline with detailed content.  
- You want to ensure logical flow, consistent key messages, and actionable speaker notes.  
- The target audience is known and the tone is specified.

**When not to apply:**  
- The request is vague (e.g., "just give me a list of topics") – use a simpler brainstorming tool first.  
- The desired output is visual slides (e.g., PowerPoint/Keynote) – this nail only produces text blueprints.  
- The presentation requires heavy data or graphics – those must be supplied separately or added after.

---

## Symbol & Term Legend

This legend explains every technical term, symbol, or axiom used anywhere in this nail. Read it first to understand the execution steps and output.

| Symbol / Term | Simple meaning |
|---|---|
| **State chain** | The sequence information passes through: from nothing (无) → born (生) → structured (构) → judged (判) → completed (成) → delivered (外). Each atom moves the information one step. |
| **Transform type** | The kind of cognitive operation: **生** (generate/create), **构** (structure/extract), **判** (judge/validate), **変** (transform/shape), **保** (keep/output). |
| **Content plane** | What kind of information is being worked with: **L** = natural language text, **K** = structured knowledge (outlines, key messages). |
| **Bridge (橋接)** | A visible step that changes the content plane, e.g., from L to K. Bridges require explicit declaration and a judge atom beforehand. |
| **Ω axioms** | Cross‑cutting quality rules that every nail must follow: |
| – Ω1 | Every bridge must be preceded by a judge (validation) atom. |
| – Ω3 | Every output must include a provenance envelope (who made it, why, confidence). |
| – Ω5 | Every claim must have a confidence value (0–1). |
| – Ω7 | The output must follow a predefined skeleton; any missing part must be declared. |
| – Ω8 | Any omission from the skeleton must be explicitly listed with a reason. |
| – Ω9 | Output must be tailored to the specified audience. |
| – Ω10 | Content must use appropriate medium (e.g., paragraphs, bullet lists) as defined. |
| **Π lifecycle** | Rules for how long the output is valid: freshness class (`time_sensitive` – plan becomes outdated quickly), default time‑to‑live (`3_months`), and explicit `produced_at` / `expires_at` timestamps. |
| **Envelope** | A metadata wrapper around each output that includes provenance, confidence, timestamps, and omission declarations. |
| **Call chain** | The order in which atoms are executed, including loops (re‑doing a step if validation fails). |
| **Molecular formula** | A shorthand for the flow: `a1 → a2 → a3 → ...` means step 1, then step 2, etc. `{ pass: aX \| fail: aY }` means if validation passes go to aX, else go back to aY. |

---

## Inputs & Outputs

### Inputs

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `topic` | string | Subject of the presentation | "Introduction to Quantum Computing" |
| `audience` | string | Who the presentation is for | "C‑level executives with minimal tech background" |
| `desired_length` | integer | Number of slides (not runtime) | 12 |
| `tone` | string | Desired style | "educative & inspirational" |
| (optional) `existing_materials` | list of URLs | Any existing documents to extract ideas | ["https://example.com/whitepaper"] |

### Outputs

The nail returns a single JSON‑like object (structured text) with these fields:

| Field | Description |
|-------|-------------|
| `title` | The presentation title derived from the topic and audience |
| `audience` | Copied from input (used for Ω9 compliance) |
| `length` | Number of slides (matches input) |
| `tone` | Copied from input |
| `slides` | List of slide objects (see below) |
| `meta` | Aggregate information: total slides, estimated runtime in minutes |

**Each slide object contains:**

| Field | Description |
|-------|-------------|
| `slide_number` | 1‑based index |
| `title` | Short slide title |
| `key_message` | Exactly one sentence that captures the slide’s core idea |
| `body` | 1–3 paragraphs of explanatory text (markdown) |
| `speaker_notes` | Actionable notes for the presenter (bullet points or short paragraphs) |

**Additionally, the output includes a metadata envelope (Ω3 compliance):**

| Field | Description |
|-------|-------------|
| `envelope.produced_by` | Identifier of this nail |
| `envelope.produced_for` | Intended audience from input |
| `envelope.source_intent` | Original user request |
| `envelope.confidence` | Overall confidence score (0–1, default 0.85) |
| `envelope.produced_at` | ISO timestamp of generation |
| `envelope.expires_at` | ISO timestamp (default +3 months) |
| `envelope.freshness_class` | Always `time_sensitive` |
| `envelope.omissions` | List of any missing required fields with reasons |

---

## Execution Steps

The nail executes these steps in order. Steps 3–4 and 5–6 form loops – if validation fails, the system retries (up to 2 times each).

### Step 1 – Accept the Brief
**Atom type:** 生(generate) – turn the request into a clean parsed intent.

- Read the input fields.
- Normalize the topic and audience, detect any ambiguity.
- Output: `parsed_intent` – a structured representation of the brief.

### Step 2 – Extract Outline Skeleton (Bridge: L → K)
**Atom type:** 构(extract) – turn natural language into a knowledge structure.

- Analyse the parsed intent and produce a high‑level outline: a list of slide titles in logical order.
- This is a **bridge** because the content changes from L (free text) to K (structured outline).
- Before proceeding, a **judge** atom (in step 2 itself) validates that the skeleton is coherent and aligned with the brief. (Ω1 compliance.)

### Step 3 – Generate Key Messages
**Atom type:** 生(generate) – create one key message per slide.

- For each slide title, write exactly one sentence that captures the central message.
- Output: a list of slide objects with `slide_number`, `title`, `key_message`.

### Step 4 – Validate Key Messages
**Atom type:** 判(validate) – check consistency and progressiveness.

- Ensure all key messages are unique, logically flow from one to the next, and match the tone.
- **Pass:** proceed to Step 5.  
- **Fail:** go back to Step 3 (regenerate key messages) up to 2 times.  
- If still failing after 2 retries, force‑pass with a warning (see Failure Handling).

### Step 5 – Enrich Slides with Body and Notes (Bridge: K → L)
**Atom type:** 生(create) – transform the outline into detailed content.

- For each slide, write 1–3 paragraphs of body text and actionable speaker notes.
- This is a **bridge** because content returns from structured K back to elaborated L.
- The body uses markdown paragraphs; speaker notes use bullet lists or short paragraphs (Ω10 compliance).

### Step 6 – Validate Slide Completeness and Coherence
**Atom type:** 判(check) – verify per‑slide content.

- Check: every slide has non‑empty body, notes, and key message; body aligns with key message; notes are not a copy of the body.
- **Pass:** proceed to Step 7.  
- **Fail:** go back to Step 5 (rewrite body/notes) up to 2 times.  
- If still failing after 2 retries, force‑pass with a warning.

### Step 7 – Final Self‑Audit (Ω & Π Compliance)
**Atom type:** 判(audit) – comprehensive quality check.

- Verify the full deck plan against all applicable Ω and Π rules:
  - Ω1: Did we put a judge before each bridge? (yes, step 2 includes a judge.)
  - Ω3: Is the envelope present and complete? (must contain all fields.)
  - Ω5: Are confidence values provided? (default 0.85 per slide, overall in envelope.)
  - Ω7: Does the output skeleton exactly match the acceptance shape? Any missing section must be declared as omission.
  - Ω8: If any required field is missing, is it listed in `envelope.omissions` with a reason?
  - Ω9: Is the output language and detail level appropriate for the specified audience?
  - Ω10: Are body and notes using the correct medium (paragraphs vs. bullets)?
  - Π1: Do we have `produced_at`, `expires_at`, `freshness_class`?
  - Π2: Is each `source_kind` declared? (default `llm_inference`.)
- If any hard check fails, the output is blocked and an escalation is triggered.

### Step 8 – Transform to Final Schema
**Atom type:** 変(transform) – convert internal representation to final output schema.

- Remap the slide list, envelope, and metadata into the exact JSON structure defined in the acceptance criteria.
- Add the `meta` section (total slides, estimated runtime = slides × 1.5 minutes).

### Step 9 – Deliver Output
**Atom type:** 保(save/output) – final step, no further transformation.

- The structured plan is returned to the caller. No side effects (no file writing, no API calls).

---

## Acceptance Criteria

The output is considered correct and shippable when:

1. All **required fields** are present for every slide (title, key_message, body, speaker_notes).
2. No slide is empty – all three text fields have at least some content.
3. The total number of slides matches the input `desired_length`.
4. Key messages are **unique** and form a **logically progressive** sequence.
5. Body content is **coherent** with the key message of that slide (no contradictions or off‑topic material).
6. Speaker notes are **actionable** – they tell the presenter what to say or how to emphasise, not just repeat the body.
7. Output includes a **complete envelope** with all Ω3 and Π1 fields.
8. If any omission exists (e.g., a slide lacks speaker notes intentionally), it is **explicitly declared** in `envelope.omissions` with a reason.
9. The overall confidence score is at least 0.70 (reasonable re‐use). If lower, the output is still produced but flagged.

---

## Failure Handling & Escalation

This nail uses a **three‑layer failure model**:

| Layer | What fails | Action |
|-------|------------|--------|
| **Loop retry** | Step 4 or Step 6 validation | Retry up to 2 times. If still fails after 2 retries, **force‑pass** the step but **record a warning** in `envelope.hard_warnings`. The deck will be built using the last (imperfect) version. |
| **Self‑audit block** | Step 7 – hard Ω/Π check fails (e.g., missing envelope fields, skeleton mismatch, no audience alignment) | Output is **blocked**. An escalation message is returned: *“Internal quality gate failed. Reason: [list]. Cannot deliver. Please refine brief and retry.”* No partial output is given. |
| **Fatal error** | Any atom fails to execute (e.g., LLM timeout, invalid output schema) | Immediate abort. Return error: *“Nail encountered a fatal error at step [X]. Please try again.”* |

**Escalation protocol for self‑audit block:**  
The caller must either (a) adjust the brief (e.g., provide a clearer audience description) or (b) manually override the block (only if human reviewer approves). No automatic bypass.

---

*This nail complies with Ω3 (envelope) and Π1 (time‑index). It was produced at `2026‑05‑23` and expires `2026‑08‑23` (plan‑specific, may be shorter).*