# windborne Interaction Logic Diagram Set - Unified Legend

> medium = markdown_table. Applies to all 10 diagrams in `raw_source/`.
> Grammar = mermaid (v10/v11). Renderer-verified with `@mermaid-js/mermaid-cli@11.15.0` (all 10 render to SVG).
> Hard rule honored: **no U+00B7 mid-dot in any rendered label** (a6 failure_guard, NailForge known break 2026-05-27).

## Edge types (interaction semantics)

| Symbol | Mermaid syntax | Meaning | Applies to |
|---|---|---|---|
| solid arrow | `-->` (flowchart) / `->>` (sequence) | **REST sync** - synchronous request/response, caller blocks | container, all sequences |
| dotted arrow | `-.->` (flowchart) / `-->>` (sequence) | **NATS async event** - durable pub/sub over JetStream, at-least-once | container, event_flow, all sequences |
| thick arrow | `==>` | **ACL port** - anticorruption-layer adapter call to an external system | container, event_flow |
| plain line | `---` | **owns datastore** - service owns this Postgres database | container |
| cross arrow | `--x` / `--xWK` | **lost / dropped** - message never arrives (crash, drop) | seq_forge (worker crash) |
| state arrow | `-->` with `:` label | **transition** - state change with trigger/event label | all state machines |

## Node types

| Symbol | Shape | Meaning | Applies to |
|---|---|---|---|
| red fill | rectangle | **core** subdomain BC (Account, Payment, Forge) | container, event_flow |
| blue fill | rectangle | **supporting** BC (Commerce, Entitlement, Discovery) | container |
| grey fill | rectangle | **edge / stateless** (Web client, Gateway) | container |
| green fill | cylinder | **datastore** (per-service Postgres) | container |
| green fill | rectangle | **outbox seam** (transactional outbox) | event_flow |
| yellow fill | hexagon `{{ }}` | **message bus** (NATS JetStream) | container, event_flow |
| yellow fill | stadium `([ ])` | **topic / subject** (NATS subject) | event_flow |
| dashed border | rectangle | **external system** (V免签, BTCPay, Memory, World-Model, MinIO) | container, event_flow |
| actor | stick figure | **human actor** (User, Buyer) | all sequences |
| `[ACL] X` participant | rectangle | **anticorruption port** boundary (RecallPort, RerankPort) | seq_trade |

## Color coding inside sequence diagrams

| Background | Meaning |
|---|---|
| blue `rect rgb(232,240,254)` | **happy path** (normal flow) |
| red `rect rgb(253,226,226)` | **failure / timeout / reject path** (the review focus) |
| green `rect rgb(232,251,232)` | publish/index phase |
| orange `rect rgb(253,244,232)` | purchase saga phase |

> Color is **never the sole semantic carrier** (Omega10 / color_only_semantics guard): every failure block also has a red `FAILURE/REJECT/TIMEOUT Fn` label and a `GAP-x` note where an interaction is missing. Read the labels, not the colors.

## GAP markers

`GAP-Q / GAP-R / GAP-S / GAP-T / GAP-U / GAP-V / GAP-W / GAP-X / GAP-Y` notes embedded in the diagrams flag
interactions that are **referenced or implied but not fully specified** in the L1/L2 inputs. Each maps to an
entry in `MISSING_INTERACTIONS.md` (the human-review artifact).
