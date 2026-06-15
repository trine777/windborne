package forgeworker

import (
	"fmt"
	"regexp"
	"strings"
)

// Deterministic granularity lint (forge_order_loop_spec §A-atomism B). The
// 2026-06 product-form shift from organ_nail.yaml/action_nail.yaml to
// markdown SKILL.md packs dropped the atomic-decomposition carrier:
// execution steps regressed into coarse prose paragraphs ("伪原子/粗切分")
// that bundle several atoms into one step. This guard runs after the
// symbol-coverage lint and before the earth audit: it extracts SKILL.md's
// Execution Steps section and flags any step whose computable complexity
// (sub-action count, sentence count, length) is too high to be a single
// atom (ATOMIC_THEORY: one execution step = one atomic action/judgment;
// an H1-over-threshold step must be split further). A coarse step rejects
// the fire attempt with the same reforge semantics as an earth rejection
// (the critique feeds the next fire attempt), without spending earth
// tokens on a known-too-coarse nail.

// stepMarkerRe matches an ordered-list step marker ("1. ", "2) ", "3、").
var stepMarkerRe = regexp.MustCompile(`^\s*\d+[.)、]\s+`)

// sentenceTerminatorRe matches sentence boundaries across CJK + ASCII.
var sentenceTerminatorRe = regexp.MustCompile(`[.。!！?？;；]`)

// stepSectionMarkers identify the Execution Steps heading (English contract
// form + Chinese forms seen in real nails).
var stepSectionMarkers = []string{"execution steps", "执行步骤", "操作步骤", "步骤"}

// subActionMarkers are sequencing/conjunction tokens whose presence inside a
// single step signals multiple atoms welded together. Matched on the
// lower-cased step text; CJK markers are matched verbatim.
var subActionMarkers = []string{
	"然后", "接着", "随后", "之后", "再", "其次", "并且", "同时", "以及",
	" and then ", "; then ", ", then ", " then ", " and ", "；", "，并",
}

// Granularity lint thresholds. A step is coarse when it is long enough to
// judge AND carries too many distinct sub-actions, or when it is grossly
// oversized on its own. "放大粒度,控制在最大原子数": a step is treated as one
// atom of bounded size -- it may bundle up to granularityMaxSubActions-1
// sub-actions before it counts as multi-atom. Raised from the original 4 (which
// flagged ordinary 4-5 action steps and caused reforge churn / forge failure on
// complex intents) to 8, so only genuinely welded sub-phases (8+ sub-actions or
// >1200 runes) trip the guard; borderline steps pass and forges converge.
const (
	granularityMinRunesToJudge  = 80
	granularityMaxSubActions    = 8
	granularityMaxStepRunes     = 1200
	granularityMaxCoarseReports = 6
)

type granularityLintResult struct {
	SectionFound bool
	StepCount    int
	// Coarse lists one human-readable finding per over-coarse step.
	Coarse []string
}

func (r granularityLintResult) Passed() bool { return len(r.Coarse) == 0 }

// Critique renders the reforge feedback in the same actionable-list style
// the earth/symbol/package lints use.
func (r granularityLintResult) Critique() string {
	return "deterministic granularity lint failed -- these execution steps weld too many sub-actions into one step (a step may bundle a few closely-related sub-actions, but these are whole sub-phases): " +
		strings.Join(r.Coarse, "; ") +
		". Split ONLY each flagged step into several numbered steps so no single step strings together a long chain of distinct actions with 然后/并/and/then; leave the already-fine steps unchanged."
}

// lintGranularity extracts the SKILL.md Execution Steps section and flags
// over-coarse steps. A nail without an Execution Steps section (or without
// numbered steps) passes -- the lint only enforces what it can decide
// deterministically.
func lintGranularity(skillMD string) granularityLintResult {
	section, found := executionStepsSection(skillMD)
	if !found {
		return granularityLintResult{}
	}
	steps := splitNumberedSteps(section)
	res := granularityLintResult{SectionFound: true, StepCount: len(steps)}
	for i, step := range steps {
		if coarse, why := stepIsCoarse(step); coarse {
			if len(res.Coarse) >= granularityMaxCoarseReports {
				break
			}
			res.Coarse = append(res.Coarse, fmt.Sprintf("step %d (%s)", i+1, why))
		}
	}
	return res
}

// executionStepsSection returns the body of the Execution Steps section:
// from its heading to the next heading of the same or higher level.
func executionStepsSection(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	start, level := -1, 0
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if !strings.HasPrefix(t, "#") {
			continue
		}
		title := strings.TrimSpace(strings.TrimLeft(t, "#"))
		lvl := len(t) - len(strings.TrimLeft(t, "#"))
		if start == -1 {
			lower := strings.ToLower(title)
			for _, marker := range stepSectionMarkers {
				if strings.Contains(lower, marker) {
					start, level = i+1, lvl
					break
				}
			}
			continue
		}
		if lvl <= level {
			return strings.Join(lines[start:i], "\n"), true
		}
	}
	if start >= 0 {
		return strings.Join(lines[start:], "\n"), true
	}
	return "", false
}

// splitNumberedSteps groups the section lines into steps: a numbered-list
// marker opens a step, following lines (sub-bullets, continuations) accrue
// to it until the next marker.
func splitNumberedSteps(section string) []string {
	var steps []string
	var current []string
	open := false
	flush := func() {
		if open {
			steps = append(steps, strings.TrimSpace(strings.Join(current, "\n")))
		}
		current = nil
	}
	for _, raw := range strings.Split(section, "\n") {
		if stepMarkerRe.MatchString(raw) {
			flush()
			open = true
			current = []string{stepMarkerRe.ReplaceAllString(raw, "")}
			continue
		}
		if open {
			current = append(current, raw)
		}
	}
	flush()
	return steps
}

// stepIsCoarse decides whether one step bundles too many atoms.
func stepIsCoarse(step string) (bool, string) {
	runeLen := len([]rune(strings.TrimSpace(step)))
	if runeLen == 0 {
		return false, ""
	}
	if runeLen > granularityMaxStepRunes {
		return true, fmt.Sprintf("%d chars -- oversized, split into atomic steps", runeLen)
	}
	if runeLen < granularityMinRunesToJudge {
		return false, ""
	}
	sentences := len(sentenceTerminatorRe.FindAllString(step, -1))
	markers := countSubActionMarkers(step)
	subActions := sentences
	if markers > subActions {
		subActions = markers
	}
	if subActions >= granularityMaxSubActions {
		return true, fmt.Sprintf("~%d sub-actions in one step -- decompose into one atom each", subActions)
	}
	return false, ""
}

func countSubActionMarkers(step string) int {
	lower := strings.ToLower(step)
	n := 0
	for _, m := range subActionMarkers {
		n += strings.Count(lower, m)
	}
	return n
}
