# ADR-001 - Use mermaid as the visual grammar for the windborne interaction set

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a3 (select_grammar_and_type)
**Decision ID**: ADR-001
**Diagram**: all 10 (container / event_flow / 4 sequences / 4 state machines)

## Context
The caller (`ddd_design_forge`, session windborne) already produces its L2 design diagrams in mermaid
(`diagrams/*.mmd`), and the windborne docs (`ARCHITECTURE.md`, `TECH_DESIGN.md`, `ENGINEERING_LOGIC.md`)
are markdown. The diagram set must be **embeddable in those markdown docs** and consistent with the
existing DDD artifacts so reviewers see one continuous visual language. `diagram_intent_record` hint =
mermaid; rendering_target = markdown_embed + svg_offline.

## Decision
`grammar_and_type_spec.visual_grammar = mermaid` for all 10 diagrams, with diagram_type chosen per
davila7 Decision Matrix:
- system/topology -> `flowchart` (container, event_flow)
- api/system interactions -> `sequenceDiagram` (recharge, forge, trade, webhook)
- state transitions -> `stateDiagram-v2` (order, payment, forge, reservation)

confidence = 0.85 (mermaid is the proven, consistent choice here; the only real risk is its known
renderer fragility, handled by ADR-003).

## Consequences
### Positive
- Zero-friction markdown embed; matches existing DDD `.mmd` files; reviewers diff one language.
- Renderer-verifiable offline (mermaid-cli) - we actually rendered all 10 to SVG.
### Negative
- mermaid layout control is weak (flowchart auto-layout); the ~20-node container and ~25-node event_flow
  are dense (see ADR-002 abstraction decision).
- mermaid's parser is fragile to certain label characters (mid-dot, semicolon) - mitigated by ADR-003.

## Alternatives Considered
| Alternative | Reject Reason |
|---|---|
| structurizr_dsl | C4-canonical and great for container/deployment, but not markdown-embeddable and the caller toolchain has no structurizr renderer; would fork the visual language from the existing DDD mermaid set |
| d2 | nicer styling/shapes, but a newer ecosystem not present in the windborne/NailForge toolchain; would not embed in markdown without a separate render step |
| plantuml | UML-canonical + ASCII export, but requires a Java runtime and is weaker at markdown embed |

## References
- diagram_landscape.relevant_standards: C4 Model, UML 2.5.1 (llm_inference, do_not_cite)
- caller existing diagrams: ddd_design_forge/output/windborne/diagrams/*.mmd (mermaid)
- failure_modes_detected: mid_dot_in_label, unescaped_special_chars (-> ADR-003)
