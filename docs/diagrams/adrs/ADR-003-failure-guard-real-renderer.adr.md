# ADR-003 - Failure guard: real-renderer validation, not static scan only

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a6 (design_failure_guard) + a7 (self_audit)
**Decision ID**: ADR-003
**Diagram**: all 10

## Context
The organ_nail mandates the mid-dot (U+00B7) scan above all (NailForge real break 2026-05-27). The S0.1
failure_guard ships only a static regex scan for the 10 canonical failure modes. mermaid-cli was found
available in this environment, so a7 could run the **actual renderer** as an external verifier (Pi3).

## Decision
Run two layers of guard:
1. **Static scan** for U+00B7 in renderable (non-`%%`) label lines -> must be 0 before assembly.
2. **Real-renderer pass**: render every `.mmd` with `@mermaid-js/mermaid-cli@11.15.0` to SVG; any parse
   failure blocks the bundle (a8 reject-if-unsanitized).

The renderer pass caught a failure mode NOT in the canonical 10: **`;` semicolon inside a sequence/state
label** is parsed as a statement separator and breaks rendering (broke 5 of 10 files). Also CJK in unquoted
sequence/state labels was fragile. Both were sanitized (`;` -> `-`/`then`/`/`; `V免签` -> `Vmianqian` outside
quoted node labels). All 10 then rendered.

confidence = 0.88 (the renderer is ground truth; this is the strongest available a7 verification).

## Consequences
### Positive
- mid_dot_in_label: provably ABSENT (final scan = 0).
- All 10 diagrams provably render (10 SVGs produced) - renderer_compatibility_verified = pass, not claimed.
- Discovered a real new failure mode (semicolon) to feed back into the family for v0.2.
### Negative
- The static-only S0.1 guard would have shipped 5 broken diagrams; this depended on mmdc being present.
  Where mmdc is absent, the guard degrades to static scan (weaker) - recorded as a residual risk.

## Alternatives Considered
| Alternative | Reject Reason |
|---|---|
| static regex scan only (S0.1 default) | would NOT catch the semicolon break or fragile-CJK; 5 diagrams would have shipped broken |
| skip rendering, trust the author | violates the whole point of the failure_guard; NailForge already burned once on mid-dot |
| quote every label to neutralize special chars | works for some, but quoting interacts badly with `<br/>` and mixed content; targeted sanitize + real render is more reliable |

## References
- failure_modes_detected: mid_dot_in_label (critical), unescaped_special_chars/semicolon (critical), + 8 canonical
- external verifier: @mermaid-js/mermaid-cli@11.15.0 (Pi3 satisfied - real render, not do_not_cite)
- see failure_guard_report.md for the full scan table and the v0.2 recommendation
