package forgeworker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
)

// maybeDecompose runs the decomposition node before fire (forge_order_loop_spec
// §13.4): the LLM proposes the N independent SKILL packages the intent should
// split into, the control plane ladders the billed tier on N, and when
// N > PackagesPerUnit it opens the selection gate (the worker pauses for the
// owner, exactly like a clarify pause). On resume the decided plan is read
// back so the worker proceeds to fire with the kept packages without
// re-proposing (N never drifts). It returns paused=true when the gate
// suspended the forge (caller acks; the owner's decision re-enqueues from
// wind), and the kept package scope folded into the fire context.
func (p *Pipeline) maybeDecompose(ctx context.Context, r *run, windOut string, log *slog.Logger) (paused bool, scope string, err error) {
	if !p.Cfg.DecompEnabled {
		return false, "", nil
	}

	// Resume path: a decided plan is authoritative -- use it, do not
	// re-propose (determinism + no wasted tokens). The decompose ok report
	// is dropped by the control plane's out-of-order guard on rerun.
	if plan, perr := p.Control.Decomposition(ctx, r.forgeID); perr != nil {
		// A read failure must not strand a held reservation; fall through to
		// re-propose (idempotent: a decided plan would have short-circuited).
		log.Warn("decomposition read failed; re-running decompose node", slog.String("error", perr.Error()))
	} else if plan != nil && plan.Status == "decided" {
		return false, renderDecompScope(plan.SelectedPackages()), nil
	}

	out, tok, err := p.llmCall(ctx, r, "decompose", "clarifying", p.decomposePrompt(r, windOut))
	if err != nil {
		return false, "", p.fail(ctx, r, "decompose", "clarifying", "decompose_failed", err, log)
	}
	packages := parseDecomposition(out)
	if len(packages) == 0 {
		// Degrade: an unparseable proposal is treated as a single package
		// (tier 1, no gate) rather than stranding the forge.
		packages = []DecompositionPackage{{Title: skillName(r.intentBrief)}}
	}
	res, rerr := p.Control.RecordDecomposition(ctx, r.forgeID, packages)
	if rerr != nil {
		return false, "", p.fail(ctx, r, "decompose", "clarifying", "decompose_failed", rerr, log)
	}

	summary := map[string]any{
		"proposed_count": res.ProposedCount,
		"billed_units":   res.BilledUnits,
		"gate_required":  res.GateRequired,
	}
	if res.OverLimit {
		summary["over_limit"] = true
	}
	if res.GateRequired {
		summary["paused"] = true
	}
	if gerr := p.okAndGate(ctx, r, "decompose", "clarifying", "", tok, summary); gerr != nil {
		return false, "", p.fail(ctx, r, "decompose", "clarifying", "decompose_failed", gerr, log)
	}
	if res.GateRequired {
		log.Info("forge paused for decomposition selection gate",
			slog.Int("proposed", res.ProposedCount), slog.Int("billed_units", res.BilledUnits),
			slog.Bool("over_limit", res.OverLimit))
		return true, "", nil
	}
	return false, renderDecompScope(packages), nil
}

// renderDecompScope renders the kept packages into the fire-context block so
// the forged skill package covers exactly the selected independent
// sub-skills (forge_order_loop_spec §13.4). Empty when there is no plan
// (decomposition disabled / single trivial package).
func renderDecompScope(packages []DecompositionPackage) string {
	if len(packages) <= 1 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Decomposition scope (the owner approved this intent as the following independent SKILL packages; the forged package must cover all of them as cohesive sub-skills, each self-contained):\n")
	for i, pkg := range packages {
		fmt.Fprintf(&b, "%d. %s\n", i+1, pkg.Title)
		for _, resp := range pkg.Responsibilities {
			fmt.Fprintf(&b, "   - %s\n", resp)
		}
	}
	return b.String()
}

// parseDecomposition reads the decompose router's reply. Lenient: a non-JSON
// or empty proposal returns no packages (the caller degrades to a single
// package), so a parse hiccup never strands the forge.
func parseDecomposition(out string) []DecompositionPackage {
	var v struct {
		Decomposition struct {
			Packages []struct {
				Title            string   `json:"title"`
				Responsibilities []string `json:"responsibilities"`
			} `json:"packages"`
		} `json:"decomposition"`
	}
	if err := json.Unmarshal([]byte(unfence(out)), &v); err != nil {
		return nil
	}
	packages := make([]DecompositionPackage, 0, len(v.Decomposition.Packages))
	for _, pkg := range v.Decomposition.Packages {
		title := strings.TrimSpace(pkg.Title)
		if title == "" {
			continue
		}
		resp := make([]string, 0, len(pkg.Responsibilities))
		for _, rr := range pkg.Responsibilities {
			if rr = strings.TrimSpace(rr); rr != "" {
				resp = append(resp, rr)
			}
		}
		packages = append(packages, DecompositionPackage{Title: title, Responsibilities: resp})
	}
	return packages
}

// decomposePrompt is the decomposition router (judge-only): it splits the
// user's intent into the minimal set of INDEPENDENT, separately-deliverable
// SKILL packages (forge_order_loop_spec §13.4). This is the nail-count axis,
// orthogonal to the hidden atomic decomposition INSIDE each package (which
// the fire/granularity discipline owns): do NOT count atomic steps here,
// count cohesive deliverable skills. A focused single-purpose intent is ONE
// package -- never inflate the count.
func (p *Pipeline) decomposePrompt(r *run, windOut string) []ChatMessage {
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the decomposition router: judge only, never produce the skill. Split the user's intent into the MINIMAL set of INDEPENDENT, separately-deliverable SKILL packages -- each package is one cohesive skill that could be forged and handed off on its own. " +
				"This is the deliverable-count axis: count cohesive skills, NOT the atomic execution steps inside any one skill (that finer decomposition is a separate concern handled during forging). " +
				"A focused, single-purpose intent is exactly ONE package -- do NOT split a single skill into artificial pieces, and do NOT inflate the count. Only propose multiple packages when the intent genuinely bundles several independent skills that a user would deliver/version/run separately. " +
				"For each package give a short title and 1-4 responsibility bullets. " +
				"Reply JSON {\"decomposition\":{\"packages\":[{\"title\":string,\"responsibilities\":[string]}]}}. phase=decompose")},
		{Role: "user", Content: "intent:\n" + p.userIntake(r, r.intentBrief) + "\n\ndraft spec:\n" + windOut},
	}
}
