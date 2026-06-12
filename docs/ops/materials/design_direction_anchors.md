# Design direction anchors with numeric parameters (quality source, self-written)

> Self-written for the windborne yard (2026-06-12), closing diff-report gap W1/V2: public-domain
> design school anchors with NUMBERS (grid, whitespace, type scale, palette construction) plus a
> tone-to-school selection rule. Complements the school *catalogue* in design_philosophy_lib
> (released commercial the same day) -- that lib names directions; this lib parameterizes them.
> All schools below are public design systems; zero proprietary copy.

## 0. Selection rule (tone -> school)

| Deck/page tone | Pick | Why |
|---|---|---|
| Dense data, executive decision | Swiss grid / International Style | credibility lives in alignment and restraint |
| Technical teaching, documentation | Editorial typography | long-form readability, clear hierarchy |
| Vision, strategy, brand moment | Minimalism with one accent | one idea per surface amplifies stakes |
| Culture, reflection, narrative | East-Asian negative space | silence frames meaning |
| Product launch, demo | Bold display + photographic | energy without clutter |

Commit to ONE school per artifact; mixing schools per-slide is the strongest amateur tell.

## 1. Swiss grid (International Typographic Style)

- Grid: 12 columns, gutter 24-32px at 1280px canvas; every element snaps -- no optical centering.
- Type: one grotesk family; scale 1.25 ratio (e.g. 18/22.5/28/35/44); weights 400+700 only.
- Whitespace: outer margins >= 8% of canvas width; min 1/4 of any slide stays empty.
- Color: neutral ground (off-white or near-black), ONE functional accent; accent usage <= 10% of
  surface area, reserved for the datum that carries the message.
- Alignment: flush-left ragged-right; centered text only for single-line section dividers.

## 2. Editorial typography

- Type pairing: serif display for titles (optical size >= 28px), humanist sans or serif for body;
  body 18-21px, line-height 1.5-1.65, measure 60-70 characters.
- Hierarchy depth max 3 (title / lead / body); a 4th level means the page should split.
- Pull-quotes/key figures: 2.5-3x body size, set in the display face, max one per spread.
- Rules and hairlines (0.5-1px) separate strata; boxes and cards are a last resort.

## 3. Minimalism with one accent

- Per surface: one claim, one visual subject, optional one-line support -- nothing else.
- Type scale jump >= 2x between claim and support (e.g. 56px claim / 20px support).
- Whitespace >= 50% of surface; the empty area is the frame that makes the claim loud.
- Palette: 2 neutrals + 1 accent total; accent appears exactly where the eye must land.

## 4. East-Asian negative space (ma / liubai)

- Asymmetric balance: subject sits on a 1/3 line, weight balanced by emptiness, not by a second
  element; avoid mirror symmetry.
- Whitespace 50-70%; vertical rhythm from a consistent baseline step (e.g. 8px base unit).
- Color: deep ink or warm paper ground, desaturated 2-3 tone palette; saturation peaks <= 1 spot.
- Texture allowed (paper grain, ink edge) at <= 5% opacity; never as decoration over data.

## 5. Bold display + photographic

- Display type 64px+ as the compositional object; text overlaps or anchors to the image edge.
- Image: one full-bleed photograph per surface, single consistent grade/duotone across the set.
- Contrast guarantee: text sits on a >= 4.5:1 region -- add a graded scrim, never a gray box.
- Layout energy from diagonal or off-grid placement of ONE element; the rest stays on grid.

## 6. Cross-school floor rules (apply always)

- Body text never under 18px on projected surfaces; line width 60-70 characters.
- Background: neutral ground + one main hue + at most one emphasis hue.
- Charts inherit the school palette; chart junk (gridline noise, 3D, shadows) removed regardless
  of school.
