package forgeworker

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Deterministic DAG lint. Prose SKILL.md Execution Steps are not composable;
// dag.yaml is the nail's executable composition -- every step rendered as a
// module node, chained by input_from edges (the data flow). This lint makes
// "the skill is a runnable DAG of modules" a computable gate: it parses
// dag.yaml and rejects when it is not a well-formed DAG (missing/duplicate ids,
// non-canonical atom tags, edges that reference a non-prior node, no entry from
// user_input, or a bad output_from). Gated by Cfg.DagLintEnabled.
const dagMaxIssues = 8

type dagNode struct {
	ID        string   `yaml:"id"`
	Module    string   `yaml:"module"`
	Atom      string   `yaml:"atom"`
	InputFrom []string `yaml:"input_from"`
	Produces  string   `yaml:"produces"`
}

type dagDoc struct {
	Dag struct {
		Nodes      []dagNode `yaml:"nodes"`
		OutputFrom string    `yaml:"output_from"`
	} `yaml:"dag"`
}

type dagLintResult struct {
	Issues []string
}

func (r dagLintResult) Passed() bool { return len(r.Issues) == 0 }

func (r dagLintResult) Critique() string {
	return "deterministic dag lint failed -- dag.yaml must be a well-formed executable composition (a DAG chaining the Execution Steps as modules): " +
		strings.Join(r.Issues, "; ") +
		". Emit `dag:\\n  nodes:\\n    - id: n1\\n      module: <name>\\n      atom: \"<transform> · <state>→<state> · <facet>\"  # same canonical tag as the matching Execution Step\\n      input_from: [user_input]   # or earlier node ids\\n      produces: <one-line>\\n    ...\\n  output_from: <terminal node id>`. One node per Execution Step, in order; input_from edges may reference ONLY user_input or earlier nodes (keeps it acyclic)."
}

func (r *dagLintResult) add(format string, a ...any) {
	if len(r.Issues) < dagMaxIssues {
		r.Issues = append(r.Issues, fmt.Sprintf(format, a...))
	}
}

// lintDag validates the dag.yaml composition. A missing dag.yaml is handled by
// the caller (so a disabled lint never demands it); here dagYaml is the file
// body. The atom tag of each node must be canonical (same closed sets as the
// theory-conformance lint).
func lintDag(dagYaml string) dagLintResult {
	res := dagLintResult{}
	var doc dagDoc
	if err := yaml.Unmarshal([]byte(dagYaml), &doc); err != nil {
		res.add("dag.yaml is not valid YAML (%v)", err)
		return res
	}
	nodes := doc.Dag.Nodes
	if len(nodes) < 2 {
		res.add("dag.nodes has %d node(s); a composition needs >=2 chained modules", len(nodes))
		return res
	}
	seen := map[string]bool{}
	entryFromUser := false
	for i, n := range nodes {
		if strings.TrimSpace(n.ID) == "" {
			res.add("node %d has an empty id", i+1)
			continue
		}
		if seen[n.ID] {
			res.add("duplicate node id %q", n.ID)
		}
		if strings.TrimSpace(n.Atom) == "" ||
			!conformanceTransformRe.MatchString(n.Atom) ||
			!conformanceStateRe.MatchString(n.Atom) ||
			!conformanceFacetRe.MatchString(n.Atom) {
			res.add("node %q: atom is not a canonical [transform · state→state · facet] tag", n.ID)
		}
		if len(n.InputFrom) == 0 {
			res.add("node %q: input_from is empty (every module consumes user_input or an earlier node)", n.ID)
		}
		for _, ref := range n.InputFrom {
			ref = strings.TrimSpace(ref)
			if ref == "user_input" {
				entryFromUser = true
				continue
			}
			// Edges may reference ONLY a node defined earlier -> acyclic by
			// construction; a forward/dangling ref is rejected.
			if !seen[ref] {
				res.add("node %q: input_from %q is not user_input nor an earlier node", n.ID, ref)
			}
		}
		seen[n.ID] = true
	}
	if !entryFromUser {
		res.add("no node takes input_from: [user_input]; the DAG has no entry point")
	}
	out := strings.TrimSpace(doc.Dag.OutputFrom)
	if out == "" {
		res.add("dag.output_from is empty; name the terminal node")
	} else if !seen[out] {
		res.add("dag.output_from %q is not a defined node id", out)
	}
	return res
}

// dagYamlSchemaHint is the canonical dag.yaml shape -- shared by the fire
// prompt (what to emit) and the missing-file critique (what was expected) so
// the two never drift.
const dagYamlSchemaHint = "a `=== FILE: dag.yaml ===` block whose body is `dag:` with `nodes:` (one node per Execution Step, in order) and `output_from:`. Each node carries: `id` (unique, n1..nN), `module` (short name), `atom` (the SAME canonical `[<transform> · <state>→<state> · <facet>]` tag as the matching Execution Step), `input_from` (a list naming ONLY `user_input` or EARLIER node ids -- this keeps the graph acyclic), and `produces` (one line). Need >=2 nodes; at least one node must take `input_from: [user_input]`; `output_from` names the terminal node id."

// dagMissingCritique tells fire to emit the dag.yaml the DAG lint requires.
func dagMissingCritique() string {
	return "deterministic dag lint: the package is missing dag.yaml (the nail's executable composition). Emit " + dagYamlSchemaHint
}

// dagPackageContract is appended to the fire system prompt when the DAG lint is
// on, so fire emits dag.yaml alongside SKILL.md/AGENTS.md.
const dagPackageContract = " Executable composition -- ALSO emit " + dagYamlSchemaHint
