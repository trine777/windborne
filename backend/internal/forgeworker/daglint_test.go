package forgeworker

import "testing"

// wellFormedDag is the canonical 2-node executable composition: an entry node
// from user_input + a terminal node chained off it, both with canonical atom
// tags and a valid output_from.
const wellFormedDag = `dag:
  nodes:
    - id: n1
      module: ingest
      atom: "构 · 无→构 · L·s·m"
      input_from: [user_input]
      produces: parsed transcript
    - id: n2
      module: score
      atom: "判 · 构→判 · K·g·m"
      input_from: [n1]
      produces: ranked issues
  output_from: n2
`

func TestLintDagWellFormed(t *testing.T) {
	if r := lintDag(wellFormedDag); !r.Passed() {
		t.Fatalf("well-formed dag should pass, got issues: %v", r.Issues)
	}
}

func TestLintDagViolations(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{"not yaml", "this: : : not valid"},
		{"too few nodes", `dag:
  nodes:
    - id: n1
      atom: "构 · 无→构 · L·s·m"
      input_from: [user_input]
  output_from: n1
`},
		{"duplicate id", `dag:
  nodes:
    - id: n1
      atom: "构 · 无→构 · L·s·m"
      input_from: [user_input]
    - id: n1
      atom: "判 · 构→判 · K·g·m"
      input_from: [n1]
  output_from: n1
`},
		{"non-canonical atom", `dag:
  nodes:
    - id: n1
      atom: "raw->struct"
      input_from: [user_input]
    - id: n2
      atom: "判 · 构→判 · K·g·m"
      input_from: [n1]
  output_from: n2
`},
		{"empty input_from", `dag:
  nodes:
    - id: n1
      atom: "构 · 无→构 · L·s·m"
      input_from: []
    - id: n2
      atom: "判 · 构→判 · K·g·m"
      input_from: [n1]
  output_from: n2
`},
		{"forward/dangling edge", `dag:
  nodes:
    - id: n1
      atom: "构 · 无→构 · L·s·m"
      input_from: [user_input]
    - id: n2
      atom: "判 · 构→判 · K·g·m"
      input_from: [n3]
  output_from: n2
`},
		{"no user_input entry", `dag:
  nodes:
    - id: n1
      atom: "构 · 无→构 · L·s·m"
      input_from: [n2]
    - id: n2
      atom: "判 · 构→判 · K·g·m"
      input_from: [n1]
  output_from: n2
`},
		{"bad output_from", `dag:
  nodes:
    - id: n1
      atom: "构 · 无→构 · L·s·m"
      input_from: [user_input]
    - id: n2
      atom: "判 · 构→判 · K·g·m"
      input_from: [n1]
  output_from: n9
`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if r := lintDag(c.yaml); r.Passed() {
				t.Fatalf("%s: expected dag lint to fail, but it passed", c.name)
			}
		})
	}
}
