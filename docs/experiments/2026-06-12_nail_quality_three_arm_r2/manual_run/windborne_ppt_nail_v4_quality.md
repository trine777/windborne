<!--
windborne 真实锻造产物 v4（质源补强 + 表现工艺豁免版，原文未改动）
- forge_id: a53d736d-6143-4afd-82ad-7f256df9955f（2026-06-12，deepseek-v4-flash）
- 流水线版本：转换器范式 + fire 表现工艺豁免/Style & Voice 段位 + wind 三类质源行 + earth 审美维度 + 符号硬 lint
- 质源（confirm 选定 5 条，正文带溯源 ID）：speaker_notes_construction（新矿）/ copy_voice_positive_paradigm / html_deck_craft rev2 / design_direction_anchors / presentation narrative arc
- 锻造 trace：earth 一次过审（重锻 0 轮），符号 lint 静默通过，acceptance accepted
- 成本：本锻 ≈$0.0401；前一锻被 confirm 缺料驳回（insufficient_materials，首次实战触发）≈$0.0080，合计 ≈$0.0481
- 站主用法：与 NailForge ppt_v5 同任务对跑，比对文案与图示质量（TASK.md 不变）
-->
# Slide Deck Forge Nail

## Intent & Scope

### What This Nail Does

Turns a presentation brief (topic, audience, length, tone, optional source material) into a finished, self-contained HTML slide deck. Each slide is one `<section>`, styling is embedded in a single `<style>` block, keyboard navigation works in the browser, and speaker notes sit in `<aside class="notes">` per slide. The output file opens from disk with no server and prints or renders to PDF cleanly via `@media print`.

### When to Apply

- You have a presentation brief with at least a topic and audience.
- The deliverable is a slide deck meant for projection, screen sharing, or PDF distribution.
- The deck should be ready to present without additional formatting or slide‑build software.

### When NOT to Apply (Scope Exclusions)

| Exclusion | Rationale |
|---|---|
| **Editable slide source files (PPTX, Keynote, Google Slides link)** | This nail produces a finished HTML artifact, not an editable interchange format. Use a different nail if the deliverable must be an editable proprietary file. |
| **Animated slide transitions or embedded video** | Self‑containment constraint (inline data URIs and no‑external‑request rule) makes rich media infeasible. The nail can embed still images as data URIs; for full motion or embedded videos, use a non‑HTML deliverable. |
| **Interactive dashboards, live polling, or dynamic data queries** | The deck is static by design. Any data in the brief is rendered as text, table, or chart at forge time; live‑data features require a runtime application, not a slide deck. |
| **Multiple output formats from one run** | One forge run produces one HTML file. The caller must request a separate run per variant (e.g., executive summary vs. full version). |

---

## Symbol & Term Legend

Every symbol, transform type, state name, content‑plane letter, or theoretical postulate used anywhere in this nail is defined below. If a term appears in a metadata field, an envelope line, or an execution step label, it has an entry here.

| Symbol / Term | Plain‑Language Meaning |
|---|---|
| **Transform type: *create*** | Produce a new artifact from structured input; in this nail, the final output is a brand‑new HTML file. |
| **Transform type: *compose*** | Assemble existing pieces (outline, visuals, notes) into a coherent whole. |
| **Transform type: *validate*** | Check the artifact against a defined set of rules; pass/fail with supporting evidence. |
| **Transform type: *format*** | Convert an internal representation to a final output shape (e.g., outline to HTML markup). |
| **State: *raw*** | The input brief as received: unprocessed, unstructured. |
| **State: *structured*** | The brief has been parsed into a machine‑friendly outline with logical sections and per‑slide slots. |
| **State: *scaffolded*** | A concrete slide outline exists per the narrative arc rules: one claim per slide, logical order, time budget assigned. |
| **State: *formed*** | Each slide has full content: title, body text, optional chart/table, speaking note, design‑style selection. |
| **State: *finished*** | The final self‑contained HTML file is assembled, validated against quality thresholds, and ready for delivery. |
| **Content‑plane L** | Language: natural‑language text (headlines, paragraphs, bullet points). |
| **Content‑plane K** | Knowledge: structured, relational information (outlines, slide hierarchy, topic clusters). |
| **Content‑plane D** | Data: quantitative values, measurements, evidence (metrics, chart inputs, word counts). |
| **Content‑plane M** | Media: the final rendered output file (the HTML artifact). |
| **Ω3 — Provenance‑Envelope** | Every output carries a metadata envelope with `produced_by`, `produced_for`, `source_intent`, `confidence`, and traceability fields. Present in the nail's top‑level metadata and replicated per slide in the `envelope` attribute. |
| **Ω5 — Confidence‑Explicit** | Every claim in the output is qualified with a numeric confidence (0–1). The nail's quality‑check step reports a confidence per slide and per acceptance criterion. |
| **Ω6 — Ambiguity‑Escalation** | When the input brief is ambiguous, the nail flags the gap explicitly rather than guessing silently. Escalation goes into the `omissions` field of the slide envelope. |
| **Ω7 — Skeleton‑Minimum** | A long‑form output (here defined as >6 slides) must contain a canonical skeleton: title slide, agenda/context slide, body slides in logical order, and a separate references/appendix slide for supplementary material. The nail enforces this structure unless the explicit omission is declared. |
| **Ω8 — Omission‑Declaration** | For every canonical‑skeleton section that is absent, the nail must record an `omissions` entry with a rationale. This applies to slides the brief does not cover (e.g., no appendix when the brief has no supplementary data). |
| **Ω9 — Audience‑Conditioned** | The output style, depth, and vocabulary are conditioned on the declared audience. The nail checks the `audience` input; if missing, it defaults to `general_technical` and flags the default in the output metadata. |
| **Ω10 — Medium‑Mapping** | Each content type in the output selects its canonical medium from a predefined taxonomy (table for comparisons, mermaid‑style diagram for processes, prose for narrative). The nail selects based on what the slide contains. |
| **Π1 — Time‑Indexed** | The output carries a `produced_at` timestamp and an `expires_at` timestamp (default 6 months). After expiry the deck is considered stale; a caller should regenerate it. |
| **Π2 — Source‑Kind Tagged** | Every piece of content in the deck traces to a source kind: `official_doc`, `user_intent`, or `inference`. The nail inserts a `source‑kind` attribute per slide. |

---

## Inputs & Outputs

### Inputs

| Field | Type | Required | Description |
|---|---|---|---|
| `brief` | object | yes | The presentation brief – see sub‑fields below. |
| `brief.topic` | string | yes | One‑line description of the subject (e.g., "Q3 infrastructure cost analysis"). |
| `brief.audience` | string | no | Target audience for tone and depth calibration. If absent, defaults to `"general_technical"`. The nail declares this default in the output envelope. |
| `brief.length` | integer or string | no | Expected number of slides OR expected speaking duration in minutes. If absent, the nail derives a length from the topic complexity and `source_material`. |
| `brief.tone` | string | no | Desired presentation tone (choices: `"data_driven"`, `"visionary"`, `"teaching"`, `"narrative"`). If absent, the nail selects based on `audience` and `topic`. |
| `brief.source_material` | array | no | List of content objects: each item has a `type` (`"text"`, `"table"`, `"image_url"`, `"json_data"`), a `label`, and a `content` (the raw text, a data URI, or a JSON object). If absent, the nail generates slide content from `topic` alone and adds an omission declaration. |
| `style_override` | object | no | Optional manual override for design school, palette, or type scale. Sub‑fields mirror the design selects in the Execution Steps step 4. If absent, the nail chooses automatically per the tone‑to‑school selection rule. |
| `quality_caliber` | object | no | Custom threshold per axis. Default: each axis pass threshold = 0.75. Sub‑fields: `coverage_threshold`, `visual_threshold`, `html_threshold`. |

### Outputs

| Field | Type | Description |
|---|---|---|
| `deck_html` | string (data URI) | The finished, self‑contained HTML file, encoded as a `data:text/html` URI so the caller can open it directly or inject it into a browser. |
| `deck_filename` | string | Suggested filename derived from the topic (no spaces, `.html` extension). |
| `quality_report` | object | Per‑axis scores and pass/fail verdicts. Sub‑fields: `coverage_score`, `visual_score`, `html_correctness_score`, `verdict` (overall `"pass"` when all three >= threshold). Each score is an array of `{ criterion, actual, threshold, result }`. |
| `envelope` | object | Ω3 provenance envelope: `produced_by`, `produced_for`, `source_intent`, `confidence`, `omissions` (array of `{ item, rationale }`), `produced_at` (ISO 8601), `expires_at` (ISO 8601, default +6 months). |

---

## Execution Steps

### Step 1: Parse the Brief (raw → structured)

1. Accept the `brief` object and the optional `style_override`.
2. Extract the **topic**, **audience** (or set default `"general_technical"` and flag the default in `omissions`), **length** (or derive: 1 slide per logical section of the topic, min 4 slides, cap 15), **tone** (or select via audience‑topic heuristic: technical audience + data topic → `"data_driven"`, general audience + new product → `"visionary"`, etc. – record selection with source `"inference"`).
3. If `source_material` is provided and has content objects, classify each by type and extract their content. If absent, add an omission entry: `{ item: "source_material", rationale: "No user‑provided source; generating content from topic alone" }`.
4. Produce a structured brief digest as JSON: `{ topic, audience, tone, length_slides, sources_present: boolean }`.

**State transition**: raw → structured

### Step 2: Build the Slide Outline (structured → scaffolded)

1. Apply **presentation narrative arc judgment rules** (seed material §1–§6):  
   - Write the single‑sentence takeaway for the deck.  
   - Budget one slide per two minutes of speaking time (`length_slides` determines total minutes: `length_slides × 2`). Overflow material goes to an appendix slide.  
   - For decision‑maker audiences: open with the decision being asked for. For unfamiliar audiences: open with context.  
2. Derive N logical sections from the topic. Assign one claim per slide. The slide title must state the claim, not a topic label.  
3. For each slide, reserve slots: `title`, `body_style` (prose, bullet list, comparison table, chart, diagram), and a note about what evidence from `source_material` (if any) anchors the claim.  
4. If any claim lacks evidence in the brief or source material, add that claim to the `omissions` list with rationale `"no supporting source; content generated from topic alone"`.  
5. Apply **Ω7 Skeleton‑Minimum**: enclose the outline in standard skeleton structure — Title slide, Agenda/Context slide, N body slides, optional References & Appendix slide. Any missing skeleton section must have an explicit omission declaration.

**State transition**: structured → scaffolded

### Step 3: Select Design Direction (scaffolded → design‑ready)

1. Read the declared `tone` (from brief or inferred in Step 1).
2. Apply the **tone‑to‑school selection rule** (material `a2097d43` §0):

| Tone | Design School |
|---|---|
| `"data_driven"` (dense data, executive decision) | Swiss Grid / International Style |
| `"teaching"` (technical teaching, documentation) | Editorial typography |
| `"visionary"` (vision, strategy, brand moment) | Minimalism with one accent |
| `"narrative"` (culture, reflection, narrative) | East‑Asian negative space |

Product‑launch/demo tone maps to Bold display + photographic; the nail applies it when `tone === "visionary"` and the source material includes at least one reference image.

3. For each slide in the outline, assign the **selected school** uniformly (no per‑slide mixing). Note the color palette (neutral ground + one main hue + one emphasis hue), the type scale, and the whitespace budget.
4. Generate the `<style>` block skeleton with CSS variables for the chosen palette and school defaults. The body stack follows the **font‑strategy rule** (material `0e536f4c` §6): a deliberate local font family (serif or distinctive display face) for titles, with the system‑UI sans as body fallback.
5. If `style_override` is provided, replace the automatic selection with the override values and record the override in the envelope metadata.

**State transition**: scaffolded → design‑ready (partial – only visual parameters; full design applied per slide in Step 4)

### Step 4: Write Slide Content (design‑ready → formed, per slid slide)

For each slide in the outline (iterative; repeat until all slides have content):

1. Write the **title** in the style prescribed by the copy voice positive paradigm (material `c6d40436` §1): assertive claim, gentle explanation, or topic label (dividers only). Ensure the skim test passes – reading all titles reconstructs the argument.
2. Write the **body text** following voice positives: plain and concrete, short sentences, numbers carry the sentence, honest hedging where limits exist. Apply the extended slop‑lexicon filter (material `c6d40436` §3): reject any word from the English or Chinese banned list; replace with the concrete mechanism it hides, or delete the sentence.
3. If the slide carries a **comparison, trend, composition, flow, or structure** (determined by body_style slot):
   - Build a **chart, diagram, or table** using the design‑school palette from Step 3.
   - Rules from material `a2097d43` §6 apply: chart junk (gridline noise, 3D shadows) removed; charts inherit the school palette.
   - All numbers inside the visual trace to `source_material` or to `inference` (if generated from the topic). The visual itself is **presentation craft**, not invention – it is allowed under the zero‑invention exemption.
4. Write the **speaker note** per material `fa79ba54`:
   - (a) Opening line for the slide – the claim in spoken form.
   - (b) Expansion of the claim with one concrete example or number **not on the slide**.
   - (c) Bridge sentence into the next slide.
   - Cap: max 140 words per note (1 minute at ~140 wpm). Write a time budget at top (`~45s`).
   - Mark pauses with `[pause]` after the key claim. Mark one emphasis phrase with CAPS at most.
   - If this is slide 8–10 out of N, include exactly one engagement device (direct question, show‑of‑hands, or “guess the number” beat).
   - Reject any note that is the slide text with “as you can see” prepended.
5. Insert every number and figure from source_material with an **inline evidence source** in the note so the speaker can answer “where is that from?”.
6. Mark the slide with an `envelope` attribute (JSON, not visible in the slide) containing `produced_for` (the audience), `source_intent` (the claim), `confidence` (a float 0–1 per material `fa79ba54` quality‑source calibration), and any omissions on that slide.
7. Reconcile per‑slide time budgets: after all slides have notes, sum the time budgets. If the total deviates from the deck’s stated duration by more than ±15%, cut or consolidate a slide.

**State transition**: scaffolded → formed (all slides populated)

### Step 5: Assemble the HTML (formed → finished)

1. Open an HTML string. Insert the `<style>` block from Step 3.
2. For each slide, open a `<section>` with a `data‑slide‑id` attribute, the `envelope` JSON in a `data‑envelope` attribute (escaped), and the selected design‑school as a CSS class (e.g., `class="swiss-grid"`).
3. Inside the `<section>`: 
   - Heading hierarchy: `<h1>` for the slide title.
   - Body: `<p>`, `<ul>`, `<ol>`, `<table>`, or a `<div class="chart-container">` as dictated by body_style.
   - Speaker notes: `<aside class="notes">` placed at the end of the section.
4. Apply **Ω10 Medium‑Mapping**:
   - Comparison data: → `<table>` (canonical medium for structured comparison).
   - Sequential process: → a `<div>` with CSS‑based numbered steps (since SVG is too heavy for static diagram and mermaid requires a JS runtime; the nail uses a CSS‑only step visual).
   - Code sample: → `<pre><code>` with inline syntax highlighting (a minimal set of spans for keywords, no external highlight library).
   - Prose narrative: → `<p>`.
5. Add keyboard navigation via an inline `<script>` block:
   - Arrow keys / Space → advance to next slide.
   - `N` → toggle speaker notes visibility (hide/show).
   - Visible slide counter in a fixed `#slide-counter` element.
6. Add print styles: `@media print` block sets each section to a new page, preserves background colors via `print‑color‑adjust: exact`.
7. Ensure the file is self‑contained: zero external requests, all CSS inline, images as data URIs (if any), font stack uses local‑only or embedded data‑URI subset.
8. Write the final HTML string and encode as a data URI.

**State transition**: formed → finished

### Step 6: Validate Output (Ω5 + Ω7 + Ω8 + acceptance criteria)

1. Run the three‑axis quality check:

| Axis | Criterion | How to measure | Pass threshold |
|---|---|---|---|
| **Coverage** | Brief completeness | Does the deck cover every logical section in the outline? Count sections in the outline vs. sections present in the HTML. | >= 0.75 of sections covered |
| **Visual consistency** | Design rules pass | No slide has a different palette/font from the selected school. No two schools mixed. Whitespace >= 25% of any slide. Chart junk absent. All text contrast >= 4.5:1 (spawn a contrast‑check sub‑step: parse the `<style>` block, extract foreground + background for body and accent colors, run the WCAG relative‑luminance formula; if any pair falls below 4.5:1, add a CSS override). | All school rules satisfied, contrast passes |
| **HTML correctness** | Self‑containment + nav + notes | (a) Zero external requests – parse the HTML for `src` / `href` attributes; if any points to an HTTP(S) URL, fail. (b) Keyboard navigation works – the inline script contains `keydown` listeners. (c) Speaker notes present per slide – `<aside class="notes">` exists in each `<section>`. (d) Slide counter element present. | All four sub‑checks pass |

2. If any axis drops below its threshold (default 0.75, or custom from `quality_caliber`), produce a quality report with the failing sub‑checks and suggest fixes (e.g., “add omitted section”, “increase font contrast”).
3. If all three axes pass, write the final quality report with `verdict: "pass"`.

**State transition**: finished → delivered (if pass) OR finished → loop back to Step 4 for repairs (max one repair loop; if still failing, fail hard with the quality report).

### Step 7: Package and Deliver

1. Collect the output HTML as a data URI.
2. Construct the Ω3 envelope:
   - `produced_by`: `"slide-deck-forge-nail"`
   - `produced_for`: audience value from Step 1 (or default)
   - `source_intent`: the topic
   - `confidence`: `min(mean(axis scores), mean(per‑slide envelope confidence))` – a single float between 0 and 1
   - `omissions`: the union of all per‑slide omissions and deck‑level omissions from Step 1 / Step 2
   - `produced_at`: current ISO timestamp
   - `expires_at`: `produced_at + 6 months`
3. Derive `deck_filename` from topic: lowercase, no spaces, `<topic-keywords>.html`.
4. Return the object: `{ deck_html, deck_filename, quality_report, envelope }`.

---

## Acceptance Criteria

Each criterion verifies the task outcome at the declared caliber and audience. Passing the criterion means the output satisfies the rule as measured.

| Criterion | How to Verify | Pass Condition |
|---|---|---|
| **AC‑1: Slide count matches brief length** | Count `<section>` elements in the output HTML. Compare to the `length_slides` value from Step 1. | Equal, or within ±1 for rounding if brief specified minutes. |
| **AC‑2: Every slide has one claim as title** | For each `<section>`, read the `<h1>` text. Apply skim test: reading all `<h1>` elements reconstructs a single coherent argument. | The argument reconstructed from titles matches the single‑sentence takeaway from Step 2. |
| **AC‑3: Speaker notes are present, not slide copy** | For each `<section>`, extract the `<aside class="notes">` text. Compute Jaccard similarity between the note and the slide body (token overlap / union). | Similarity < 0.40 (the note does not merely restate the slide). |
| **AC‑4: Speaker notes have time budget, bridge, evidence** | Parse the note: must contain a numeric time budget (`~Ns`), a bridge sentence (last sentence references the next slide by key word), and at least one inline evidence mention (e.g., “the Q3 number”, “the user interview”). | All three components present on >= 80% of slides. |
| **AC‑5: Zero external requests** | Run a no‑HTTP parser over the HTML string. Scan for `src`, `href`, `url()` (in CSS) pointing to `http://` or `https://`. | Zero matches. |
| **AC‑6: Keyboard navigation works** | Spawn a headless browser, feed the HTML, simulate ArrowRight and ArrowLeft key presses. Count the number of `current-slide` class transitions. | Both keys change the visible slide; the counter element updates. |
| **AC‑7: No banned copy appears** | Scan the slide body and note text against the English and Chinese slop‑lexicon list from material `c6d40436` §3. | Zero load‑bearing occurrences. (Banned words in code examples or quoted material are exempt.) |
| **AC‑8: Contrast meets WCAG AA** | Extract all foreground‑background color pairs from the CSS and the palette variables. Compute WCAG relative‑luminance contrast ratio for each pair. | All body‑text pairs >= 4.5:1; large‑text pairs >= 3:1 (per WCAG 1.4.3). |
| **AC‑9: Omissions are declared** | Check the envelope.omissions array. Every logical section that is absent from the deck must have a matching `item` string in the omission list. | `missing_sections ⊆ omissions.map(o=>o.item)`. |
| **AC‑10: Audience default is declared** | If no audience was provided, the envelope must contain `"audience_default_applied": true`. | Present when audience omitted; absent when audience provided. |

---

## Failure Handling & Escalation

| Failure Mode | Symptom | Handling |
|---|---|---|
| **Brief is empty or topic missing** | No `brief.topic` field | Return error: `{ "error": "Missing required field 'brief.topic'", "resolution": "Provide a one‑line topic" }`. |
| **Source material references exceed capacity** | More than 15 slides derived, or inlined data URIs push file size > 500 KB | Cap at 15 slides; move overflow to a second appendix slide with a note. File‑size: compress data‑URI images to JPEG at quality 0.7; still over? Abort with `{ "error": "File size budget exceeded", "suggestion": "Reduce image count in source material" }`. |
| **Quality check fails on one axis after repair loop** | `quality_report.verdict` would be `"fail"` | Return the failing quality report with `verdict: "failed"` and the `repaired` flag set to `true` (it was repaired once). Do not force deploy. |
| **Contrast check uncovers pair below 4.5:1** | A foreground‑background pair fails WCAG AA | Add an inline CSS override that adjusts the lighter color by shifting hue toward the palette’s neutral until contrast >= 4.5:1. Record the override in the envelope metadata as `contrast_adjustments`. |
| **Speaker note word count exceeds 140** | A note is longer than the cap | Trim the expansion sentence. If the note remains over 140 words after trimming (rare), split the slide into two and update the outline. |
| **No design school matches the inferred tone** | The tone string does not map to any school in the selection rule | Default to Swiss Grid (most neutral). Flag the default in `omissions`. |
| **Per‑slide time budgets do not reconcile with deck duration** | Sum of budgets deviates > 15% from stated length | Reassign time slivers (e.g., cut 5s from multiple notes) – never shrink a note below 40s. If one note is unreasonably long, flag the slide for consolidation in the next repair run. |

---

## Style & Voice

> This section is **required** because the nail produces human‑read deliverables (slide decks with spoken notes).  
> The following paradigm and prohibition list are distilled from the retrieved quality sources `c6d40436` (copy voice paradigm) and `a2097d43` (design direction anchors).  
> **Degradation note**: If the user‑provided `brief.source_material` does not include a concrete example of the target audience’s preferred vocabulary, the nail will rely solely on these generic rules. The user is encouraged to supply a style guide or sample deck for a more precise tone match.

### Positive Paradigm

#### 1. Slide Copy Is a Claim, Not a Label

Every slide title states the message in one of these forms (material `c6d40436` §1):

| Style | Example | When to Use |
|---|---|---|
| Assertive claim | “Caching cuts latency by 60 % on read‑heavy paths” | Data‑backed, decision‑oriented slides; executive audiences. |
| Gentle explanation | “How the cache decides what to keep” | Teaching or walkthrough slides; unfamiliar audience. |
| Tension / question | “Why did latency spike in July?” | Opening a problem section; drawing attention. |
| Topic label (dividers only) | “Q3 Results” | Section‑divider slides — NOT content slides. |

**Skim test**: reading all titles in sequence must reconstruct the deck’s single argument. If the test fails, rewrite.

#### 2. Body Copy Is Plain, Concrete, and Number‑Driven

- Name the actor, the action, and the object: “The worker retries twice, then gives up” — not “Retry mechanisms ensure robustness.”
- Short sentences, one idea each. Contractions allowed. No ceremony.
- Numbers carry the sentence: “3× faster on 10k rows” beats “dramatically faster.”
- Vary sentence length; never stack three parallel clauses (the most recognizable generated‑copy tell).
- Pronouns: “We decided / you can / this gives you” — collaborative person, never passive voice, never brochure third person.
- Honest hedging in the same sentence: “Works for CSV under 1 GB; untested beyond” — never bury limits in a footnote.

#### 3. Speaker Notes Are Spoken, Not Read

Per material `fa79ba54` §1–§2:
- A note is what the speaker says, not a copy of what the slide shows.
- One slide = one spoken beat: (a) opening line for the slide, (b) expansion with one concrete example or number not on the slide, (c) bridge sentence into the next slide.
- Expand top‑down: slide headline → why it matters to **this audience** → evidence → implication. Never expand sideways into material the deck does not cover.
- Each note names its evidence source in‑line so the speaker can answer “where is that from?” without slides.
- Cap at 140 words (1 minute at ~140 wpm); if over, move content to a backup slide.

#### 4. Design School Is Consistent per Deck

Per material `a2097d43` §0: commit to ONE school per artifact. The tone‑to‑school mapping is:

| Deck Tone | School |
|---|---|
| Data‑driven, executive decision | Swiss Grid (12‑column, one grotesk family, flush‑left ragged‑right, neutral ground + one accent ≤10% of surface) |
| Technical teaching | Editorial typography (serif display title, humanist body, 18–21 px, 60–70 char measure, hierarchy depth max 3) |
| Vision / strategy | Minimalism + one accent (one claim per surface, type jump ≥2×, whitespace ≥50%, 2 neutrals + 1 accent) |
| Culture / narrative | East‑Asian negative space (asymmetric balance, 50–70% whitespace, deep ink or warm paper, desaturated 2‑3 tone palette) |

No mixing per slide. Charts inherit the school palette.

#### 5. Visual Craft Under Self‑Containment

Per material `0e536f4c` and `a2097d43` §6:
- All visuals are built from data already in the brief or source material. Building a chart or diagram is presentation craft, not invention.
- Chart junk (gridline noise, 3D shadows) is removed.
- Charts use the selected palette; the accent color highlights the datum that carries the message.
- Images are inlined as data URIs; font stack is local‑only (serif or display for titles, system‑UI sans for body). File size cap 500 KB.

### Negative List (Banned Vocabulary)

These words are **banned as load‑bearing terms** in slide copy and speaker notes. If a banned word appears, replace it with the concrete mechanism it hides; if no concrete mechanism exists, delete the sentence entirely.

#### English

`synergy`, `leverage` (verb), `empower`, `holistic`, `cutting‑edge`, `seamless`, `robust` (unqualified), `game‑changing`, `revolutionary`, `unlock`, `elevate`, `streamline`, `delve`, `landscape` (figurative), `navigate` (figurative), `harness`, `foster`, `journey` (figurative), `best‑in‑class`, `world‑class`, `next‑generation`, `state‑of‑the‑art`, `transformative`.

#### Chinese (when writing bilingual decks)

赋能, 抓手, 闭环 (empty noun only), 沉淀 (verb, overused), 对齐 (non‑technical context), 颗粒度, 底层逻辑, 组合拳, 护城河 (non‑competitive‑analysis), 顶层设计, 全方位, 一站式, 极致, 重磅, 革命性, 颠覆性, 引爆, 助力, 深度融合, 全面提升, 强势打造.

**Replacement strategy**: each banned word hides a vague mechanism – name the mechanism.  
Example: “赋能销售团队” → “给销售看到库存余量” ; “seamless integration” → “one webhook, no polling”.

---

## Provenance

| Section | Source |
|---|---|
| Narrative arc judgment rules | [source: material `00000000-0000-4000-8000-000000000005`] §1–§6 |
| Speaker notes construction methodology | [source: material `fa79ba54-508e-4a35-bc65-b7d0c4ca5277`] §1–§5 |
| Copy voice positive paradigm | [source: material `c6d40436-84af-4e52-9228-8475760dbd11`] §1–§4 |
| Self‑contained HTML deck craft rules | [source: material `0e536f4c-cc23-4de7-8719-afec02a5702d`] §1–§8 |
| Design direction anchors with numeric parameters | [source: material `a2097d43-5444-4577-9510-cb9f6e7bd7d7`] §0–§6 |
| Execution Steps outline structure | [source: structural] – derived from the intent brief and the narrative arc material |
| Style & Voice section | [source: material `c6d40436` (paradigm + slop lexicon), material `a2097d43` (design school mapping), material `fa79ba54` (speaker notes voice); style degradation note: [source: structural] – generic rules; user is encouraged to supply a style guide for precision] |
| Acceptance Criteria design | [source: structural] – each criterion derives from a quality‑source rule (e.g., AC‑3 from `fa79ba54` §1, AC‑5 from `0e536f4c` §1, AC‑8 from `a2097d43` §6) |
| Failure handling scenarios | [source: structural] – common failure modes from the forge‑call context; each scenario traces to a quality‑source constraint (contrast -> `a2097d43` §6, file size -> `0e536f4c` §5, word count -> `fa79ba54` §2) |
| Envelope metadata structure | [source: structural] – follows Ω3/Ω6/Π1/Π2 boilerplate |