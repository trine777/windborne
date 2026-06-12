# Speaker notes construction methodology (quality source, self-written)

> Self-written for the windborne yard (2026-06-12), closing the confirm-supervisor gap report
> from forge ddc7acc8 (speaker notes construction methodology: narrative expansion, pacing cues,
> audience engagement). Public-domain presentation-coaching practice distilled into judgment
> rules; zero proprietary copy.

## 1. What a speaker note IS (and is not)

- A note is what the speaker SAYS, not a copy of what the slide SHOWS. If the note restates
  the slide verbatim, delete it and write the expansion instead.
- One slide = one spoken beat: a note carries (a) the opening line for the slide, (b) the
  expansion of the slide's claim with one concrete example or number not on the slide,
  (c) the bridge sentence into the next slide.
- Notes are written for the ear: short sentences, spoken rhythm, no nested clauses. Read it
  aloud once; if you stumble, rewrite.

## 2. Narrative expansion rules

- Expand top-down: slide headline -> why it matters to THIS audience -> evidence -> implication.
  Never expand sideways into material the deck does not cover.
- Each note names its evidence source in-line ("the Q3 number", "the user interview") so the
  speaker can answer "where is that from?" without slides.
- Cap: 40-90 spoken words per slide for a normal pace (~140 wpm); a 60-second slide budget
  means a hard ceiling of ~140 words. Past the cap, move content to a backup slide.

## 3. Pacing cues

- Mark pauses explicitly: `[pause]` after the slide's key claim, before the evidence.
- Mark emphasis with CAPS on at most one phrase per note; more than one means none.
- Front-load timing: write the per-slide time budget at the top of the note (`~45s`). The
  total must reconcile with the deck's stated length; if it does not, cut slides, not pace.
- Transitions are part of pacing: the LAST sentence of slide N's note is the setup for
  slide N+1; never start a note cold with "So, next slide".

## 4. Audience engagement

- Per 8-10 slides include exactly one engagement device: a direct question, a show-of-hands,
  or a "guess the number before I reveal it" beat. More is theater; zero is a lecture.
- Address the audience's job, not the room: "what this means for your on-call rotation",
  not "what this means for engineering as a discipline".
- Anticipate the top objection per section and plant its answer in a note ("if you are
  thinking X, the data on the next slide covers it").

## 5. Failure smells (reject the note when...)

- The note is the slide text with "as you can see" prepended.
- The note exceeds the slide's time budget when read aloud at 140 wpm.
- A note ends without a bridge and the next note starts without a hook.
- Engagement devices cluster in the opening and vanish after slide 3.
