package forgeworker

import (
	"fmt"
	"regexp"
	"strings"
)

// Deterministic A2/A3/A5 validator. The shape lint proves that every
// Execution Step has a canonical-looking tag; this validator proves that the
// tags form a legal chain before an expensive earth call is made.
type theorySemanticLintResult struct {
	StepCount int
	Issues    []string
}

func (r theorySemanticLintResult) Passed() bool { return len(r.Issues) == 0 }

func (r theorySemanticLintResult) Critique() string {
	return "deterministic theory-semantics lint failed -- fix every A2/A3/A5 issue together: " +
		strings.Join(r.Issues, "; ") +
		". A5 repair rule: the first step on a new content plane must be an explicit 變 bridge and 變 must change state. " +
		"If that step currently preserves state, do not merely relabel 保 as 變; insert a separate state-changing 變 bridge, then update adjacent input/output states so the full A3 chain remains continuous."
}

type theoryAtomTag struct {
	Transform rune
	Input     rune
	Output    rune
	Plane     rune
}

var theorySemanticTagRe = regexp.MustCompile(
	`\[\s*([保構构變変变判生])\s*·\s*([無无生構构判成外])\s*→\s*([無无生構构判成外])\s*·\s*([LKDCM])·([^·\]\s]+)·([^·\]\s]+)\s*\]`,
)

func lintTheorySemantics(skillMD string) theorySemanticLintResult {
	section, ok := executionStepsSection(skillMD)
	if !ok {
		return theorySemanticLintResult{}
	}
	steps := conformanceSplitSteps(section)
	result := theorySemanticLintResult{StepCount: len(steps)}
	atoms := make([]theoryAtomTag, 0, len(steps))
	indices := make([]int, 0, len(steps))
	for i, step := range steps {
		match := theorySemanticTagRe.FindStringSubmatch(step)
		if len(match) == 0 {
			// Shape failures are reported by lintTheoryConformance. Skipping here
			// avoids two contradictory messages for the same malformed tag.
			continue
		}
		atom := theoryAtomTag{
			Transform: normalizeTheoryRune([]rune(match[1])[0]),
			Input:     normalizeTheoryRune([]rune(match[2])[0]),
			Output:    normalizeTheoryRune([]rune(match[3])[0]),
			Plane:     []rune(match[4])[0],
		}
		atoms = append(atoms, atom)
		indices = append(indices, i+1)
		if reason := validateA2Transition(atom); reason != "" {
			result.Issues = append(result.Issues, fmt.Sprintf("step %d A2: %s", i+1, reason))
		}
	}

	for i := 1; i < len(atoms); i++ {
		prev, current := atoms[i-1], atoms[i]
		prevIndex, currentIndex := indices[i-1], indices[i]
		if prev.Output != current.Input {
			result.Issues = append(result.Issues, fmt.Sprintf(
				"steps %d→%d A3: previous output %c does not equal next input %c",
				prevIndex, currentIndex, prev.Output, current.Input))
		}
		if prev.Plane != current.Plane && current.Transform != '變' {
			result.Issues = append(result.Issues, fmt.Sprintf(
				"steps %d→%d A5: plane %c→%c requires the next step to be an explicit 變 bridge",
				prevIndex, currentIndex, prev.Plane, current.Plane))
		}
	}
	for i, atom := range atoms {
		if atom.Input == '外' {
			result.Issues = append(result.Issues, fmt.Sprintf("step %d A3: 外 is a terminal sink and cannot be an input", indices[i]))
		}
		if atom.Output == '外' && i != len(atoms)-1 {
			result.Issues = append(result.Issues, fmt.Sprintf("step %d A3: 外 may only be the final output", indices[i]))
		}
	}
	return result
}

func normalizeTheoryRune(r rune) rune {
	switch r {
	case '无':
		return '無'
	case '构':
		return '構'
	case '変', '变':
		return '變'
	default:
		return r
	}
}

func validateA2Transition(atom theoryAtomTag) string {
	pair := string([]rune{atom.Input, atom.Output})
	switch atom.Transform {
	case '保':
		if atom.Input != atom.Output {
			return fmt.Sprintf("保 must preserve state, got %c→%c", atom.Input, atom.Output)
		}
	case '變':
		if atom.Input == atom.Output {
			return fmt.Sprintf("變 must change state, got %c→%c", atom.Input, atom.Output)
		}
	case '構':
		if pair != "生構" && pair != "構生" {
			return fmt.Sprintf("構 permits 生→構 or 構→生, got %c→%c", atom.Input, atom.Output)
		}
	case '判':
		if pair != "構判" && pair != "判構" {
			return fmt.Sprintf("判 permits 構→判 or 判→構, got %c→%c", atom.Input, atom.Output)
		}
	case '生':
		if pair != "無生" && pair != "判成" {
			return fmt.Sprintf("生 permits 無→生 or 判→成, got %c→%c", atom.Input, atom.Output)
		}
	}
	return ""
}

// normalizeA2Transforms repairs protocol metadata only: prose, states,
// content facets and step order stay unchanged. A3/A5 and terminal-state
// defects are never rewritten and remain hard lint failures.
func normalizeA2Transforms(skillMD string) (string, int) {
	lines := strings.Split(skillMD, "\n")
	inSteps, headingLevel := false, 0
	repaired := 0
	var previousPlane rune
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			level := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
			title := strings.ToLower(strings.TrimSpace(strings.TrimLeft(trimmed, "#")))
			if !inSteps {
				for _, marker := range stepSectionMarkers {
					if strings.Contains(title, marker) {
						inSteps, headingLevel = true, level
						break
					}
				}
				continue
			}
			if level <= headingLevel {
				inSteps = false
			}
		}
		if !inSteps {
			continue
		}
		lines[i] = theorySemanticTagRe.ReplaceAllStringFunc(line, func(tag string) string {
			parts := theorySemanticTagRe.FindStringSubmatch(tag)
			indices := theorySemanticTagRe.FindStringSubmatchIndex(tag)
			if len(parts) == 0 || len(indices) < 4 {
				return tag
			}
			atom := theoryAtomTag{
				Transform: normalizeTheoryRune([]rune(parts[1])[0]),
				Input:     normalizeTheoryRune([]rune(parts[2])[0]),
				Output:    normalizeTheoryRune([]rune(parts[3])[0]),
				Plane:     []rune(parts[4])[0],
			}
			want := atom.Transform
			switch {
			case previousPlane != 0 && previousPlane != atom.Plane && atom.Input != atom.Output:
				// A5 requires the first atom on the new plane to be an explicit
				// 變 bridge. A2 permits 變 for every state-changing pair, including
				// pairs that also have a more specific transform.
				want = '變'
			case validateA2Transition(atom) != "":
				want = canonicalTransformForPair(atom.Input, atom.Output)
			}
			previousPlane = atom.Plane
			if want == 0 || atom.Transform == want {
				return tag
			}
			repaired++
			return tag[:indices[2]] + string(want) + tag[indices[3]:]
		})
	}
	return strings.Join(lines, "\n"), repaired
}

func canonicalTransformForPair(input, output rune) rune {
	if input == output {
		return '保'
	}
	pair := string([]rune{input, output})
	switch pair {
	case "生構", "構生":
		return '構'
	case "構判", "判構":
		return '判'
	case "無生", "判成":
		return '生'
	default:
		return '變'
	}
}
