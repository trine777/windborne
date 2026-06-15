package forgeworker

import (
	"fmt"
	"regexp"
	"strings"
)

// Deterministic theory-conformance lint ("1强制"). The fire contract requires
// every execution step to carry a canonical NailForge atomic-algebra tag
// [<transform> · <state>→<state> · <facet>]; a prompt instruction alone is a
// soft constraint a weak model can drop. This lint turns it into a computable
// gate: it extracts SKILL.md's Execution Steps and rejects the fire attempt
// (same reforge semantics as symbol/granularity lint, before spending earth
// tokens) when a step lacks a conformant tag --
//   transform_type ∈ {保,構,變,判,生,成,器}
//   state         ∈ {無,構,變,判,生,成,外}  (one state→state transition)
//   content_facet  = <plane>·<sub>·<sub>, plane ∈ {L,K,D,C,M}
// Earth's LLM audit checks the same thing (earthPrompt theory-notation
// conformance), so fire(produce) + lint(deterministic gate) + earth(verify)
// triple-guard "符合理论". Simplified CJK variants (构/変/变, 无) are accepted so
// equivalent notation is never mis-flagged.
const conformanceMaxReports = 8

type conformanceLintResult struct {
	SectionFound  bool
	StepCount     int
	NonConformant []string
}

// Passed is lenient on absence (no section / no numbered steps -> defer to the
// package/granularity/earth gates) and strict on presence: any step that lacks
// a conformant tag fails.
func (r conformanceLintResult) Passed() bool { return len(r.NonConformant) == 0 }

func (r conformanceLintResult) Critique() string {
	return "deterministic theory-conformance lint failed -- every execution step must END with a canonical NailForge atomic-algebra tag [<transform> · <state>→<state> · <facet>] using EXACT CJK symbols (transform ∈ {保,構,變,判,生,成,器}; state ∈ {無,構,變,判,生,成,外}; facet = <plane>·<sub>·<sub>, plane ∈ {L,K,D,C,M}). Non-conformant: " +
		strings.Join(r.NonConformant, "; ") +
		". Rewrite each flagged step so it ends with a tag like [構 · 無→構 · L·s·m]; never use ad-hoc notation (raw→struct, St(...)) and never omit the bracket."
}

var (
	conformanceTagRe       = regexp.MustCompile(`\[([^\]]*)\]`)
	conformanceTransformRe = regexp.MustCompile(`[保構构變変变判生成器]`)
	conformanceStateRe     = regexp.MustCompile(`[無无構构變変变判生成外]\s*→\s*[無无構构變変变判生成外]`)
	conformanceFacetRe     = regexp.MustCompile(`[LKDCM]·`)
	// Steps appear EITHER as ordered-list markers ("1. ", "2) ") OR as
	// heading-style subsections ("### Step 1 — ...", "#### 步骤 1"). The real
	// fire output uses the heading form, which splitNumberedSteps (ordered-list
	// only) silently misses -- so the conformance gate needs its own splitter
	// that recognises both, otherwise it no-ops on real nails.
	conformanceStepMarkerRe = regexp.MustCompile(`^(?:\s*\d+[.)、]\s+|#{2,6}\s*(?:Step|步骤|步)\s*\d+)`)
)

// conformanceSplitSteps groups the section into steps by either marker form.
func conformanceSplitSteps(section string) []string {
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
		if conformanceStepMarkerRe.MatchString(raw) {
			flush()
			open = true
			current = []string{conformanceStepMarkerRe.ReplaceAllString(raw, "")}
			continue
		}
		if open {
			current = append(current, raw)
		}
	}
	flush()
	return steps
}

// lintTheoryConformance extracts the SKILL.md Execution Steps section and flags
// any numbered step without a conformant canonical tag. A step is conformant
// when ANY bracket in it carries all three components (so a [material m1]
// citation bracket alongside the tag does not cause a false negative).
func lintTheoryConformance(skillMD string) conformanceLintResult {
	section, found := executionStepsSection(skillMD)
	if !found {
		return conformanceLintResult{}
	}
	steps := conformanceSplitSteps(section)
	res := conformanceLintResult{SectionFound: true, StepCount: len(steps)}
	for i, step := range steps {
		if len(res.NonConformant) >= conformanceMaxReports {
			break
		}
		conformant := false
		for _, m := range conformanceTagRe.FindAllStringSubmatch(step, -1) {
			label := m[1]
			if conformanceTransformRe.MatchString(label) &&
				conformanceStateRe.MatchString(label) &&
				conformanceFacetRe.MatchString(label) {
				conformant = true
				break
			}
		}
		if !conformant {
			res.NonConformant = append(res.NonConformant,
				fmt.Sprintf("step %d: no conformant [transform · state→state · facet] tag", i+1))
		}
	}
	return res
}
