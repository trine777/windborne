# ADR-002 - Abstraction level = container/interaction; split sagas into 4 sequences; failure-first

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (design_semantic_layer)
**Decision ID**: ADR-002
**Diagram**: all 10

## Context
The review goal is explicitly "spot MISSING interaction logic (failure / compensation / timeout / cross-service
event wiring / state transitions)". That goal drives the abstraction level and how the set is partitioned.
The L2 DDD already has happy-path sequences (`event_flow.mmd`, `trade_flow.mmd`); they are not enough because
they omit failure edges. Audience = architect (topology) + engineer (sequences/states). Node budget default = 15.

## Decision
- `semantic_constraint = informal` (the set mixes C4-container topology + UML sequence + UML state; it is not a
  single pure C4 or UML model). `abstraction_level`: container/interaction level - NO class-level detail
  (that lives in the DDD `aggregates.mmd`), NO deployment detail (out of scope here).
- **Split by saga**: one sequence per saga (recharge / forge / trade / webhook) instead of one giant sequence,
  to keep each within readable budget while showing all failure paths.
- **Failure-first authoring**: every sequence must contain explicit red failure/timeout/reject blocks and `GAP-x`
  notes; a sequence that is only happy-path is treated as incomplete for this purpose.
- Two overview diagrams (container, event_flow) intentionally exceed the 15-node budget (~20 and ~25) because the
  whole-topology view is the point; sequences and states stay small.

confidence = 0.80.

## Consequences
### Positive
- Failure/timeout paths are visible, which is the entire deliverable; gaps surface as missing edges + GAP notes.
- Per-saga split keeps each sequence legible despite many failure branches.
### Negative
- Two overview diagrams are dense (over budget) - accepted, flagged in failure_guard_report as a conscious omission.
- `informal` constraint means no automatic C4/UML conformance check; mitigated by the explicit legend + edge typing.

## Alternatives Considered
| Alternative | Reject Reason |
|---|---|
| one single mega-sequence covering all sagas | would blow the node/message budget, become unreadable, and bury the failure paths |
| pure C4 (context+container+component) only | C4 is structural; it cannot express the failure/timeout/compensation *behavior* that is the review target |
| reuse the DDD happy-path sequences as-is | they omit exactly the failure/compensation/timeout edges we must surface |

## References
- diagram_intent_record.source_intent: surface missing interaction logic
- caller inputs: design_doc.md §1 (2 sagas), design_doc_delta_v2.md §5 (trade saga), TECH_DESIGN §4-5
- abstraction_level audience_mapping: architect->container_l2, engineer->component_l3
