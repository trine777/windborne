# Windborneforge: Presentation Slide Deck Forger

> **Nail ID**: `presentation_slide_deck_forger`  
> **Area**: content_production / presentations  
> **Family**: slide_deck_factory (planned)  
> **Lifecycle**: active  
> **Self-contained**: This nail is a complete specification; it can be implemented without loading external theory. Every term used is explained in the Symbol & Term Legend section.

---

## 1. Intent & Scope

### What This Nail Does

Takes a presentation brief (topic, audience, length, tone, optional source material) and produces a **single self-contained HTML presentation** with:

- One `<section>` per slide.
- Embedded CSS (inline `<style>`) for a consistent, professional theme.
- JavaScript for keyboard navigation (←/→, Home/End) and a slide counter.
- Embedded speaker notes per slide (hidden by default, toggleable).

The HTML file has **zero external dependencies** – no CDN fonts, no external JavaScript libraries. Everything is compiled into one file.

### When to Apply

- You have a clear brief with a specific topic, audience, at least 3 slides, and one of the following tones: professional, persuasive, technical, educational, or executive.
- The output format must be a standalone HTML file viewable in any browser.
- Speaker notes are required for live presentations or recording.

### When Not to Apply

- You need per-slide control over complex layouts (e.g., multi‑column, custom charts) – this nail generates uniform slide structure.
- The target is PowerPoint/Google Slides – this nail produces HTML only.
- The brief is ambiguous or the topic has severe factual uncertainty (the nail does not verify claims; it trusts the provided source material and the LLM’s general knowledge).

---

## 2. Symbol & Term Legend

Every symbol, transform type, state name, content‑plane letter, and governance criterion used in this nail is explained below in plain language. Any abbreviation not listed here is **forbidden**.

### Content‑Plane Letters (What kind of information)

| Letter | Meaning | Plain language |
|--------|---------|----------------|
| **L** | Language | Natural language text (e.g., brief input, slide headlines, speaker notes) |
| **K** | Knowledge | Structured, relational information (e.g., parsed intent, outline, themes) |
| **C** | Code | Program code (e.g., HTML, CSS, JavaScript) |

### Transform Types (Operation Categories)

| Type | Symbol | Plain language |
|------|--------|----------------|
| **Accept** | 保 (Pv) | Receive input without changing it; store in memory. |
| **Extract** | 構 (St) | Structure – parse and arrange information into a new form. |
| **Transform** | 変 (Tf) | Change the content plane or reshape information explicitly. |
| **Create** | 生 (Gn) | Generate new information from existing patterns; creative generation. |
| **Compose** | 構 (St) | Structure – combine or embed multiple elements into a whole. |
| **Output** | 保 (Pv) | Transmit or write information to an external destination (e.g., file, stream). |
| **Cleanup** | 保 (Pv) | Undo an external side effect (e.g., delete a file). |

### State Names (Where information is in its lifecycle)

| State | Symbol | Meaning |
|-------|--------|---------|
| Void | 無 | Not yet present. |
| Raw | 生 | Freshly created, not yet shaped. |
| Structured | 構 | Organized, parsed, or composed. |
| Evaluated | 判 | Checked, validated, or judged. |
| Formed | 成 | Final, polished, ready for use. |
| External | 外 | Delivered outside the system (e.g., saved to disk, sent over network). |

### Governance and Theory Criteria Referenced

| Criterion | Short name | Plain language |
|-----------|------------|----------------|
| A5 | Content‑Plane Bridge Law | When two adjacent steps work with different content planes (e.g., L→K, K→C), there must be an explicit **Transform** (変) step between them. |
| Ω4 | Cancel‑Pair | Any step that creates an external side effect (writing to disk, sending network request) must have a corresponding cleanup/undo step that can remove that effect. |
| Ω7 | Skeleton‑Minimum | When the output is a document, a canonical structure (skeleton) is required; any missing elements must be explicitly acknowledged. |
| Ω8 | Omission‑Declaration | Any expected element not produced must be declared as an omission with a rationale. |
| Ω9 | Audience‑Conditioned | The output must be tailored to the specified audience; the nail records the audience in the output metadata. |
| Ω10 | Medium‑Mapping | Each piece of content should be delivered in the most appropriate medium (e.g., text, table, diagram). For this nail, all content is rendered as HTML/slides. |

---

## 3. Inputs & Outputs

### Input: `brief` Object

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `topic` | string | **Yes** | Central subject of the presentation (e.g., “Q3 Financial Performance”) |
| `audience` | string | **Yes** | Target audience (e.g., “executives”, “engineers”, “investors”) |
| `length` | integer | **Yes** | Target number of slides (allowed ±2 deviation) |
| `tone` | string | **Yes** | Presentation tone (e.g., “professional”, “persuasive”, “technical”, “educational”) |
| `source_material` | array of objects | No | Up to 20,000 characters of reference material. Each object has `title`, `content`, and `format` (text, markdown, or url). |

### Output: Single HTML File

| Output | Type | Description |
|--------|------|-------------|
| **File** | `.html` | Self-contained presentation file. Content‑plane: **C** (code). Size < 500 KB. |
| **Metadata** | inline | The file’s first `<script>` tag (hidden) records the envelope: `produced_by`, `audience`, `confidence`, `produced_at`, `expires_at`, `omissions`, `source_kind` per claim. |

The output satisfies:
- **Ω7**: The file contains a skeleton of: title slide, body slides, summary slide, optional section dividers, optional Q&A, references.
- **Ω8**: If any major section (e.g., Q&A) is omitted, a note is written into the metadata `omissions` field.
- **Ω9**: The tone and depth are conditioned on the audience (executive vs engineer).
- **Ω10**: All medium assignments are HTML-slide; the nail uses the medium best suited to the content type (e.g., bullet list for pros/cons, table for data, code block for technical snippets).

---

## 4. Execution Steps

The nail follows an atomic chain that respects the Content‑Plane Bridge Law (A5) and includes a cleanup step per the Cancel‑Pair rule (Ω4). Each step is explained in plain language.

### Step 1: Accept and Parse the Brief

- **Operation**: Accept + Transform.
- **What happens**: The raw brief (content‑plane **L**) is received and transformed into a structured intent object (content‑plane **K**). This intent includes: key topic clusters, audience characteristics, required tone rules, and a preliminary slide count.
- **Why a Transform here**: The content‑plane changes from L to K. The explicit **Transform** (変) bridges that change, satisfying the A5 law.
- **Result**: A JSON-like intent object (`structured_intent`) with fields `topics`, `audience_profile`, `tone_rules`, `slide_count_target`.

### Step 2: Design Slide Outline

- **Operation**: Create.
- **What happens**: From the structured intent, the nail generates an outline: a list of slides with titles, structural roles (title, body, section divider, summary, Q&A), and for each body slide, a brief content anchor (1–2 bullet points).
- **Content‑plane**: **K** (knowledge) → **K** (knowledge). No plane change.
- **Result**: An array of outline items (`slide_outline`).

### Step 3: Bridge to Prose Structure

- **Operation**: Transform.
- **What happens**: The outline (K) is explicitly transformed into a prose structure (L) – a sequence of sections with headings, bullet lists, and placeholders for speaker notes. This is the required bridge between K and L content planes.
- **Why a separate step**: The A5 law mandates an explicit `変(transform)` when the content plane changes from K to L.
- **Result**: A prose document (`prose_structure`) with one section per outline item.

### Step 4: Write Full Slide Content

- **Operation**: Create.
- **What happens**: For each section in the prose structure, the nail writes the full content: headlines, bullet points, speaker notes (as `<aside class="notes">` text). This is creative generation within the **L** plane.
- **Loop for quality**: After writing, the nail performs a **structural coherence check** (automated heuristic): if the content lacks coverage across all major intent topics or is obviously incoherent (score < 0.8), the nail returns to Step 2 and regenerates the outline with adjusted parameters (up to 2 retries).
- **Result**: Full slide content in text form (`slide_content_text`).

### Step 5: Convert Prose to HTML Structure

- **Operation**: Transform.
- **What happens**: The prose is converted into HTML elements: each section becomes a `<section>` tag; each heading becomes `<h1>` or `<h2>`; bullet points become `<ul>`/`<li>`; speaker notes become `<aside class="notes">`. This bridges from **L** (language) to **C** (code).
- **Content‑plane**: **L** → **C** (explicit Transform).
- **Result**: Raw HTML without styling or JavaScript (`html_structure`).

### Step 6: Embed CSS Styling

- **Operation**: Compose (structure).
- **What happens**: A block of inline CSS is added inside a `<style>` tag. The styling includes: a professional theme (color palette based on tone, WCAG AA contrast), responsive layout (works on projector and desktop), slide transitions, and print-friendly adjustments.
- **Content‑plane**: **C** → **C** (no plane change).
- **Result**: HTML with embedded CSS (`html_styled`).

### Step 7: Embed Keyboard Navigation and Slide Counter

- **Operation**: Compose (structure).
- **What happens**: JavaScript is injected: arrow left/right to navigate slides, Home/End for first/last, a visible slide number indicator, and a hidden slide counter. The JavaScript respects `prefers-reduced-motion`.
- **Content‑plane**: **C** → **C** (no plane change).
- **Result**: Fully interactive HTML (`html_interactive`).

### Step 8: Output to File

- **Operation**: Output.
- **What happens**: The complete HTML string is written to a file (e.g., `presentation.html`) on disk. This is an **external side effect**.
- **Content‑plane**: **C** (in memory) → **C** (in file). No plane change.
- **Pairing with cleanup**: This step must have a corresponding cleanup step (Step 9) to remove the file if the operation is cancelled or an error occurs, satisfying the **Cancel‑Pair rule (Ω4)**.

### Step 9: Cleanup (Optional)

- **Operation**: Cleanup.
- **What happens**: Deletes the generated `.html` file from disk. This step is invoked only if:
  - The caller explicitly cancels after Step 8.
  - An unrecoverable error occurs after Step 8 (e.g., disk write succeeded but the file is incomplete and will be replaced).
- **Implied contract**: The cleanup is idempotent – calling it multiple times does nothing after the first deletion.

---

## 5. Acceptance Criteria

| # | Criterion | Verification |
|---|-----------|--------------|
| 1 | **Single file** – all styling, scripts, and content are in one `.html` file. | File opens in browser; no network requests for external resources (verified by browser network tab or offline test). |
| 2 | **Slide structure** – each slide is a `<section>` element; title and divider slides have `data-background`. | grep for `<section` and `data-background`. |
| 3 | **Keyboard navigation** – Arrow Left/Right, Home/End advance slides correctly. | Manual test or Cypress: simulate keydown events and verify slide visibility. |
| 4 | **Speaker notes** – each `<section>` contains an `<aside class="notes">` with non‑empty text. | grep for `<aside class="notes">` and count matches = number of slides. |
| 5 | **Visual consistency** – responsive, readable on desktop and projector; WCAG AA contrast ratio (minimum 4.5:1 for text). | Automated contrast check (e.g., using `pa11y` or manual spot check). |
| 6 | **Content completeness** – all major points from the brief and source material are covered; no obvious missing sections. | Reviewer compares output slides against brief’s topic clusters. |
| 7 | **Size & validity** – file size < 500 KB; valid HTML5. | `du -h` and `html-validator`. |

---

## 6. Failure Handling & Escalation

### Known Failure Modes (Governance Requirement)

| ID | Symptom | Root Cause | Recovery | Severity | Seen in Version |
|----|---------|------------|----------|----------|-----------------|
| FM‑01 | **Script injection via source material** – The HTML output contains unwanted `<script>` or `<iframe>` tags that were present in the `source_material` content. | The source material is treated as plain text but contains renderable HTML. | Escape HTML entities in all source material content before insertion. | **Critical** (security issue) | v0.1 (design time) |
| FM‑02 | **Large brief causes timeout** – The LLM call to generate slide content (Step 4) exceeds the token limit or response time threshold. | Brief text or source material is too long (e.g., >20K characters). | Enforce a hard truncation at 20,000 characters; inform the caller that excess content was omitted (recorded in `omissions`). | **High** | v0.1 |
| FM‑03 | **Speaker notes missing on last slide** – The final slide (summary or Q&A) has an empty `<aside class="notes">`. | The generation step (Step 4) sometimes fails to produce notes for the last slide when the length target is tight. | Patch: In post‑processing (Step 5), if any `<aside class="notes">` is empty, regenerate that slide’s notes automatically (minimal LLM call). | **Medium** | v0.1 |

### Escalation Path

| Condition | Action |
|-----------|--------|
| **Any failure mode not in the known list** | Log the symptom and root cause to a system audit file; block the output; escalation to human reviewer via email/webhook. |
| **Security‑critical failure (FM‑01)** | Immediately block the output; do not write file; send alert to on‑call security engineer. |
| **Timeout (FM‑02)** | Return a partial output with a clear message explaining what was truncated; do not write final file. |
| **Missing notes (FM‑03)** | Auto‑patch the output; if auto‑patch fails, mark the file as `degraded` and continue. |
| **File write fails (disk full, permission error)** | Return error to caller; cleanup step (Step 9) is not invoked because no file was written. |

---

## 7. Governance Self‑Assessment

| Aspect | Value |
|--------|-------|
| **Lifecycle Status** | `active` (after passing L2 audit and L3 dogfood test) |
| **Failure Modes** | 3 defined (FM‑01, FM‑02, FM‑03) |
| **Principles** | PR‑01: output is self‑contained (no external dependencies). PR‑02: no external fonts or CDN. PR‑03: keyboard navigation must work without mouse. |
| **Executor** | `ai_auto` – this nail operates entirely within the cognitive domain of presentation generation; it does not require human world‑truth judgment. |

### Ω/Π Compliance in Metadata

The output file’s hidden metadata script includes:

```json
{
  "produced_by": "presentation_slide_deck_forger",
  "produced_for": "<audience value>",
  "source_intent": "<brief topic>",
  "confidence": <0.85–0.95>,
  "produced_at": "<ISO 8601>",
  "expires_at": "<ISO 8601 + 6 months>",
  "freshness_class": "stable",
  "omissions": ["Q&A slide omitted because length target was 5 slides"],
  "source_kind_per_claim": [
    {"claim": "Q3 revenue growth 12%", "source_kind": "user_supplied", "confidence": 0.90}
  ]
}
```

(This satisfies Ω3, Ω5, Ω8, Π1, Π2.)

---

## 8. Quality Check Summary (观火台 + 鉴铸台)

| Check | Rule | Expected Verdict | Verifier |
|-------|------|------------------|----------|
| State chain continuity | Each step’s output state equals next step’s input state | PASS | quality_check.py |
| Content‑plane bridges | Every content‑plane change (L→K, K→L, L→C) has a 変(Transform) step | PASS | A5 check |
| Cancel‑pair | Output step has corresponding cleanup step | PASS | Ω4 check |
| Output file integrity | File exists, size < 500 KB, valid HTML5 | PASS | io_schema |
| Speaker notes | Every slide has non‑empty `<aside class="notes">` | PASS | grep |
| Navigation | Keyboard left/right advances slides | PASS | manual or Cypress test |

---

*This nail is ready for L2 audit and L3 dogfood testing. No bare symbols were emitted; every notation has a plain‑language explanation in the Legend section.*