package forgeworker

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Deterministic symbol-coverage lint (站主 2026-06-12: the v3 real forge
// shipped Ω3/Π1 in envelope lines without legend entries and even deferred
// to "upstream contracts" -- earth's form audit produced a false negative).
// This guard runs after each fire attempt and before the earth audit: it
// extracts every theory-symbol token from the nail and verifies the
// Symbol & Term Legend section defines it. A gap rejects the attempt with
// the same reforge semantics as an earth rejection (critique feeds the
// next fire attempt), without spending earth tokens on a known-bad nail.

// theorySymbolRe matches the Tier0 alphanumeric symbol families: Ω/Π
// postulates and the A (atom laws), M (atom structure), X (resolution)
// numbered rules. Word boundaries are enforced separately because Go
// regexp has no lookbehind and bare \b misfires around Ω/Π.
var theorySymbolRe = regexp.MustCompile(`(Ω|Π|[AMX])[0-9]+`)

// cjkMarkerRe matches the manual's transform-type hanzi markers, but only
// when typeset as an isolated token (`生`, 「構」, 【判】, **変**): bare
// occurrences inside normal prose (生成, 保留...) are not symbol usage.
var cjkMarkerRe = regexp.MustCompile("`([生構构判変变保])`|「([生構构判変变保])」|【([生構构判変变保])】|\\*\\*([生構构判変变保])\\*\\*")

// versionStringRe matches NailForge version codes (S0.1-E0-A0-L1-Q3 style):
// hyphen-joined axis tokens are file-metadata versioning, not theory-symbol
// usage, and are stripped before extraction to avoid false rejections.
var versionStringRe = regexp.MustCompile(`S[0-9]+(?:\.[0-9]+)?(?:-[A-Z]+[0-9]+)+`)

// legendHeadingMarkers identify the legend section heading (English and
// Chinese forms seen in forged nails).
var legendHeadingMarkers = []string{"legend", "符号", "符號", "术语", "術語"}

type symbolLintResult struct {
	LegendFound bool
	Used        []string // distinct symbols used outside the legend section
	Missing     []string // used symbols absent from the legend section
}

func (r symbolLintResult) Passed() bool {
	return len(r.Used) == 0 || (r.LegendFound && len(r.Missing) == 0)
}

// Critique renders the reforge feedback in the same actionable-list style
// earth critiques use.
func (r symbolLintResult) Critique() string {
	if !r.LegendFound {
		return "deterministic symbol-coverage lint failed: the nail uses theory symbols (" +
			strings.Join(r.Used, ", ") + ") but has no Symbol & Term Legend section. " +
			"Add the legend section and give every symbol used anywhere in the nail (metadata and envelope lines included) its own one-line plain-language entry."
	}
	return "deterministic symbol-coverage lint failed: these theory symbols are used in the nail but have no entry in the Symbol & Term Legend: " +
		strings.Join(r.Missing, ", ") + ". " +
		"Every theory symbol used anywhere in the nail (metadata and envelope lines included) needs its own legend entry; deferring to upstream or external contracts instead of an inline entry is forbidden."
}

// lintSymbolCoverage checks that every theory symbol used in the nail body
// is defined in the legend section. Nails that use no theory symbols pass
// without a legend (the prompt contract still asks for one; the lint only
// enforces what it can decide deterministically).
func lintSymbolCoverage(nail string) symbolLintResult {
	legend, legendFound := legendSection(nail)
	body := nail
	if legendFound {
		body = strings.Replace(nail, legend, "", 1)
	}
	body = versionStringRe.ReplaceAllString(body, "")

	seen := map[string]bool{}
	var used []string
	record := func(sym string) {
		if !seen[sym] {
			seen[sym] = true
			used = append(used, sym)
		}
	}
	for _, loc := range theorySymbolRe.FindAllStringIndex(body, -1) {
		if isolatedToken(body, loc[0], loc[1]) {
			record(body[loc[0]:loc[1]])
		}
	}
	for _, groups := range cjkMarkerRe.FindAllStringSubmatch(body, -1) {
		for _, g := range groups[1:] {
			if g != "" {
				record(g)
			}
		}
	}
	sort.Strings(used)

	var missing []string
	for _, sym := range used {
		if !legendCovers(legend, sym) {
			missing = append(missing, sym)
		}
	}
	return symbolLintResult{LegendFound: legendFound, Used: used, Missing: missing}
}

// isolatedToken reports whether the [start,end) match is not embedded in a
// larger alphanumeric word (rules out SHA256-style identifiers and ids).
func isolatedToken(s string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:start])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	if end < len(s) {
		r, _ := utf8.DecodeRuneInString(s[end:])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// legendCovers reports whether the legend text defines the symbol: the
// alphanumeric families must appear as an isolated token; a CJK marker
// char just needs to be present.
func legendCovers(legend, sym string) bool {
	if legend == "" {
		return false
	}
	if utf8.RuneCountInString(sym) == 1 && !strings.ContainsAny(sym, "0123456789") {
		return strings.Contains(legend, sym)
	}
	for idx := 0; ; {
		i := strings.Index(legend[idx:], sym)
		if i < 0 {
			return false
		}
		abs := idx + i
		if isolatedToken(legend, abs, abs+len(sym)) {
			return true
		}
		idx = abs + len(sym)
	}
}

// legendSection extracts the legend section: from the first markdown
// heading whose title carries a legend marker to the next heading of the
// same or higher level.
func legendSection(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	start, level := -1, 0
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if !strings.HasPrefix(t, "#") {
			continue
		}
		title := strings.TrimLeft(t, "#")
		lvl := len(t) - len(title)
		if start == -1 {
			lower := strings.ToLower(title)
			for _, marker := range legendHeadingMarkers {
				if strings.Contains(lower, marker) {
					start, level = i, lvl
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
