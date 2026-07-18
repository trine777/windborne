package forgeworker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"

	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/objectstore"
)

// DeepSeek V4 price cards (USD per 1M tokens), used for cost_usd
// accounting. Keep these model-aware: Flash and Pro differ materially.
const priceCardAsOf = "2026-07-16"

type modelPriceCard struct {
	inputMissPerM float64
	inputHitPerM  float64
	outputPerM    float64
}

var deepSeekPriceCards = map[string]modelPriceCard{
	"deepseek-v4-flash": {inputMissPerM: 0.14, inputHitPerM: 0.0028, outputPerM: 0.28},
	"deepseek-v4-pro":   {inputMissPerM: 0.435, inputHitPerM: 0.003625, outputPerM: 0.87},
	// Legacy aliases point to V4 Flash until their 2026-07-24 retirement.
	"deepseek-chat":     {inputMissPerM: 0.14, inputHitPerM: 0.0028, outputPerM: 0.28},
	"deepseek-reasoner": {inputMissPerM: 0.14, inputHitPerM: 0.0028, outputPerM: 0.28},
}

type PipelineConfig struct {
	Model                string
	AtomMaxTokens        int
	ForgeTokenBudget     int // L1 budget for paid forges
	FreeForgeTokenBudget int // L1 budget for free forges
	MaxReforge           int // fire<->earth loop ceiling (R5)
	VoidEnabled          bool
	ArtifactBucketPrefix string // defaults to "skills"
	// ClarifyEnabled gates the intent-clarification routing (forge-0008
	// §B); ClarifyMaxRounds caps how many times one forge may pause for
	// the owner before it proceeds with the intent as-is.
	ClarifyEnabled   bool
	ClarifyMaxRounds int
	// MaterialLimit is the per-query yard retrieval depth (top-N after RRF
	// fusion; the service caps it at 20). 0 -> defaultMaterialLimit.
	MaterialLimit int
	// AutoAdjustMax caps the pre-charge auto-retrieval-adjust inner loop
	// (forge_order_loop_spec §8.3.2): when confirm judges the yard ore
	// insufficient, the worker re-tries materials->confirm with more
	// effortful retrieval up to this many extra rounds before it
	// fail_releases at zero charge. 0 (default in unit doubles) keeps the
	// historical one-shot behavior.
	AutoAdjustMax int
	// DecompEnabled gates the decomposition tier billing + selection gate
	// (forge_order_loop_spec §13.4): when on, a decompose node runs before
	// fire to propose N independent SKILL packages, the billed tier
	// ladders on N, and N>PackagesPerUnit raises a selection gate before
	// any extra reservation is placed. Off (default in unit doubles) keeps
	// the legacy single-500 flow with no decompose node.
	DecompEnabled         bool
	DecompPackagesPerUnit int // packages per 500 unit (0 -> 5)
	DecompMaxUnits        int // tier cap (0 -> 3 = 1500 ceiling)
	// GranularityLintEnabled gates the deterministic atomic-granularity
	// advisory (forge_order_loop_spec §A-atomism B): when on, an over-coarse
	// SKILL.md execution-steps section is recorded for observability but does
	// not reject the fire attempt or consume a reforge round. Package, symbol
	// and theory-conformance violations remain hard gates. Default false in
	// unit doubles keeps legacy traces; the worker enables it from
	// FORGE_GRANULARITY_LINT (default true).
	GranularityLintEnabled bool
	// FireAtomicEnabled gates the multi-step atomic fire (站主 2026-06-15
	// 火升级:不一次喷):when on, fire is plan -> per-atom emit -> assemble
	// (fire_atomic.go) instead of one llmPhase call, so the nail is forged
	// atom-by-atom and the atom plan is deterministically granularity-linted
	// (computable). Off (default) keeps the legacy single-shot fire.
	// FirePlanRetry caps the fire-plan self-replan rounds when the structured
	// atom plan fails the granularity lint (0 -> 2).
	FireAtomicEnabled bool
	FirePlanRetry     int
	// DagLintEnabled gates the deterministic DAG lint (火升级第3层): when on,
	// fire must also emit dag.yaml (the executable composition chaining the
	// Execution Steps as modules) and it is rejected unless well-formed
	// (daglint.go). Off (default) keeps the prose-only package.
	DagLintEnabled bool
}

// Pipeline executes a single forge job end-to-end. It is stateless across
// jobs; redelivery recovery is driven entirely by the control plane
// billing-state (worker has no own checkpoint store in v0.2).
type Pipeline struct {
	LLM     DeepSeekClient
	Control ControlPlane
	Store   objectstore.Store
	Metrics *Metrics
	Logger  *slog.Logger
	Cfg     PipelineConfig
	// Tier0 is the resident theory+manual layer loaded once at startup
	// (FORGE_RUNTIME §3): every LLM call's system prompt starts with it.
	Tier0 Tier0
}

// run-scoped state for one forge job execution.
type run struct {
	forgeID     string
	accountID   string
	intentBrief string
	kind        string // paid|free
	seq         int
	tokensSpent int // raw prompt+completion sum (observability truth)
	budgetSpent int // cache-discounted Billable() sum (R4 L1 gate)
	costUSD     float64
	fireCalls   int // 原子 fire 累计子调用数(跨回炼);超 maxFireCalls 触发诊断熔断
	// attachCtx is the rendered user-attachment prompt block (forge-0008
	// §A); attachProv is the per-attachment provenance recorded in the
	// nail manifest so user-brought ore is never silently absorbed.
	attachCtx  string
	attachProv []map[string]any
	// suppliedOre is true when the user brought at least one
	// machine-readable (text-kind, non-empty) attachment: under the
	// transformer paradigm that attachment IS supplied ore (the upgrade
	// case = the mother nail itself, forge_order_loop_spec §8.3 route 2).
	// It gates the upgrade-with-attachment exemption from a false
	// insufficient_materials reject (a binary-only attachment the smith
	// cannot read does NOT count -- it cannot be transformed).
	suppliedOre bool
	// clarifyCtx folds the owner's answered clarify turns into the forge
	// context; clarifyRounds is how many turns were already settled.
	clarifyCtx    string
	clarifyRounds int
	// failDetail carries a human-facing explanation surfaced on the
	// terminal fail report's summary (forge_order_loop_spec §A-2): the
	// escalate->abort path stores the last earth critique here so the
	// failure tells the owner WHY the forge was rejected instead of a bare
	// "needs manual arbitration".
	failDetail string
	// decompScope is the decomposition node's kept-package list folded into
	// the fire context (forge_order_loop_spec §13.4) so the forged package
	// covers exactly the owner-approved independent sub-skills.
	decompScope string
}

// clarifyRoundSeqStride is the phase_seq block reserved per clarify round
// so re-runs after a clarify answer never collide with or fall below the
// prior round's sequence (forge-0008 §B). A single run -- worst case a
// full fire<->earth reforge loop -- emits well under this many steps.
const clarifyRoundSeqStride = 1000

// errJobConcluded marks paths where the job reached a terminal state and the
// message should be acked without retry.
var errJobConcluded = errors.New("job concluded")

// Run processes one forge.jobs message. A nil return means the message can
// be acked; an error requests redelivery.
func (p *Pipeline) Run(ctx context.Context, msg events.ForgeJobMessage) error {
	log := p.Logger.With(slog.String("forge_id", msg.ForgeID), slog.String("account_id", msg.AccountID))

	// Redelivery recovery (SCOPE §3.7 invariant): rebuild from control-plane
	// billing truth before spending tokens.
	bs, err := p.Control.BillingState(ctx, msg.ForgeID)
	if err != nil {
		return fmt.Errorf("billing-state preflight: %w", err)
	}
	switch bs.State {
	case "reserved":
		// normal path
	case "committed":
		log.Info("redelivery after commit; skipping (skill landing owned by control plane)")
		return nil
	case "released":
		log.Info("redelivery after release; job already concluded")
		return nil
	default: // none: watchdog owns resolution, never forge unbilled work
		log.Warn("job without reservation; dropping", slog.String("billing_state", bs.State))
		return nil
	}

	r := &run{
		forgeID:     msg.ForgeID,
		accountID:   msg.AccountID,
		intentBrief: msg.IntentBrief,
		kind:        bs.Kind,
	}
	if r.kind == "" {
		r.kind = "paid"
	}

	err = p.forge(ctx, r, log)
	p.Metrics.ForgeConcluded(r.costUSD, r.tokensSpent)
	if errors.Is(err, errJobConcluded) {
		return nil
	}
	return err
}

func (p *Pipeline) forge(ctx context.Context, r *run, log *slog.Logger) error {
	// Load intake context (forge-0008): user-brought attachments become an
	// extra user-intent-class source + manifest provenance; answered
	// clarify turns fold into the forge context. Both are best-effort
	// reads -- an intake fetch failure must not strand a paid reservation,
	// so the forge proceeds without them.
	p.loadIntake(ctx, r, log)

	// Phase-seq must advance monotonically ACROSS clarify re-runs: the
	// control plane drops any phase callback whose seq is below the highest
	// already recorded (out-of-order guard). A fresh run after a clarify
	// answer therefore starts above the prior round's sequence, so its
	// wind/materials/confirm callbacks (and their completion flags) are not
	// swallowed (forge-0008 §B). Each round reserves a stride comfortably
	// above the step count any single run -- including fire<->earth reforge
	// loops -- can emit.
	r.seq = r.clarifyRounds * clarifyRoundSeqStride

	// wind: intent (+attachments +clarify answers) -> forge spec.
	windOut, err := p.llmPhase(ctx, r, "wind", "clarifying", "", p.windPrompt(r))
	if err != nil {
		return p.fail(ctx, r, "wind", "clarifying", "wind_failed", err, log)
	}

	// materials: RAG retrieval from the materials yard (ore never comes
	// from thin air). A retrieval API error requests redelivery. Whether
	// the ore SUFFICES is not judged here: that routing verdict belongs to
	// the confirm supervisor (manual is the rulebook, the LLM is the
	// router, Go only executes -- forge_order_loop_spec §8.1/§8.3).
	hits, err := p.retrieveMaterials(ctx, materialQuery(windOut, r.intentBrief))
	if err != nil {
		return fmt.Errorf("materials retrieval: %w", err)
	}
	materialsCtx := renderMaterials(hits)
	if err := p.report(ctx, r, PhaseReport{Phase: "clarifying", Node: "materials", State: "ok",
		Flag: FlagMaterialsRetrieved, Summary: map[string]any{"hits": len(hits), "material_ids": hitIDs(hits)}}); err != nil {
		return err
	}

	// Intent-clarify gate (forge-0008 §B): with the intent, draft spec and
	// preliminary ore in hand, the LLM decides whether the intent is too
	// ambiguous/incomplete to forge. If so -- and a clarify round remains
	// -- the worker pauses the forge for the owner (reservation held, ZERO
	// charge) and returns; the owner's answer re-enqueues from wind. A
	// clear intent never pauses (the verdict defaults to no-clarify), so
	// the one-shot path is preserved.
	if paused, err := p.maybeClarify(ctx, r, windOut, materialsCtx, log); err != nil {
		return err
	} else if paused {
		return errJobConcluded
	}

	// confirm + auto-adjust inner loop (forge_order_loop_spec §8.3.2): the
	// supervisor agent (judge-only) approves the forge plan before any
	// charged work starts (验令台·订单审核 position), judges materials
	// sufficiency (溯料台 duty, §8.2) and reranks the retrieved ore (§9.6).
	// When it judges the yard ore insufficient -- and the attachment
	// exemption does not apply -- the worker does NOT immediately reject:
	// still pre-charge (reservation held, ZERO billing), it re-tries the
	// materials->confirm pair with more effortful retrieval (a wider top-N
	// and gap-targeted, category-aware searches unioned into the ore set)
	// up to AutoAdjustMax extra rounds. This only widens retrieval EFFORT;
	// it never relaxes the materials_sufficient judgement -- exhausting the
	// loop while still insufficient (and with no readable attachment) holds
	// the floor and fail_releases at zero charge. The whole loop runs
	// before reserve, so no extra billing is possible; it adds retrieval
	// round-trips, never new LLM calls beyond the re-confirm itself, so it
	// cannot prematurely trip the post-fire token-budget gate.
	var verdict planVerdict
	var materialsSufficient, attachmentExempt bool
	var selected []MaterialHit
	var selectionApplied bool
	for attempt := 0; ; attempt++ {
		confirmOut, confirmTok, err := p.llmCall(ctx, r, "confirm", "clarifying", p.confirmPrompt(r, windOut, materialsCtx))
		if err != nil {
			return p.fail(ctx, r, "confirm", "clarifying", "confirm_failed", err, log)
		}
		verdict, err = parsePlanVerdict(confirmOut)
		if err != nil {
			return p.fail(ctx, r, "confirm", "clarifying", "confirm_invalid_verdict", err, log)
		}
		// Upgrade-with-attachment exemption (forge_order_loop_spec §8.3
		// route 2): a substantive user attachment IS supplied ore -- in the
		// upgrade case it carries the mother nail itself. When the
		// supervisor judges the YARD ore insufficient but the user brought
		// readable ore of their own, the request is not forging from thin
		// air, so do not hard-reject it as insufficient_materials (this also
		// absorbs the mother nail's dangling self-references to material ids
		// absent from THIS yard -- a historical provenance note, not a
		// current gap). The plan-coherence verdict (confirmed) is NOT
		// exempted, and with no readable attachment the floor holds: no
		// supplied ore + insufficient yard = still reject. The exemption is
		// checked BEFORE auto-adjust so a user-supplied-ore upgrade never
		// burns retrieval rounds it does not need.
		materialsSufficient = verdict.MaterialsSufficient
		attachmentExempt = false
		if !materialsSufficient && r.suppliedOre {
			materialsSufficient = true
			attachmentExempt = true
			log.Info("insufficient-materials reject exempted: user brought readable ore (upgrade-with-attachment, §8.3 route 2)",
				slog.Int("yard_gaps", len(verdict.MissingMaterials)))
		}
		confirmFlag := ""
		if verdict.Confirmed && materialsSufficient {
			confirmFlag = FlagPlanConfirmed
		}
		// Rerank (lenient): inject only the supervisor-selected ore
		// downstream; a missing/empty/unmatched selection keeps the full
		// retrieval set so older verdict shapes keep flowing (§9.6).
		selected, selectionApplied = selectHits(hits, verdict.SelectedMaterials)
		summary := map[string]any{"confirmed": verdict.Confirmed,
			"materials_sufficient": materialsSufficient}
		if attempt > 0 {
			summary["auto_adjust_attempt"] = attempt
			summary["material_hits"] = len(hits)
		}
		if attachmentExempt {
			// Surface the override for ops trace: the supervisor said the
			// yard was short but the user-supplied ore covered it.
			summary["yard_materials_sufficient"] = verdict.MaterialsSufficient
			summary["attachment_ore_exempt"] = true
		}
		if len(verdict.MissingMaterials) > 0 {
			summary["missing_materials"] = verdict.MissingMaterials
		}
		if len(verdict.MaterialGaps) > 0 {
			summary["material_gaps"] = len(verdict.MaterialGaps)
		}
		if selectionApplied {
			summary["selected_material_ids"] = hitIDs(selected)
		}
		if err := p.okAndGate(ctx, r, "confirm", "clarifying", confirmFlag, confirmTok, summary); err != nil {
			return p.fail(ctx, r, "confirm", "clarifying", "confirm_failed", err, log)
		}
		if materialsSufficient || attempt >= p.Cfg.AutoAdjustMax {
			break
		}
		// Auto-adjust round: widen retrieval EFFORT for the named gaps and
		// union the new ore into the set, then re-confirm. A round that
		// finds no new ore still re-confirms (the verdict shape is the
		// router's call), bounded by AutoAdjustMax.
		more := p.retrieveForGaps(ctx, r, verdict, log)
		var added int
		hits, added = mergeHits(hits, more)
		materialsCtx = renderMaterials(hits)
		if err := p.report(ctx, r, PhaseReport{Phase: "clarifying", Node: "materials", State: "ok",
			Flag: FlagMaterialsRetrieved, Summary: map[string]any{
				"hits": len(hits), "material_ids": hitIDs(hits),
				"auto_adjust_attempt": attempt + 1, "auto_adjust_new_ore": added,
				"lever": "gap_targeted_recall", "material_limit": p.materialLimit()}}); err != nil {
			return err
		}
		log.Info("confirm judged ore insufficient; auto-adjusting retrieval before charge",
			slog.Int("auto_adjust_attempt", attempt+1), slog.Int("new_ore", added),
			slog.Int("total_ore", len(hits)))
	}
	// Downstream fire/earth see only the supervisor-selected ore (§9.6).
	if selectionApplied {
		materialsCtx = renderMaterials(selected)
	}
	// Quality-source supply loop (forge_order_loop_spec §10.2): land the
	// supervisor's gap report -- on BOTH paths (approved forges name the
	// quality-limiting gaps; insufficient rejects fold missing_materials
	// into the same ticket pool). Fire-and-forget: failures WARN only.
	p.reportMaterialGaps(ctx, r, verdict, log)
	// Insufficient ore outranks a plan reject (§8.3: re-ore before
	// re-planning); both paths release with 0 charged. The exemption and
	// auto-adjust loop above have already cleared the false-negative cases,
	// so a reject here means the yard was short, auto-adjust could not close
	// the gap AND the user brought no readable ore -- a genuine
	// from-thin-air request (the "矿很重要，不能凭空生产" floor).
	if !materialsSufficient {
		return p.fail(ctx, r, "confirm", "clarifying", "insufficient_materials",
			fmt.Errorf("supervisor judged the yard ore insufficient to forge after auto-adjust; missing: %s",
				strings.Join(verdict.MissingMaterials, "; ")), log)
	}
	if !verdict.Confirmed {
		return p.fail(ctx, r, "confirm", "clarifying", "plan_rejected",
			errors.New("supervisor rejected the forge plan"), log)
	}

	// Decomposition tier billing + selection gate (forge_order_loop_spec
	// §13.4): propose the N independent SKILL packages, ladder the billed
	// tier on N, and -- when N exceeds the per-tier ceiling -- pause for the
	// owner to pick the tier or trim a subset BEFORE any extra reservation
	// is placed or billing commits. A paused gate acks the message; the
	// owner's decision re-enqueues from wind.
	if paused, scope, derr := p.maybeDecompose(ctx, r, windOut, log); derr != nil {
		return derr
	} else if paused {
		return errJobConcluded
	} else {
		r.decompScope = scope
	}

	// reserve guard already passed at acceptance; record the node so the
	// node trace is complete.
	if err := p.report(ctx, r, PhaseReport{Phase: "forging", Node: "reserve", State: "ok",
		Summary: map[string]any{"billing_state": "reserved", "kind": r.kind}}); err != nil {
		return err
	}

	// fire <-> earth reforge loop (R5: "earth 审查不过带 critique 回炼" --
	// the rejection critique feeds the next fire attempt).
	var fireOut string
	var pkg *nailPackage
	passed := false
	critique := ""
	var critiqueHistory []string
	lastFailureFingerprint := ""
	repeatedFailure := 0
	escalateReason := "max_reforge_exhausted"
	lastRejectedNode := "lint"
	for attempt := 0; attempt <= p.Cfg.MaxReforge; attempt++ {
		if p.Cfg.FireAtomicEnabled {
			// 火升级:不一次喷——plan → 逐原子产出 → 组装(fire_atomic.go)。
			fireOut, err = p.fireAtomic(ctx, r, windOut, materialsCtx, attempt, critique, log)
		} else {
			fireOut, err = p.llmPhase(ctx, r, "fire", "forging", FlagForged, p.firePrompt(r, windOut, materialsCtx, attempt, critique, fireOut))
		}
		if err != nil {
			return p.fail(ctx, r, "fire", "forging", "fire_failed", err, log)
		}
		// Deterministic package-structure lint (forge_order_loop_spec
		// §11.4): the nail is a multi-file package; a missing mandatory
		// file (SKILL.md / AGENTS.md) or unsafe path is a known-bad
		// artifact -- reject the attempt without spending earth tokens,
		// reforge semantics identical to an earth rejection.
		parsed, parseViolations := parsePackage(fireOut)
		pathRepairs := normalizeMandatoryPackagePaths(parsed)
		agentContractRepairs := normalizeAgentAcceptanceSelfCheck(parsed)
		if pathRepairs > 0 || agentContractRepairs > 0 {
			fireOut = renderPackage(parsed)
		}
		// All deterministic gates run on ONE fire output and reforge ONCE with
		// the COMBINED critique. Reforging per-gate (each !Passed -> continue)
		// burned a separate MaxReforge attempt per gate, so the 4-gate stack
		// (package/symbol/conformance/DAG, formerly granularity too) routinely exhausted the
		// budget before earth even ran -> spurious fire_failed. Combining keeps
		// every fire attempt productive (one round fixes all flagged issues).
		var lintCritiques []string
		granularityAdvisory := false
		granularityFindingCount := 0
		lintSummary := map[string]any{"passed": true}
		if pathRepairs > 0 {
			lintSummary["package_path_repairs"] = pathRepairs
		}
		if agentContractRepairs > 0 {
			lintSummary["agent_contract_repairs"] = agentContractRepairs
			log.Info("normalized missing AGENTS.md acceptance self-check",
				slog.Int("repairs", agentContractRepairs))
		}
		if violations := validatePackage(parsed, parseViolations); len(violations) > 0 {
			// Structural break: the content lints need a valid package, so on a
			// malformed package reforge on the package critique alone.
			lintCritiques = append(lintCritiques, packageCritique(violations))
			lintSummary["package_violations"] = violations
		} else {
			skillMD, _ := parsed.get(PackageEntry)
			if normalized, repairs := normalizeA2Transforms(skillMD); repairs > 0 {
				parsed.add(PackageEntry, normalized)
				fireOut = renderPackage(parsed)
				skillMD = normalized
				lintSummary["a2_transform_repairs"] = repairs
				log.Info("normalized A2 transform tags", slog.Int("attempt", attempt), slog.Int("repairs", repairs))
			}
			if lint := lintSymbolCoverage(parsed.concat()); !lint.Passed() {
				lintCritiques = append(lintCritiques, lint.Critique())
				lintSummary["missing_symbols"] = lint.Missing
			}
			if p.Cfg.GranularityLintEnabled {
				if glint := lintGranularity(skillMD); !glint.Passed() {
					// Granularity is intentionally a weak constraint: retain the
					// deterministic finding, but never spend a reforge attempt on
					// it. The generator and earth auditor may use it as improvement
					// guidance while hard gates remain independently enforceable.
					granularityAdvisory = true
					granularityFindingCount = len(glint.Coarse)
					lintSummary["coarse_steps"] = glint.Coarse
					lintSummary["granularity_severity"] = "advisory"
					lintSummary["granularity_advice"] = glint.Critique()
				}
			}
			// Theory syntax and A2/A3/A5 semantics are hard gates independent
			// of the advisory granularity switch. Run both before spending an
			// earth call and return every computable defect in one critique.
			if clint := lintTheoryConformance(skillMD); !clint.Passed() {
				lintCritiques = append(lintCritiques, clint.Critique())
				lintSummary["non_conformant_steps"] = clint.NonConformant
			}
			if slint := lintTheorySemantics(skillMD); !slint.Passed() {
				lintCritiques = append(lintCritiques, slint.Critique())
				lintSummary["semantic_violations"] = slint.Issues
			}
			// DAG lint (火升级第3层): when enabled, the package must ALSO carry a
			// well-formed dag.yaml (the executable composition that chains the
			// Execution Steps as modules). A missing file is demanded here so a
			// disabled lint never requires it (daglint.go caller contract).
			if p.Cfg.DagLintEnabled {
				if dagYaml, ok := parsed.get(PackageDag); !ok || strings.TrimSpace(dagYaml) == "" {
					lintCritiques = append(lintCritiques, dagMissingCritique())
					lintSummary["dag_missing"] = true
				} else if dl := lintDag(dagYaml); !dl.Passed() {
					lintCritiques = append(lintCritiques, dl.Critique())
					lintSummary["dag_issues"] = dl.Issues
				}
			}
		}
		if len(lintCritiques) > 0 {
			lastRejectedNode = "lint"
			roundCritique := strings.Join(lintCritiques, "\n\n")
			critiqueHistory = appendCritiqueHistory(critiqueHistory, roundCritique)
			critique = strings.Join(critiqueHistory, "\n\n")
			lintSummary["passed"] = false
			if err := p.report(ctx, r, PhaseReport{Phase: "auditing", Node: "lint", State: "ok",
				Summary: lintSummary}); err != nil {
				return err
			}
			p.Metrics.Phase("lint", "fail", 0)
			log.Info("deterministic lints failed, reforging (combined)",
				slog.Int("attempt", attempt), slog.Int("gate_fails", len(lintCritiques)))
			fingerprint := critiqueFingerprint(roundCritique)
			if fingerprint == lastFailureFingerprint {
				repeatedFailure++
			} else {
				lastFailureFingerprint = fingerprint
				repeatedFailure = 0
			}
			if repeatedFailure >= 1 {
				escalateReason = "non_convergent_reforge"
				log.Warn("identical deterministic failure repeated; stopping reforge early",
					slog.Int("attempt", attempt))
				break
			}
			continue
		}
		if granularityAdvisory || agentContractRepairs > 0 {
			if err := p.report(ctx, r, PhaseReport{Phase: "auditing", Node: "lint", State: "ok",
				Summary: lintSummary}); err != nil {
				return err
			}
			if granularityAdvisory {
				p.Metrics.Phase("lint", "warn", 0)
				log.Info("granularity advisory recorded; continuing to earth",
					slog.Int("attempt", attempt), slog.Int("coarse_steps", granularityFindingCount))
			} else {
				p.Metrics.Phase("lint", "repair", 0)
			}
		}
		pkg = parsed
		earthOut, earthTok, err := p.llmCall(ctx, r, "earth", "auditing", p.earthPrompt(fireOut, r.intentBrief, materialsCtx))
		if err != nil {
			return p.fail(ctx, r, "earth", "auditing", "earth_failed", err, log)
		}
		var pass bool
		var roundCritique string
		pass, roundCritique, err = auditVerdict(earthOut)
		if err != nil {
			return p.fail(ctx, r, "earth", "auditing", "earth_invalid_verdict", err, log)
		}
		earthFlag := ""
		if pass {
			earthFlag = FlagAudited
		}
		summary := map[string]any{"passed": pass}
		if roundCritique != "" {
			summary["critique"] = clip(roundCritique, 500)
		}
		if err := p.okAndGate(ctx, r, "earth", "auditing", earthFlag, earthTok, summary); err != nil {
			return p.fail(ctx, r, "earth", "auditing", "earth_failed", err, log)
		}
		if pass {
			passed = true
			break
		}
		lastRejectedNode = "earth"
		critiqueHistory = appendCritiqueHistory(critiqueHistory, roundCritique)
		critique = strings.Join(critiqueHistory, "\n\n")
		log.Info("audit failed, reforging", slog.Int("attempt", attempt),
			slog.String("critique", clip(roundCritique, 200)))
		fingerprint := critiqueFingerprint(roundCritique)
		if fingerprint == lastFailureFingerprint {
			repeatedFailure++
		} else {
			lastFailureFingerprint = fingerprint
			repeatedFailure = 0
		}
		if repeatedFailure >= 1 {
			escalateReason = "non_convergent_reforge"
			log.Warn("identical earth failure repeated; stopping reforge early",
				slog.Int("attempt", attempt))
			break
		}
	}
	if !passed {
		// attempt == MAX_REFORGE would escalate to the user (R5); v0.2 has no
		// interactive channel, so escalate degrades to abort. Surface the
		// last rejection critique (forge_order_loop_spec §A-2) so the owner sees
		// why the forge was rejected, not a bare "needs manual arbitration".
		r.failDetail = clip(latestCritique(critiqueHistory, critique), 800)
		escalateSummary := map[string]any{"resolution": "abort", "reason": escalateReason}
		if r.failDetail != "" {
			escalateSummary["last_critique"] = r.failDetail
		}
		if err := p.report(ctx, r, PhaseReport{Phase: "auditing", Node: "escalate", State: "ok",
			Summary: escalateSummary}); err != nil {
			return err
		}
		// R3 closed-set reason for the max-reforge escalate->abort path.
		return p.fail(ctx, r, lastRejectedNode, "auditing", "escalate_abort",
			errors.New(strings.ReplaceAll(escalateReason, "_", " ")), log)
	}

	// engrave: upload the nail package (per-file objects + manifest +
	// delivery zip), report the skill payload, then billing commit -- the
	// control plane builds the R8 commit intent from the latest reported
	// skill_payload, so the report must land first. The engraved flag
	// rides this report (pre-commit gate counts it).
	payload, err := p.uploadPackage(ctx, r, windOut, pkg)
	if err != nil {
		return p.fail(ctx, r, "engrave", "forging", "artifact_upload_failed", err, log)
	}
	if err := p.report(ctx, r, PhaseReport{Phase: "forging", Node: "engrave", State: "ok",
		Flag: FlagEngraved, SkillPayload: payload}); err != nil {
		return err
	}
	if err := p.commit(ctx, r, log); err != nil {
		return err
	}
	p.Metrics.Phase("engrave", "ok", 0)

	// water: human-layer documentation (README.md joins the package);
	// failure here is fail-open (skill already landed, doc_status stays
	// pending / bundle stays nail_only without a README) -- the final
	// acceptance still runs (documented is not acceptance-mandatory).
	waterOut, werr := p.llmPhase(ctx, r, "water", "documenting", "", p.waterPrompt(pkg.concat()))
	if werr != nil {
		log.Warn("water phase failed; bundle stays nail_only", slog.String("error", werr.Error()))
		p.finalAcceptance(ctx, r, log)
		return errJobConcluded
	}
	docPayload, err := p.addWaterDocs(ctx, r, windOut, pkg, waterOut, payload)
	if err != nil {
		log.Warn("doc upload failed; bundle stays nail_only", slog.String("error", err.Error()))
		p.finalAcceptance(ctx, r, log)
		return errJobConcluded
	}
	if err := p.report(ctx, r, PhaseReport{Phase: "documenting", Node: "water", State: "ok",
		Flag: FlagDocumented, SkillPayload: docPayload}); err != nil {
		log.Warn("water report failed", slog.String("error", err.Error()))
	}

	if p.Cfg.VoidEnabled {
		// void (self-evolution) is disabled in v0.2; placeholder trace only.
		_ = p.report(ctx, r, PhaseReport{Phase: "documenting", Node: "void", State: "ok",
			Summary: map[string]any{"skipped": true}})
	}

	// Final acceptance (验令台·交付验收): the control plane verifies the
	// completion-flag set is whole before the loop counts as complete.
	p.finalAcceptance(ctx, r, log)
	return errJobConcluded
}

func appendCritiqueHistory(history []string, critique string) []string {
	trimmed := strings.TrimSpace(critique)
	if trimmed == "" {
		return history
	}
	fingerprint := critiqueFingerprint(trimmed)
	for _, existing := range history {
		if critiqueFingerprint(existing) == fingerprint {
			return history
		}
	}
	return append(history, trimmed)
}

func latestCritique(history []string, fallback string) string {
	if len(history) > 0 {
		return strings.TrimSpace(history[len(history)-1])
	}
	return strings.TrimSpace(fallback)
}

func critiqueFingerprint(critique string) string {
	return strings.ToLower(strings.Join(strings.Fields(critique), " "))
}

// materialQuery picks the yard search query: the wind spec's explicit
// `material_query:` line when present (the smith derives keywords from its
// required-materials checklist, forge_order_loop_spec §8.3), the intent
// brief otherwise. Output is capped at 200 runes.
func materialQuery(windOut, intent string) string {
	query := intent
	for _, line := range strings.Split(windOut, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "-*` "))
		if rest, ok := strings.CutPrefix(line, "material_query:"); ok {
			if rest = strings.Trim(strings.TrimSpace(rest), "`"); rest != "" {
				query = rest
				break
			}
		}
	}
	if runes := []rune(query); len(runes) > 200 {
		query = string(runes[:200])
	}
	return query
}

// Auto-adjust retrieval constants (forge_order_loop_spec §8.3.2). The
// targeted categories are the §8.4 closed-set quality/reference grades the
// confirm supervisor's gaps map onto; defaultMaterialLimit matches the
// service-side cap (nailforge materialsMaxLimit).
const (
	defaultMaterialLimit    = 20
	autoAdjustMaxGaps       = 4
	categoryQualitySource   = "quality_source"
	categoryDomainReference = "domain_reference"
)

// autoAdjustCategories is the targeted-retrieval category sweep: a confirm
// gap is most often a missing quality source, and an insufficiency reject
// names missing domain reference ore -- both grades are searched.
var autoAdjustCategories = []string{categoryQualitySource, categoryDomainReference}

func (p *Pipeline) materialLimit() int {
	if p.Cfg.MaterialLimit > 0 {
		return p.Cfg.MaterialLimit
	}
	return defaultMaterialLimit
}

// retrieveMaterials queries the materials yard (hybrid retrieval lives in
// the control plane, forge_order_loop_spec §9.4). The top-N depth is the
// configured FORGE_MATERIAL_LIMIT (default 20); widening recall here is the
// cheapest first lever against an over-narrow short-intent retrieval.
func (p *Pipeline) retrieveMaterials(ctx context.Context, query string) ([]MaterialHit, error) {
	return p.Control.SearchMaterials(ctx, query, "", p.materialLimit())
}

// retrieveForGaps is the auto-adjust targeted lever (forge_order_loop_spec
// §8.3.2): given the confirm supervisor's structured gaps it runs
// category-aware searches (quality_source / domain_reference) keyed on each
// gap's domain+phrase and returns the union of new ore. This adds retrieval
// round-trips only -- never an LLM call -- so it cannot consume the forge
// token budget. A nil/empty return means the yard had nothing more to give.
func (p *Pipeline) retrieveForGaps(ctx context.Context, r *run, verdict planVerdict, log *slog.Logger) []MaterialHit {
	queries := gapQueries(verdict)
	if len(queries) == 0 {
		return nil
	}
	var out []MaterialHit
	for _, q := range queries {
		for _, cat := range autoAdjustCategories {
			hits, err := p.Control.SearchMaterials(ctx, q, cat, p.materialLimit())
			if err != nil {
				// Best-effort: a targeted search failure degrades the
				// auto-adjust round, never strands the reservation -- the
				// loop still re-confirms with whatever ore it has.
				log.Warn("auto-adjust targeted search failed (skipped)",
					slog.String("category", cat), slog.String("error", err.Error()))
				continue
			}
			out = append(out, hits...)
		}
	}
	return out
}

// gapQueries builds the targeted yard-search queries from the confirm
// verdict's gaps, capped at autoAdjustMaxGaps. material_gaps (which carry a
// domain) win; an older insufficiency verdict that only filled
// missing_materials falls back to those phrases.
func gapQueries(verdict planVerdict) []string {
	var queries []string
	seen := map[string]bool{}
	add := func(q string) {
		q = strings.TrimSpace(q)
		if runes := []rune(q); len(runes) > 200 {
			q = string(runes[:200])
		}
		if q == "" || seen[q] || len(queries) >= autoAdjustMaxGaps {
			return
		}
		seen[q] = true
		queries = append(queries, q)
	}
	for _, gap := range verdict.MaterialGaps {
		add(strings.TrimSpace(gap.Domain + " " + gap.Gap))
	}
	for _, missing := range verdict.MissingMaterials {
		add(missing)
	}
	return queries
}

// mergeHits unions newer hits into the existing retrieval set, deduped by
// material id (existing order preserved, new ids appended); it returns the
// merged set and how many ids were genuinely new.
func mergeHits(existing, more []MaterialHit) ([]MaterialHit, int) {
	seen := make(map[string]bool, len(existing)+len(more))
	for _, h := range existing {
		seen[h.ID] = true
	}
	merged := existing
	added := 0
	for _, h := range more {
		if h.ID == "" || seen[h.ID] {
			continue
		}
		seen[h.ID] = true
		merged = append(merged, h)
		added++
	}
	return merged, added
}

// reportMaterialGaps lands the confirm supervisor's quality-source gap
// report into the control plane's ticket pool (forge_order_loop_spec
// §10.2). Best-effort bypass: a control-plane failure is WARN-only --
// recurring gaps re-surface on later forges and the aggregation counter
// compensates for lost reports.
func (p *Pipeline) reportMaterialGaps(ctx context.Context, r *run, verdict planVerdict, log *slog.Logger) {
	gaps := verdict.MaterialGaps
	if len(gaps) == 0 && !verdict.MaterialsSufficient {
		// Older verdict shapes: fold the insufficiency reject's missing
		// list into the same pool so re-ore demand is never lost.
		for _, missing := range verdict.MissingMaterials {
			gaps = append(gaps, MaterialGap{Domain: "general", Gap: missing,
				Detail: "confirm rejected the forge: insufficient materials"})
		}
	}
	if len(gaps) == 0 {
		return
	}
	if err := p.Control.ReportMaterialGaps(ctx, r.forgeID, gaps); err != nil {
		log.Warn("material gap report failed (bypass; not blocking the forge)",
			slog.Int("gaps", len(gaps)), slog.String("error", err.Error()))
		return
	}
	log.Info("material gaps reported", slog.Int("gaps", len(gaps)))
}

// renderMaterials renders hits into the structured, id-cited prompt block:
// under the transformer paradigm these blocks are the only permitted
// domain-content sources besides the user's intent, and the cited ids feed
// fire's provenance section and earth's provenance audit (§8).
func renderMaterials(hits []MaterialHit) string {
	if len(hits) == 0 {
		return "(no materials retrieved from the yard for this query)"
	}
	var b strings.Builder
	b.WriteString("Retrieved materials (cite by material id; these plus the user's intent are the only permitted domain-content sources):\n")
	for _, hit := range hits {
		body := hit.Content
		if strings.TrimSpace(body) == "" {
			body = hit.Excerpt
		}
		fmt.Fprintf(&b, "--- material id=%s category=%s source=%s title=%q ---\n%s\n",
			hit.ID, hit.Category, hit.Source, hit.Title, strings.TrimSpace(body))
	}
	return b.String()
}

func hitIDs(hits []MaterialHit) []string {
	ids := make([]string, 0, len(hits))
	for _, hit := range hits {
		ids = append(ids, hit.ID)
	}
	return ids
}

// selectHits filters the retrieval set down to the supervisor's selection
// (§9.6 rerank). applied=false (caller keeps the full set) when the
// verdict carried no selection or none of the ids matched.
func selectHits(hits []MaterialHit, selection []SelectedMaterial) ([]MaterialHit, bool) {
	if len(selection) == 0 {
		return hits, false
	}
	wanted := make(map[string]bool, len(selection))
	for _, sel := range selection {
		wanted[sel.ID] = true
	}
	var out []MaterialHit
	for _, hit := range hits {
		if wanted[hit.ID] {
			out = append(out, hit)
		}
	}
	if len(out) == 0 {
		return hits, false
	}
	return out, true
}

// finalAcceptance asks the control plane for the terminal completeness
// verdict; a failed verdict is operator territory (billing already
// settled), so the worker only logs it.
func (p *Pipeline) finalAcceptance(ctx context.Context, r *run, log *slog.Logger) {
	res, err := p.Control.Acceptance(ctx, r.forgeID)
	if err != nil {
		log.Warn("final acceptance call failed", slog.String("error", err.Error()))
		return
	}
	if res.AcceptanceState != "accepted" {
		log.Warn("final acceptance failed; operator triage required",
			slog.String("acceptance_state", res.AcceptanceState),
			slog.Any("missing_flags", res.MissingFlags))
		return
	}
	log.Info("final acceptance passed", slog.String("acceptance_state", res.AcceptanceState))
}

// llmCall runs one LLM call with the started callback, the error callback
// on failure, and token accounting. The caller sends the ok report (its
// flag/summary may depend on the parsed verdict) via okAndGate.
func (p *Pipeline) llmCall(ctx context.Context, r *run, node, phase string, messages []ChatMessage) (string, *Tokens, error) {
	if err := p.report(ctx, r, PhaseReport{Phase: phase, Node: node, State: "started"}); err != nil {
		return "", nil, err
	}
	start := time.Now()
	resp, err := p.LLM.ChatCompletion(ctx, ChatRequest{
		Model:     p.Cfg.Model,
		Messages:  messages,
		MaxTokens: p.Cfg.AtomMaxTokens,
	})
	dur := time.Since(start)
	if err != nil {
		p.Metrics.Phase(node, "error", dur)
		_ = p.report(ctx, r, PhaseReport{Phase: phase, Node: node, State: "error",
			Summary: map[string]any{"error": err.Error()}})
		return "", nil, err
	}
	model := resp.Model
	if model == "" {
		model = p.Cfg.Model
	}
	cost := costUSD(model, resp.Usage)
	r.tokensSpent += resp.Usage.Total()
	r.budgetSpent += resp.Usage.Billable()
	r.costUSD += cost
	p.Metrics.LLMUsage(node, resp.Usage, cost)
	p.Metrics.Phase(node, "ok", dur)
	return resp.Content, &Tokens{
		PromptTokens:          resp.Usage.PromptTokens,
		CompletionTokens:      resp.Usage.CompletionTokens,
		PromptCacheHitTokens:  resp.Usage.PromptCacheHitTokens,
		PromptCacheMissTokens: resp.Usage.PromptCacheMissTokens,
		Model:                 model,
		CostUSD:               cost,
		PriceCardAsOf:         priceCardAsOf,
	}, nil
}

// okAndGate sends the ok report (with the optional completion flag) and
// then applies the L1 cumulative hard gate (FORGE_DOMAIN_RESOLUTION R4).
func (p *Pipeline) okAndGate(ctx context.Context, r *run, node, phase, flag string, tok *Tokens, extra map[string]any) error {
	summary := map[string]any{"tokens_spent": r.tokensSpent, "budget_spent": r.budgetSpent}
	for k, v := range extra {
		summary[k] = v
	}
	if err := p.report(ctx, r, PhaseReport{Phase: phase, Node: node, State: "ok",
		Flag: flag, Tokens: tok, Summary: summary}); err != nil {
		return err
	}
	if budget := p.budget(r.kind); budget > 0 && r.budgetSpent > budget {
		p.Metrics.TokenGateRejected("l1")
		return fmt.Errorf("token budget exceeded: billable=%d raw=%d budget=%d: %w",
			r.budgetSpent, r.tokensSpent, budget, errTokenBudget)
	}
	return nil
}

// llmPhase is the simple form: call + ok report + gate in one step.
func (p *Pipeline) llmPhase(ctx context.Context, r *run, node, phase, flag string, messages []ChatMessage) (string, error) {
	content, tok, err := p.llmCall(ctx, r, node, phase, messages)
	if err != nil {
		return "", err
	}
	if err := p.okAndGate(ctx, r, node, phase, flag, tok, nil); err != nil {
		return "", err
	}
	return content, nil
}

var errTokenBudget = errors.New("ErrTokenBudgetExceeded")

func (p *Pipeline) budget(kind string) int {
	if kind == "free" {
		return p.Cfg.FreeForgeTokenBudget
	}
	return p.Cfg.ForgeTokenBudget
}

// fail releases the reservation through the control plane (worker never
// touches the wallet) and reports the terminal failed phase.
func (p *Pipeline) fail(ctx context.Context, r *run, node, phase, reason string, cause error, log *slog.Logger) error {
	if errors.Is(cause, errTokenBudget) {
		reason = "token_budget_exceeded"
	}
	action := "release"
	if r.kind == "free" {
		action = "release_free"
	}
	_, berr := p.Control.Billing(ctx, r.forgeID, action, r.forgeID+":"+action+":1")
	switch {
	case berr == nil:
		p.Metrics.BillingAction(action, "ok")
	case errors.Is(berr, ErrBillingNotHeld):
		p.Metrics.BillingAction(action, "not_held") // already released/committed: idempotent
	case errors.Is(berr, ErrBillingUnknown):
		p.Metrics.BillingAction(action, "unknown")
	default:
		p.Metrics.BillingAction(action, "error")
		log.Error("billing release failed; redelivering", slog.String("error", berr.Error()))
		return fmt.Errorf("billing release: %w", berr)
	}
	failSummary := map[string]any{"failed_node": node, "failed_phase": phase, "cause": cause.Error()}
	if strings.TrimSpace(r.failDetail) != "" {
		failSummary["detail"] = r.failDetail
	}
	if err := p.report(ctx, r, PhaseReport{Phase: "failed", Node: "fail_release", State: "ok",
		Terminal: true, FailReason: reason,
		Summary: failSummary}); err != nil {
		return err
	}
	log.Info("forge failed", slog.String("reason", reason), slog.Int("tokens_spent", r.tokensSpent))
	return errJobConcluded
}

// commit performs the engrave billing commit with disposition handling.
func (p *Pipeline) commit(ctx context.Context, r *run, log *slog.Logger) error {
	action := "commit"
	if r.kind == "free" {
		action = "commit_free"
	}
	_, err := p.Control.Billing(ctx, r.forgeID, action, r.forgeID+":"+action+":1")
	switch {
	case err == nil:
		p.Metrics.BillingAction(action, "ok")
		return nil
	case errors.Is(err, ErrBillingNotHeld), errors.Is(err, ErrBillingUnknown):
		// Re-read truth: committed means a previous delivery already landed it.
		bs, serr := p.Control.BillingState(ctx, r.forgeID)
		if serr == nil && bs.State == "committed" {
			p.Metrics.BillingAction(action, "ok")
			return nil
		}
		p.Metrics.BillingAction(action, "not_held")
		log.Warn("commit rejected; reservation gone", slog.String("error", err.Error()))
		return errJobConcluded
	default:
		p.Metrics.BillingAction(action, "error")
		return fmt.Errorf("billing commit: %w", err)
	}
}

func (p *Pipeline) report(ctx context.Context, r *run, rep PhaseReport) error {
	r.seq++
	rep.PhaseSeq = r.seq
	if err := p.Control.ReportPhase(ctx, r.forgeID, rep); err != nil {
		return fmt.Errorf("phase callback %s/%s: %w", rep.Node, rep.State, err)
	}
	return nil
}

// uploadPackage lands the nail package (forge_order_loop_spec §11.5):
// every LLM-produced file as its own object under skills/<id>/, the
// Go-owned manifest.json, and the single-object delivery zip the
// artifact_ref points at (owner/buyer download contracts stay one URL).
func (p *Pipeline) uploadPackage(ctx context.Context, r *run, windOut string, pkg *nailPackage) (*SkillPayload, error) {
	name := skillName(r.intentBrief)
	manifest := buildManifest(name, "1.0.0", r.forgeID, windOut, pkg, r.attachProv, time.Now())
	artifactRef, err := p.putPackageObjects(ctx, r, manifest, pkg)
	if err != nil {
		return nil, err
	}
	return &SkillPayload{
		Name:        name,
		Version:     "1.0.0",
		Manifest:    manifest,
		ArtifactRef: artifactRef,
		DocStatus:   "pending",
		BundleState: "nail_only",
	}, nil
}

// addWaterDocs merges the water output (README.md plus optional extras)
// into the landed package, re-uploads manifest + zip under the same keys
// (artifact_ref unchanged) and returns the upgraded payload. Lenient
// parse: output without file blocks is the README body itself; water may
// never overwrite fire-produced or generator-owned files (§11.4).
func (p *Pipeline) addWaterDocs(ctx context.Context, r *run, windOut string, pkg *nailPackage, waterOut string, payload *SkillPayload) (*SkillPayload, error) {
	docs, _ := parsePackage(waterOut)
	if len(docs.files) == 0 {
		docs.add("README.md", strings.TrimSpace(waterOut)+"\n")
	}
	for _, f := range docs.files {
		if _, taken := pkg.index[f.Path]; taken {
			continue // fire-produced files win; water adds, never rewrites
		}
		if reason, ok := invalidPackagePath(f.Path); !ok {
			p.Logger.Warn("water doc path rejected", slog.String("path", f.Path), slog.String("reason", reason))
			continue
		}
		pkg.add(f.Path, f.Content)
	}
	manifest := buildManifest(payload.Name, payload.Version, r.forgeID, windOut, pkg, r.attachProv, time.Now())
	if _, err := p.putPackageObjects(ctx, r, manifest, pkg); err != nil {
		return nil, err
	}
	docPayload := *payload
	docPayload.Manifest = manifest
	docPayload.DocStatus = "complete"
	docPayload.BundleState = "full"
	return &docPayload, nil
}

// putPackageObjects writes the per-file objects, manifest.json and the
// delivery zip; returns the zip object key (the artifact_ref).
func (p *Pipeline) putPackageObjects(ctx context.Context, r *run, manifest map[string]any, pkg *nailPackage) (string, error) {
	manifestJSON, err := json.Marshal(manifest)
	if err != nil {
		return "", err
	}
	for _, f := range pkg.files {
		if err := p.putObject(ctx, r, f.Path, []byte(f.Content)); err != nil {
			return "", err
		}
	}
	if err := p.putObject(ctx, r, manifestFileName, manifestJSON); err != nil {
		return "", err
	}
	zipBytes, err := buildZip(manifestJSON, pkg)
	if err != nil {
		return "", err
	}
	if err := p.putObject(ctx, r, zipFileName, zipBytes); err != nil {
		return "", err
	}
	return p.objectKey(r, zipFileName), nil
}

func (p *Pipeline) objectKey(r *run, file string) string {
	prefix := p.Cfg.ArtifactBucketPrefix
	if prefix == "" {
		prefix = "skills"
	}
	return fmt.Sprintf("%s/%s/%s", prefix, r.forgeID, file)
}

func (p *Pipeline) putObject(ctx context.Context, r *run, file string, body []byte) error {
	return p.Store.Put(ctx, p.objectKey(r, file), body, packageContentType(file))
}

func costUSD(model string, u Usage) float64 {
	card, ok := deepSeekPriceCards[model]
	if !ok {
		// Unknown model cost must not silently look cheap. Pro is the
		// conservative supported-card fallback until the card is updated.
		card = deepSeekPriceCards["deepseek-v4-pro"]
	}
	hit := u.PromptCacheHitTokens
	if hit > u.PromptTokens {
		hit = u.PromptTokens
	}
	miss := u.PromptTokens - hit
	return float64(miss)*card.inputMissPerM/1e6 +
		float64(hit)*card.inputHitPerM/1e6 +
		float64(u.CompletionTokens)*card.outputPerM/1e6
}

// unfence strips a wrapping markdown code fence (```json ... ```) that
// chat models commonly emit around JSON verdicts.
func unfence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```")
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.LastIndex(s, "```"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// clip rune-safely truncates s for log/summary excerpts.
func clip(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "..."
}

// SelectedMaterial is one entry of the confirm supervisor's ore selection
// (forge_order_loop_spec §9.6 rerank).
type SelectedMaterial struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// planVerdict is the confirm supervisor's structured routing conclusion
// (forge_order_loop_spec §8.3 + §9.6): the LLM routes per the operation
// manual, Go only executes the hard transitions.
type planVerdict struct {
	Confirmed           bool
	MaterialsSufficient bool
	MissingMaterials    []string
	SelectedMaterials   []SelectedMaterial
	// MaterialGaps is the §10.2 gap report: quality-limiting ore gaps
	// named even when the forge is approved (lenient: absent = none).
	MaterialGaps []MaterialGap
}

// parsePlanVerdict parses the confirm supervisor's routing decision. This is
// a paid-delivery safety boundary: malformed output and missing required
// booleans fail closed instead of silently approving the forge.
func parsePlanVerdict(confirmOut string) (planVerdict, error) {
	var verdict struct {
		PlanVerdict *struct {
			Confirmed           *bool              `json:"confirmed"`
			MaterialsSufficient *bool              `json:"materials_sufficient"`
			MissingMaterials    []string           `json:"missing_materials"`
			SelectedMaterials   []SelectedMaterial `json:"selected_materials"`
			MaterialGaps        []MaterialGap      `json:"material_gaps"`
		} `json:"plan_verdict"`
	}
	if err := json.Unmarshal([]byte(unfence(confirmOut)), &verdict); err != nil {
		return planVerdict{}, fmt.Errorf("confirm verdict must be JSON: %w", err)
	}
	if verdict.PlanVerdict == nil || verdict.PlanVerdict.Confirmed == nil || verdict.PlanVerdict.MaterialsSufficient == nil {
		return planVerdict{}, errors.New("confirm verdict missing plan_verdict.confirmed or materials_sufficient")
	}
	return planVerdict{
		Confirmed:           *verdict.PlanVerdict.Confirmed,
		MaterialsSufficient: *verdict.PlanVerdict.MaterialsSufficient,
		MissingMaterials:    verdict.PlanVerdict.MissingMaterials,
		SelectedMaterials:   verdict.PlanVerdict.SelectedMaterials,
		MaterialGaps:        verdict.PlanVerdict.MaterialGaps,
	}, nil
}

// auditVerdict parses the earth auditor's reply into pass/fail plus the
// critique that R5 mandates feeding back into the next fire attempt.
// The critique is accepted both inside audit_verdict and at the top level.
func auditVerdict(earthOut string) (bool, string, error) {
	var verdict struct {
		AuditVerdict *struct {
			Passed   *bool  `json:"passed"`
			Critique string `json:"critique"`
		} `json:"audit_verdict"`
		Critique string `json:"critique"`
	}
	if err := json.Unmarshal([]byte(unfence(earthOut)), &verdict); err != nil {
		return false, "", fmt.Errorf("earth verdict must be JSON: %w", err)
	}
	if verdict.AuditVerdict == nil || verdict.AuditVerdict.Passed == nil {
		return false, "", errors.New("earth verdict missing audit_verdict.passed")
	}
	critique := verdict.AuditVerdict.Critique
	if critique == "" {
		critique = verdict.Critique
	}
	return *verdict.AuditVerdict.Passed, critique, nil
}

// skillName derives the display name from the intent brief. CJK is kept
// (R3-UX3: a pure-Chinese intent used to strip to "" and fall back to the
// literal "skill", so the done panel read 「锻成: skill v1.0.0」); the cut
// is rune-based so multibyte characters never get torn.
func skillName(intent string) string {
	runes := []rune(strings.TrimSpace(intent))
	if len(runes) > 40 {
		runes = runes[:40]
	}
	name := strings.Map(func(c rune) rune {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			return c
		case c >= 'A' && c <= 'Z':
			return c + ('a' - 'A')
		case unicode.Is(unicode.Han, c):
			return c
		case c == ' ' || c == '-' || c == '_':
			return '-'
		default:
			return -1
		}
	}, string(runes))
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}
	name = strings.Trim(name, "-")
	if name == "" {
		name = "skill"
	}
	return name
}

// systemFor assembles one domain's system prompt per the FORGE_RUNTIME §3.1
// contract: the Tier0 block (theory + manual) comes first and is byte-stable
// across every domain and forge -- that shared prefix is what the DeepSeek
// prompt-cache keys on -- and the per-domain action instruction (the only
// varying part, including fire's attempt counter) is appended after it.
func (p *Pipeline) systemFor(action string) string {
	if p.Tier0.System == "" {
		return action
	}
	return p.Tier0.System + "\n\n" + action
}

// windPrompt: intent -> forge spec under the transformer paradigm
// (forge_order_loop_spec §8.2). Manual anchors: required-materials
// checklist = OPERATION_MANUAL_v0_4 §4 Step 2 (ore selection moved forward
// into the spec); delivery-form/caliber declarations = v0.3 §0.16
// Ω6 (ambiguity -> pick default and declare) / Ω8 (omissions declared with
// rationale) / Ω9 (audience explicit). v0.2 has no interactive channel, so
// the mandatory-clarification list degrades to explicit declared
// assumptions instead of questions.
func (p *Pipeline) windPrompt(r *run) []ChatMessage {
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the wind domain: apply the cognitive atomic theory and operation manual above to clarify the user's intent into a forge spec (A1 inputs, target content plane, acceptance shape). " +
				"The forge is a transformation of yard materials plus the user's own brief -- never invention -- so the spec MUST contain: " +
				"(1) Required materials checklist: every domain-knowledge type this nail needs, one line each, marked [yard] when it must come from the materials yard or [intent] when the user's brief already carries it (operation manual ore-selection step). " +
				"When the deliverable is a human-read medium (deck, report, page, document), the checklist MUST additionally include presentation-craft quality sources as [yard] lines: visual/design judgment rules, copy style-and-voice rules, and chart/diagram construction rules -- presentation quality is domain knowledge too, not a styling afterthought. " +
				"(2) Delivery form and caliber declarations: delivery form (plan vs finished artifact), audience, time boundary, measurement caliber -- for each unknown, pick the manual default and declare the assumption explicitly with a one-line rationale; silent defaults are forbidden (Ω6/Ω8/Ω9). " +
				"(3) A single line starting exactly with `material_query: ` followed by yard-search keywords derived from the [yard] checklist items. " +
				"(4) Hidden atomic decomposition guidance (ATOMIC_THEORY / OPERATION_MANUAL): even though the deliverable is prose markdown, prefer planning the skill as a readable chain of small actions instead of coarse prose sections. Aim for one primary state transition, cognitive facet and action/judgment per step; when a candidate step is hard to understand or verify because it bundles many unrelated actions, split it where that materially improves usability. This is a weak planning preference, not a delivery-blocking invariant, and it is NOT a request to expose theory vocabulary in the deliverable. phase=wind")},
		{Role: "user", Content: p.userIntake(r, r.intentBrief)},
	}
}

// Nail output contract (站主 2026-06-11 + 2026-06-12 transformer ruling):
// the forged nail must be directly consumable by a downstream agent that
// has NOT preloaded the atomic theory -- self-contained, with an inline
// symbol legend, natural language coexisting with structured blocks, never
// bare compact symbols -- and its domain content must be a traceable
// distillation of the supplied sources. Manual anchors per clause:
// audience layering = v0.3 §0.16 Ω9 + Ω3 (envelope is accompanying
// metadata, never deliverable body); provenance = Ω3 + v0_4 §4 Step 2
// (record source + role); acceptance-criteria alignment = Ω1 (judge
// criteria must verify the task outcome); scope exclusions = Ω8 (omission
// declared with rationale, only beyond the capability boundary).
//
// NOTE for the mock adapter: MockDeepSeek routes on the explicit
// "phase=<node>" marker (ContainsPhase), so prose below may mention other
// domain words without misrouting.
const fireNailContract = " Output contract -- the nail must be agent-consumable without this theory preloaded: " +
	"(1) produce a self-contained markdown nail with explicit sections: Intent & Scope (what it does, when to apply, when not to -- scope exclusions ONLY for items beyond the nail's capability boundary, each with a one-line rationale; never exclude what a competent baseline would cover); " +
	"Symbol & Term Legend (every theory symbol, transform type, state name, content-plane letter or Ω/Π postulate used ANYWHERE in the nail -- body, metadata sections and envelope lines included -- gets its own one-line plain-language entry here; pointing the reader to upstream or external contracts instead of an inline entry is forbidden); " +
	"Inputs & Outputs (each field with a natural-language description); " +
	"Execution Steps (numbered, plain language, structured blocks allowed); " +
	"Acceptance Criteria (each criterion verifies the task outcome at the declared caliber and audience -- e.g. correct period filtering -- never implementation convenience like raw sums); " +
	"Failure Handling & Escalation; " +
	"Style & Voice (REQUIRED whenever the nail produces or templates human-read deliverables -- decks, reports, pages, documents): distil from the retrieved style/voice/design quality sources a positive paradigm (what good copy and visuals look like for this audience) plus the negative list (banned filler vocabulary, banned visual cliches); when the retrieval set carries no such quality source, state that degradation explicitly in this section instead of silently omitting it; " +
	"Provenance (metadata section, last: map each content-bearing section to its sources as `[source: material <id>]`, `[source: user intent]`, or `[source: structural]` for purely organisational content). " +
	"(2) Never emit bare compact symbols or unannotated yaml/json: every structured block coexists with prose explanation, and any notation not covered by the legend is forbidden. " +
	"(3) Audience layering: agent-protocol fields (envelope, confidence, omission declarations, provenance) live in metadata sections of the nail; any deliverable the nail instructs an agent to produce for humans must be free of theory symbols and protocol fields -- when the nail templates a human-facing deliverable, the template carries no protocol vocabulary. " +
	"(4) Presentation-craft exemption to the zero-invention rule: the no-invention discipline bans unsourced DOMAIN facts and data, never the construction of presentation form. Building charts, diagrams, layouts and visual structures FROM data already present in the materials or the user's brief is craft, not invention -- do it whenever the deliverable's message names a comparison, trend, composition, flow or structure; every number or fact inside the visual still traces to its source. Excluding visualization from scope on provenance grounds is a capability-boundary misdraw and forbidden. " +
	"(5) Canonical symbol tags are MANDATORY for Execution Steps; atomic granularity itself is advisory. Every numbered step is prose action text FOLLOWED BY an explicit canonical tag in brackets (TAG FORMAT below). Prefer one primary state transition, cognitive facet and action/judgment per step, and split steps that become hard to understand or verify because they bundle many unrelated actions. A few tightly-related sub-actions in one readable step are acceptable and must not by themselves make the nail fail. TAG FORMAT (mandatory on EVERY numbered step): end the step with a bracket ` [<transform_type> · <state>→<state> · <content_facet>]` using EXACT CJK symbols — transform_type ∈ {保,變,構,判,生}; state ∈ {無,生,構,判,成,外}; content_facet = <plane>·<sub>·<sub> with plane ∈ {L,K,D,C,M}. A2 mappings: 保 keeps the same state; 變 changes state; 構 is 生↔構; 判 is 構↔判; 生 is 無→生 or 判→成. A3: each step's output state equals the next step's input state, and 外 is only the final output. A5: when the content plane changes between adjacent steps, the next step MUST be an explicit 變 bridge. WORKED CHAIN — copy these exact shapes: `1. 读取输入 [生 · 無→生 · L·s·m]`; `2. 切分输入 [構 · 生→構 · L·s·m]`; `3. 判断完整性 [判 · 構→判 · L·s·m]`; `4. 映射为数据计划 [變 · 判→生 · D·s·m]`. NEVER use ad-hoc English (raw→struct, St(extract)), NEVER use 變 as a state, and NEVER omit the bracket. These tags live in the nail's Execution Steps (agent-protocol layer); the human-facing DELIVERABLE the nail later produces stays free of them."

// firePackageContract upgrades the fire output from a single file to the
// nail PACKAGE (forge_order_loop_spec §11): a project folder a general
// agent executor opens later and operates from ENVIRONMENT CONTEXT --
// SKILL.md is the task contract, AGENTS.md the operations routing rules.
// The operations themselves are decided by the executing agent against
// the live environment state, never embedded as a fixed script.
const firePackageContract = " Package output contract -- emit the nail as a MULTI-FILE package. Your response MUST begin exactly with the root marker `=== FILE: SKILL.md ===`; after that file's `=== END FILE ===`, it MUST include the root marker `=== FILE: AGENTS.md ===`. Do not prefix either mandatory name with a directory and do not change its case. Every file is delimited by a line `=== FILE: <relative path> ===` and a line `=== END FILE ===` (text outside blocks is discarded; nothing else may use these marker lines). " +
	"Mandatory files: (a) SKILL.md -- the complete self-contained nail per the output contract above (all sections live here), opening with YAML frontmatter (--- name: <kebab-case skill name>, description: <one-line plain-language summary> ---) so agent-skills loaders discover it; " +
	"(b) AGENTS.md -- the executing agent's operations context, written for an agent that opens this folder later with NO other context. AGENTS.md must contain: " +
	"1. Context Probe: which environment context to read before acting -- where the inputs live, what dependencies and tools are assumed, and how to detect the current state (existing artifacts, their validity, traces of previous runs); " +
	"2. Situation Routing: a situation -> detection criteria -> action table. NEVER a fixed step sequence. Copy the exact table shape below, keep its header and all five canonical situation labels, and make every detection/action cell non-empty and specific to this nail:\n" + canonicalAgentRoutingTable +
	"3. Use the exact heading `## Acceptance Self-Check`: describe how the executing agent verifies the outcome after acting (operationalise SKILL.md's acceptance criteria into checkable probes); " +
	"4. Failure Handling & Escalation: which failures the agent self-repairs by which criteria, and which situations require stopping and escalating to the human with what report; " +
	"5. State convention: where and how the executing agent should record run traces in its working copy so the next run's Situation Routing can detect them. " +
	"Optional extra files (reference notes, templates, examples) are allowed under relative paths. Never emit manifest.json or nail_pack.zip (generator-owned). Theory symbols used in ANY file must have their legend entry in SKILL.md."

// fireHardGateChecklist is deliberately repeated in the final user turn.
// Tier0 plus the full output contract is long; real-model runs showed that a
// smith could repair the latest critique while regressing a different hard
// gate. Keeping this compact checklist closest to generation makes the fixed
// MaxReforge budget converge without weakening any validator or adding loops.
const fireHardGateChecklist = "Pre-emission hard-gate checklist (verify every item before replying; do not omit a previously valid item during reforge):\n" +
	"1. Emit complete root SKILL.md and AGENTS.md file blocks. SKILL.md starts with closed YAML frontmatter whose name is non-empty kebab-case and contains a one-line description.\n" +
	"2. AGENTS.md contains substantive Context Probe, Situation Routing, Acceptance Self-Check, Failure Handling & Escalation, and State Convention sections. Its Situation Routing table uses the exact situation/detection/action header and includes exactly once: first run, re-run, missing or malformed inputs, partially completed prior work, leftover failure state.\n" +
	"3. SKILL.md contains Intent & Scope, Symbol & Term Legend, Inputs & Outputs, numbered Execution Steps, Acceptance Criteria, Failure Handling & Escalation, Style & Voice when human-readable output is produced, and final Provenance.\n" +
	"4. For any long-form human deliverable, declare its canonical skeleton with mandatory and conditional sections; every omitted conditional section has a rationale. Put an explicit numeric confidence from 0 to 1 in the agent-side validation report or accompanying metadata. Never leak confidence, omission, provenance, envelope, or theory vocabulary into the human-facing deliverable itself.\n" +
	"5. Every numbered Execution Step ends in one canonical CJK atomic tag. Re-read the complete chain for A2 mapping, A3 state continuity, A5 state-changing 變 bridges on content-plane changes, and 外 only as the final output.\n" +
	"6. Define every theory symbol actually used, trace every domain-bearing section to supplied material ids or user intent, and make acceptance checks measure the requested outcome at the declared audience and caliber."

// confirmPrompt is the supervisor (judge-only, manual: 监工LLM) plan
// confirmation extended with the ore-inspection duty (溯料台 +验令台
// order-review, forge_order_loop_spec §8.2) and the rerank duty (§9.6):
// it judges plan coherence AND materials sufficiency AND names the ore
// actually worth smelting; Go consumes only the structured verdict.
func (p *Pipeline) confirmPrompt(r *run, spec, materials string) []ChatMessage {
	intent := p.userIntake(r, r.intentBrief)
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the plan-confirmation supervisor: judge only, never produce. Apply the operation manual SOP above to judge three things. " +
				"(1) Plan coherence: the forge spec is coherent with the user's intent, in scope, and carries explicit delivery-form/audience/caliber declarations (no silent defaults). " +
				"(2) Materials sufficiency: the forge is a transformation -- the smith must not author domain knowledge. Route every item of the spec's required-materials checklist through the manual-sanctioned sources: covered by a retrieved material; or carried by the user's intent text itself INCLUDING any user-supplied attachments shown in the intent (manual precedent: the requirement document is the ore -- a user attachment is user-brought ore, and in an UPGRADE the attached mother nail/skill IS the substantive ore even when the yard returns nothing on-topic); or pure generic method/structure derivable by the five-step deduction without domain ore (manual precedent: deduction works without yard ore for method-only nails). " +
				"An item that none of the three routes covers would force the smith to invent domain content: judge materials_sufficient=false and name each gap in missing_materials (what ore the yard needs before this forge can run). " +
				"Blocking threshold: materials_sufficient=false is reserved for missing substantive domain facts, data, or rules that the finished nail would have to assert as true. Do not block a method-only/template forge merely because the yard lacks style, layout, chart-construction, information-density, or accessibility quality references. Those are quality-limiting craft references: report them in material_gaps, keep materials_sufficient=true, and require the smith to parameterize unsourced numeric thresholds or disclose the quality degradation instead of inventing standards. Treat structure, fields, and constraints explicitly required by the user's intent as user-brought ore. " +
				"Do NOT judge insufficient merely because an attached mother nail cites material ids that are absent from this yard's retrieval set: those are the mother nail's own historical provenance notes, not ore this forge must re-fetch -- the attached body already carries the content. Only judge insufficient when domain content the nail genuinely needs is present in NONE of: the retrieved materials, the user's intent, the user's attachments. " +
				"(3) Ore selection: the retrieved materials are recall candidates, not a curated set -- list in selected_materials ONLY the ones whose content this forge should actually smelt (id + one-line reason each); the smith will see only your selection, so leave out off-topic or redundant ore and never select what the spec does not need. " +
				"(4) Gap discovery (report even when you approve): name in material_gaps every quality-source TYPE whose absence from the yard will limit this nail's quality -- e.g. missing positive style-and-voice paradigms, missing chart-construction judgment rules, missing domain caliber anchors. Each entry: domain = a short lowercase domain slug for this intent's field, gap = the missing quality-source type in one phrase, detail = one sentence on why it limits quality. An adequately stocked yard means an empty list -- never invent gaps to fill the field. When you reject for insufficiency, ALSO express each missing_materials item as a material_gaps entry with its domain. " +
				"Reply JSON {\"plan_verdict\":{\"confirmed\":bool,\"materials_sufficient\":bool,\"missing_materials\":[string],\"selected_materials\":[{\"id\":string,\"reason\":string}],\"material_gaps\":[{\"domain\":string,\"gap\":string,\"detail\":string}],\"reason\":string}}. phase=confirm")},
		{Role: "user", Content: "intent:\n" + intent + "\n\nspec:\n" + spec + "\n\nmaterials:\n" + materials},
	}
}

// firePrompt is the transformer contract (站主 2026-06-12: 「deepseek只是
// 转换器」). Manual anchors: ore-dressing four steps 分拣/筛选/碾碎/熔炼
// (BLUEPRINT: the yard ore is sorted, sifted, crushed and smelted into the
// nail -- the canonical "reference the yard, then transform" procedure);
// five-step deduction + Ω defaults (v0.3 §0.5/§0.16); fireNailContract
// carries the per-clause anchors.
// dagContract returns the dag.yaml emission instruction when the DAG lint is
// on (火升级第3层); empty otherwise so the default package stays prose-only.
func (p *Pipeline) dagContract() string {
	if p.Cfg.DagLintEnabled {
		return dagPackageContract
	}
	return ""
}

func (p *Pipeline) firePrompt(r *run, spec, materials string, attempt int, critique, previous string) []ChatMessage {
	user := "intent:\n" + p.userIntake(r, r.intentBrief) + "\n\nspec:\n" + spec + "\n\nmaterials:\n" + materials + "\n\n" + fireHardGateChecklist
	if strings.TrimSpace(r.decompScope) != "" {
		user += "\n\n" + r.decompScope
	}
	if attempt > 0 && critique != "" {
		// R5 critique reforge. The feedback rides the user turn so the
		// Tier0+action system prefix stays byte-stable for the prompt cache.
		user += "\n\naudit critique of the previous attempt (this is a reforge -- fix every violation listed):\n" + critique
		if strings.TrimSpace(previous) != "" {
			// Carry the actual prior artifact so a reforge can edit the failing
			// clauses instead of regenerating the whole package from memory and
			// regressing constraints that already passed deterministic gates.
			user += "\n\nreforge preservation contract: the previous artifact below is the baseline. Make the smallest changes that fix every critique; preserve every already-conformant section, mandatory file, delimiter, and atomic tag. Before emitting, re-check every Execution Step has exactly one canonical tag. Re-emit the complete package, not a patch or excerpt.\n\nprevious attempt artifact:\n" + previous
		}
	}
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(fmt.Sprintf(
			"You are the fire domain: forge the skill content following the operation manual SOP above (five-step deduction, CEA/Ω defaults, canonical skeleton). "+
				"Transformer contract: you convert ore, you do not author it. The retrieved materials plus the user's intent text are the ONLY permitted sources of domain knowledge -- apply the manual's ore-dressing steps to them (sort by content plane, sift out the unusable, crush into sub-chains, smelt into the nail's sections) and cite each material by its id. "+
				"Your own knowledge may shape structure, organisation and wording only; it must never contribute a domain assertion. A domain claim that appears in neither the materials nor the intent must not appear in the nail.%s%s%s phase=fire attempt=%d", fireNailContract, firePackageContract, p.dagContract(), attempt))},
		{Role: "user", Content: user},
	}
}

// earthPrompt: theory-conformance audit extended with the provenance
// dimension (transformer paradigm, forge_order_loop_spec §8.2). Manual
// anchors: cognitive purity at the forge->warehouse gate (BLUEPRINT 观火台)
// re-read as source purity; Ω3 provenance; effectiveness over form (Ω1
// judge criteria + v0_4 §12 anti-patterns); audience layering (Ω9).
// The audit input carries the same materials block fire saw, so the
// auditor can trace assertions to cited ore.
func (p *Pipeline) earthPrompt(fireOut, intent, materials string) []ChatMessage {
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the earth domain: audit the forged skill strictly against the cognitive atomic theory above as the conformance criteria (three-layer separation A6, Ω postulates, provenance and downstream usability). " +
				"Authoritative preflight boundary: before this call, deterministic validators have already checked canonical tag syntax, the A2 transform/state mapping, A3 state continuity, A5 content-plane bridges, terminal-state placement, mandatory package files and symbol coverage. Treat those dimensions as satisfied and DO NOT redefine their enums, re-litigate them, or set passed=false for an A2/A3/A5/tag/legend claim. Earth owns the higher-level semantic audit below. " +
				"The artifact is a multi-file nail package (`=== FILE: <path> ===` blocks): SKILL.md is the task contract, AGENTS.md the executing agent's operations context. Package audit: fail when AGENTS.md hard-codes a fixed step sequence instead of situation -> detection-criteria -> action routing rules, or lacks any of context probe, situation routing, acceptance self-check, failure handling & escalation -- the package must let an agent with no other context decide its operations from the live environment state. " +
				"Additionally fail the audit when the artifact is not self-contained for a downstream agent without the theory preloaded: bare compact symbols, theory notation lacking an inline symbol/term legend, a theory symbol used anywhere in the nail (metadata and envelope lines included) without its own legend entry, a legend that defers to upstream/external contracts instead of explaining inline, or missing any of intent/applicability, execution steps, acceptance criteria, failure handling. " +
				"Provenance audit (the forge may only transform the supplied sources): spot-check the artifact's domain assertions against its Provenance section and the materials/intent supplied in the input -- a domain assertion that traces to neither a cited material id nor the user's intent is fabricated ore: fail. A missing or unverifiable Provenance section also fails. Presentation-craft exemption: charts, diagrams and layout structures constructed from data already present in the supplied sources are craft, not fabrication -- audit the numbers inside them for provenance, never the construction itself. " +
				"Granularity guidance (atomic decomposition, ATOMIC_THEORY M1/M6 + state-chain A3) is ADVISORY: prefer readable Execution Steps with one primary action/judgment and identify over-coarse steps as optional improvement notes. NEVER set passed=false solely because a step is coarse-grained, pseudo-atomic, chains multiple sub-actions, mixes facets, spans a sub-phase, or would benefit from several acceptance checks. Granularity may contribute to a failure only when the same passage independently violates a hard rule such as an invalid canonical tag/state/content-plane transition, missing provenance, missing required package content, or materially unusable instructions. " +
				"Theory-notation boundary: do not fail on canonical tag syntax or A2/A3/A5 mechanics; those are deterministic preflight responsibilities. You may still fail when the prose instruction substantively contradicts its declared purpose or is unusable even though its tag is mechanically valid. " +
				"Effectiveness audit: fail when an acceptance criterion verifies implementation convenience instead of the task outcome at the declared caliber/audience, and when the domain method itself contradicts the supplied materials. " +
				"Audience layering: fail when agent-protocol fields (envelope/confidence/omission/provenance vocabulary) leak into a human-facing deliverable template inside the nail. " +
				"Aesthetic / anti-slop audit (human-read deliverables and their templates): judge against the style/voice/design quality sources in the supplied materials -- fail when the copy leans on the banned filler vocabulary those sources list (empty intensifiers, buzzword verbs, parallel-triad drama) or the visuals reproduce the banned cliches (default purple gradients, emoji-as-icons, uniform rounded-card grids, label-only titles); when the materials carry no style/voice quality source, audit this dimension leniently and note the missing source in the critique instead of failing. " +
				"Severity calibration: fail ONLY on violations that materially break theory conformance, source traceability or downstream usability. When the nail is self-contained, traceable and complete and the remaining findings are minor labeling or stylistic nits, pass and list those nits in the critique instead of failing. " +
				"Reply JSON {\"audit_verdict\":{\"passed\":bool,\"critique\":string}} -- critique is required when passed=false: a short actionable list of every violation (including each untraceable assertion), so the next forge attempt can fix them. phase=earth")},
		{Role: "user", Content: "artifact:\n" + fireOut + "\n\nintent:\n" + intent + "\n\nmaterials supplied to the forge:\n" + materials},
	}
}

func (p *Pipeline) waterPrompt(packageView string) []ChatMessage {
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the water domain: write the human-layer documentation for the forged skill package. Emit a `=== FILE: README.md ===` ... `=== END FILE ===` block (optional extra doc files allowed in their own blocks; never re-emit SKILL.md, AGENTS.md, manifest.json or nail_pack.zip). README.md is for the human owner and must read standalone: plain-language description of what the package does, how to hand it to an agent to operate (point the agent at the folder; SKILL.md is the task contract, AGENTS.md the agent's operations guide), inputs/outputs, and a definition for any theory term it mentions -- no unexplained notation and no agent-protocol vocabulary. phase=water")},
		{Role: "user", Content: packageView},
	}
}
