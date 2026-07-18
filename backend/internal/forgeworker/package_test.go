package forgeworker

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func zipMembers(t *testing.T, raw []byte) map[string]bool {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	members := map[string]bool{}
	for _, f := range zr.File {
		members[f.Name] = true
	}
	return members
}

func manifestListsPath(manifest map[string]any, want string) bool {
	files, _ := manifest["files"].([]map[string]any)
	for _, file := range files {
		if file["path"] == want {
			return true
		}
	}
	rawFiles, _ := manifest["files"].([]any)
	for _, raw := range rawFiles {
		file, _ := raw.(map[string]any)
		if file["path"] == want {
			return true
		}
	}
	return false
}

const validAgentContext = `# Agent Operations Context

## Context Probe
Inspect the live inputs, dependencies, prior artifacts, and run traces before acting.

## Situation Routing
| situation | detection | action |
|---|---|---|
| first run | no valid output exists | execute the skill contract |
| re-run | a prior output exists | validate it before refreshing |
| missing or malformed inputs | a required input is absent or invalid | stop and report the exact defect |
| partially completed prior work | only some expected outputs exist | validate and resume the missing work |
| leftover failure state | a previous failure trace remains | diagnose it before retrying |

## Acceptance Self-Check
Run the acceptance probes from SKILL.md and record every observed result.

## Failure Handling & Escalation
Repair recoverable input errors; stop and report evidence for unsafe or ambiguous failures.

## State Convention
Record each run and its artifact checks in run_log.md for the next invocation.
`

func TestParsePackageMultiFile(t *testing.T) {
	out := "chatter before\n" +
		"=== FILE: SKILL.md ===\n---\nname: test-nail\ndescription: Test skill.\n---\n# Nail\n\nbody with ```fenced code``` inside.\n\n## Execution Steps\n1. Run [生 · 無→生 · L·s·m]\n=== END FILE ===\n" +
		"some interstitial prose\n" +
		"=== FILE: AGENTS.md ===\n" + validAgentContext + "=== END FILE ===\n" +
		"=== FILE: reference/notes.md ===\nextra\n=== END FILE ===\n" +
		"chatter after"
	pkg, violations := parsePackage(out)
	if len(violations) != 0 {
		t.Fatalf("violations = %v", violations)
	}
	if got := pkg.paths(); len(got) != 3 || got[0] != "SKILL.md" || got[1] != "AGENTS.md" || got[2] != "reference/notes.md" {
		t.Fatalf("paths = %v", got)
	}
	skill, _ := pkg.get("SKILL.md")
	if !strings.Contains(skill, "```fenced code```") {
		t.Fatalf("fenced content lost: %q", skill)
	}
	if rest := validatePackage(pkg, violations); len(rest) != 0 {
		t.Fatalf("validate = %v", rest)
	}
}

func TestParsePackageUnterminatedBlockIsLenient(t *testing.T) {
	pkg, violations := parsePackage("=== FILE: SKILL.md ===\nbody without end marker")
	if len(violations) != 0 {
		t.Fatalf("violations = %v", violations)
	}
	if content, ok := pkg.get("SKILL.md"); !ok || !strings.Contains(content, "body without end marker") {
		t.Fatalf("unterminated block must still flush: %q ok=%v", content, ok)
	}
}

func TestValidatePackageRejections(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want string
	}{
		{"no blocks", "just prose, no file markers", "no file blocks"},
		{"missing AGENTS.md", "=== FILE: SKILL.md ===\nnail\n=== END FILE ===", "AGENTS.md is missing"},
		{"missing SKILL.md", "=== FILE: AGENTS.md ===\nctx\n=== END FILE ===", "SKILL.md is missing"},
		{"empty mandatory body", "=== FILE: SKILL.md ===\n\n=== END FILE ===\n=== FILE: AGENTS.md ===\nctx\n=== END FILE ===", "SKILL.md is missing or empty"},
		{"missing skill frontmatter", "=== FILE: SKILL.md ===\n# Nail\n\n## Execution Steps\n1. Run\n=== END FILE ===\n=== FILE: AGENTS.md ===\nctx\n=== END FILE ===", "must start with YAML frontmatter"},
		{"missing execution steps", "=== FILE: SKILL.md ===\n---\nname: test-nail\ndescription: Test skill.\n---\n# Nail\n=== END FILE ===\n=== FILE: AGENTS.md ===\nctx\n=== END FILE ===", "Execution Steps section is required"},
		{"shallow agent context", "=== FILE: SKILL.md ===\n---\nname: test-nail\ndescription: Test skill.\n---\n# Nail\n\n## Execution Steps\n1. Run\n=== END FILE ===\n=== FILE: AGENTS.md ===\nx\n=== END FILE ===", "AGENTS.md section is required"},
		{"traversal path", "=== FILE: ../evil.md ===\nx\n=== END FILE ===", "traversal"},
		{"absolute path", "=== FILE: /etc/passwd ===\nx\n=== END FILE ===", "absolute"},
		{"reserved manifest", "=== FILE: manifest.json ===\n{}\n=== END FILE ===", "reserved"},
		{"reserved zip", "=== FILE: nail_pack.zip ===\nx\n=== END FILE ===", "reserved"},
		{"duplicate block", "=== FILE: SKILL.md ===\na\n=== END FILE ===\n=== FILE: SKILL.md ===\nb\n=== END FILE ===", "duplicate"},
		{"backslash path", "=== FILE: docs\\x.md ===\nx\n=== END FILE ===", "backslash"},
	}
	for _, tc := range cases {
		pkg, parseViolations := parsePackage(tc.out)
		violations := validatePackage(pkg, parseViolations)
		joined := strings.Join(violations, "; ")
		if !strings.Contains(joined, tc.want) {
			t.Fatalf("%s: violations %q missing %q", tc.name, joined, tc.want)
		}
	}
	if c := packageCritique([]string{"mandatory file AGENTS.md is missing or empty"}); !strings.Contains(c, "AGENTS.md") || !strings.Contains(c, "=== FILE:") {
		t.Fatalf("critique not actionable: %q", c)
	}
	for _, prompt := range []string{firePackageContract, packageCritique([]string{"missing routes"})} {
		for _, want := range []string{
			"| situation | detection | action |",
			"| first run |",
			"| re-run |",
			"| missing or malformed inputs |",
			"| partially completed prior work |",
			"| leftover failure state |",
			"## Acceptance Self-Check",
		} {
			if !strings.Contains(prompt, want) {
				t.Fatalf("package prompt missing copyable agent contract %q", want)
			}
		}
	}
}

func TestValidateAgentContractRequiresEverySituationRoute(t *testing.T) {
	agents := strings.Replace(validAgentContext,
		"| leftover failure state | a previous failure trace remains | diagnose it before retrying |\n", "", 1)
	agents = strings.Replace(agents, "## Acceptance Self-Check",
		"The phrase leftover failure state is mentioned in prose, not supplied as a route.\n\n## Acceptance Self-Check", 1)
	violations := strings.Join(validateAgentContract(agents), "; ")
	if !strings.Contains(violations, "leftover failure state") {
		t.Fatalf("missing route passed deterministic gate: %s", violations)
	}
}

func TestNormalizeAgentAcceptanceSelfCheckRepairsOnlyMissingSection(t *testing.T) {
	missing := strings.Replace(validAgentContext,
		"## Acceptance Self-Check\nRun the acceptance probes from SKILL.md and record every observed result.\n\n", "", 1)
	pkg := newNailPackage()
	pkg.add(PackageAgentContext, missing)

	if got := normalizeAgentAcceptanceSelfCheck(pkg); got != 1 {
		t.Fatalf("repairs=%d, want 1", got)
	}
	repaired, _ := pkg.get(PackageAgentContext)
	if !strings.Contains(repaired, "## Acceptance Self-Check") {
		t.Fatalf("missing canonical repaired heading: %s", repaired)
	}
	if violations := validateAgentContract(repaired); len(violations) != 0 {
		t.Fatalf("repaired AGENTS.md invalid: %v", violations)
	}
	if got := normalizeAgentAcceptanceSelfCheck(pkg); got != 0 {
		t.Fatalf("second pass repairs=%d, normalizer must be idempotent", got)
	}

	// Existing-but-shallow author content remains a hard-gate violation. The
	// protocol repair only supplies a wholly omitted scaffold and never masks
	// a malformed section by overwriting model output.
	shallow := strings.Replace(validAgentContext,
		"Run the acceptance probes from SKILL.md and record every observed result.", "x", 1)
	pkg = newNailPackage()
	pkg.add(PackageAgentContext, shallow)
	if got := normalizeAgentAcceptanceSelfCheck(pkg); got != 0 {
		t.Fatalf("shallow existing section unexpectedly repaired: %d", got)
	}
	if violations := strings.Join(validateAgentContract(shallow), "; "); !strings.Contains(violations, "too shallow: acceptance self-check") {
		t.Fatalf("shallow section no longer rejected: %s", violations)
	}
}

type missingAcceptanceSelfCheckLLM struct{ inner *MockDeepSeek }

func (l *missingAcceptanceSelfCheckLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	resp, err := l.inner.ChatCompletion(ctx, req)
	if err != nil || !ContainsPhase(req, "fire") {
		return resp, err
	}
	resp.Content = strings.Replace(resp.Content,
		"## Acceptance Self-Check\nmock self-check.\n\n", "", 1)
	return resp, nil
}

func TestPipelineRepairsMissingAgentAcceptanceSelfCheckWithoutReforge(t *testing.T) {
	control := newFakeControl("paid")
	pipe, store := newTestPipeline(control, &missingAcceptanceSelfCheckLLM{inner: &MockDeepSeek{}})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var fireOK, lintFailures, repairReports int
	for _, rep := range control.phases {
		if rep.Node == "fire" && rep.State == "ok" {
			fireOK++
		}
		if rep.Node == "lint" && rep.Summary["passed"] == false {
			lintFailures++
		}
		if rep.Node == "lint" && rep.Summary["agent_contract_repairs"] == 1 {
			repairReports++
		}
	}
	if fireOK != 1 || lintFailures != 0 || repairReports != 1 {
		t.Fatalf("fire=%d lint_failures=%d repair_reports=%d, want one traced repair without reforge",
			fireOK, lintFailures, repairReports)
	}
	agents, ok := store.Get("skills/forge-1/AGENTS.md")
	if !ok || !strings.Contains(string(agents), "## Acceptance Self-Check") {
		t.Fatalf("landed AGENTS.md missing repaired section: %q ok=%v", agents, ok)
	}
}

func TestBuildZipDeterministicAndComplete(t *testing.T) {
	pkg := newNailPackage()
	pkg.add("SKILL.md", "nail body\n")
	pkg.add("AGENTS.md", "agent ctx\n")
	manifest := buildManifest("n", "1.0.0", "f-1", "spec", pkg, nil, time.Unix(0, 0))
	mj, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	a, err := buildZip(mj, pkg)
	if err != nil {
		t.Fatalf("buildZip: %v", err)
	}
	b, err := buildZip(mj, pkg)
	if err != nil {
		t.Fatalf("buildZip: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("zip output must be byte-stable for identical content")
	}
	members := zipMembers(t, a)
	for _, want := range []string{"manifest.json", "SKILL.md", "AGENTS.md"} {
		if !members[want] {
			t.Fatalf("zip missing %s", want)
		}
	}
}

func TestBuildManifestShape(t *testing.T) {
	pkg := newNailPackage()
	pkg.add("SKILL.md", "body\n")
	m := buildManifest("name", "1.0.0", "f-1", "the spec", pkg, nil, time.Now())
	if m["entry"] != PackageEntry || m["agent_context"] != PackageAgentContext {
		t.Fatalf("manifest entries wrong: %+v", m)
	}
	if !manifestListsPath(m, "SKILL.md") {
		t.Fatalf("manifest files missing SKILL.md: %+v", m)
	}
	files := m["files"].([]map[string]any)
	if files[0]["sha256"] == "" || files[0]["bytes"].(int) == 0 {
		t.Fatalf("manifest file entry incomplete: %+v", files[0])
	}
}

func TestNormalizeMandatoryPackagePathsRepairsUniqueNestedNames(t *testing.T) {
	pkg, parseViolations := parsePackage(
		"=== FILE: generated/skill.md ===\n---\nname: test-skill\ndescription: Test skill.\n---\n# Skill\n\n## Execution Steps\n1. Run [生 · 無→生 · L·s·m]\n=== END FILE ===\n" +
			"=== FILE: generated/AGENTS.md ===\n" + validAgentContext + "=== END FILE ===\n")
	if len(parseViolations) != 0 {
		t.Fatalf("parse violations: %v", parseViolations)
	}
	if got := normalizeMandatoryPackagePaths(pkg); got != 2 {
		t.Fatalf("repairs=%d, want 2", got)
	}
	if violations := validatePackage(pkg, nil); len(violations) != 0 {
		t.Fatalf("normalized package invalid: %v", violations)
	}
	rendered := renderPackage(pkg)
	for _, want := range []string{"=== FILE: SKILL.md ===", "=== FILE: AGENTS.md ==="} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("rendered package missing %q: %s", want, rendered)
		}
	}
}

func TestNormalizeMandatoryPackagePathsLeavesAmbiguousNamesInvalid(t *testing.T) {
	pkg, _ := parsePackage(
		"=== FILE: one/SKILL.md ===\na\n=== END FILE ===\n" +
			"=== FILE: two/SKILL.md ===\nb\n=== END FILE ===\n" +
			"=== FILE: AGENTS.md ===\nc\n=== END FILE ===\n")
	if got := normalizeMandatoryPackagePaths(pkg); got != 0 {
		t.Fatalf("repairs=%d, ambiguous candidates must not be guessed", got)
	}
	if violations := validatePackage(pkg, nil); len(violations) == 0 {
		t.Fatal("ambiguous nested SKILL.md unexpectedly passed")
	}
}

type protocolDriftLLM struct{ inner *MockDeepSeek }

func (l *protocolDriftLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	resp, err := l.inner.ChatCompletion(ctx, req)
	if err != nil || !ContainsPhase(req, "fire") {
		return resp, err
	}
	resp.Content = strings.Replace(resp.Content, "=== FILE: SKILL.md ===", "=== FILE: generated/skill.md ===", 1)
	resp.Content = strings.Replace(resp.Content, "=== FILE: AGENTS.md ===", "=== FILE: generated/AGENTS.md ===", 1)
	resp.Content = strings.Replace(resp.Content, "[生 · 無→生 · L·s·m]", "[保 · 無→生 · L·s·m]", 1)
	return resp, nil
}

func TestPipelineRepairsProtocolOnlyPathAndA2DriftBeforeEarth(t *testing.T) {
	control := newFakeControl("paid")
	pipe, store := newTestPipeline(control, &protocolDriftLLM{inner: &MockDeepSeek{}})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var fireOK, earthOK int
	for _, rep := range control.phases {
		if rep.Node == "fire" && rep.State == "ok" {
			fireOK++
		}
		if rep.Node == "earth" && rep.State == "ok" {
			earthOK++
		}
	}
	if fireOK != 1 || earthOK != 1 {
		t.Fatalf("fire=%d earth=%d, want one repaired attempt", fireOK, earthOK)
	}
	for _, key := range []string{"skills/forge-1/SKILL.md", "skills/forge-1/AGENTS.md"} {
		if _, ok := store.Get(key); !ok {
			t.Fatalf("canonical object %s not landed", key)
		}
	}
}

// TestPipelinePackageStructureRejectionReforges pins §11.4: a fire output
// missing the mandatory AGENTS.md consumes the attempt with a lint-node
// report (earth not called for that attempt), the critique feeds the next
// fire attempt, and the compliant attempt completes the forge.
func TestPipelinePackageStructureRejectionReforges(t *testing.T) {
	control := newFakeControl("paid")
	llm := &capturingLLM{inner: &MockDeepSeek{PackageBreakFirst: 1}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var lintReports, earthOK, fireOK int
	for _, rep := range control.phases {
		switch {
		case rep.Node == "lint":
			lintReports++
			if _, ok := rep.Summary["package_violations"]; !ok {
				t.Fatalf("lint report missing package_violations: %+v", rep.Summary)
			}
		case rep.Node == "earth" && rep.State == "ok":
			earthOK++
		case rep.Node == "fire" && rep.State == "ok":
			fireOK++
		}
	}
	if lintReports != 1 || fireOK != 2 || earthOK != 1 {
		t.Fatalf("lint=%d fire=%d earth=%d, want 1/2/1", lintReports, fireOK, earthOK)
	}
	// The reforge fire attempt carries the package critique.
	llm.mu.Lock()
	defer llm.mu.Unlock()
	var fires []ChatRequest
	for _, req := range llm.reqs {
		if ContainsPhase(req, "fire") {
			fires = append(fires, req)
		}
	}
	if len(fires) != 2 {
		t.Fatalf("fire calls = %d", len(fires))
	}
	if u := fires[1].Messages[1].Content; !strings.Contains(u, "package-structure lint failed") {
		t.Fatalf("reforge attempt missing package critique: %q", u)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing = %v", got)
	}
}

// TestPipelineWaterWithoutSentinelsBecomesReadme pins the lenient water
// posture: plain output (no file blocks) lands as README.md.
func TestPipelineWaterWithoutSentinelsBecomesReadme(t *testing.T) {
	control := newFakeControl("paid")
	llm := &scriptedWaterLLM{inner: &MockDeepSeek{}, water: "plain prose readme without markers"}
	pipe, store := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	readme, ok := store.Get("skills/forge-1/README.md")
	if !ok || !strings.Contains(string(readme), "plain prose readme") {
		t.Fatalf("README.md not landed from plain water output: %q ok=%v", readme, ok)
	}
}

// TestPipelineWaterCannotOverwriteFireFiles pins §11.4: water blocks
// claiming SKILL.md/AGENTS.md are ignored; fire-produced content wins.
func TestPipelineWaterCannotOverwriteFireFiles(t *testing.T) {
	control := newFakeControl("paid")
	llm := &scriptedWaterLLM{inner: &MockDeepSeek{},
		water: "=== FILE: SKILL.md ===\nhijacked\n=== END FILE ===\n" +
			"=== FILE: README.md ===\nlegit readme\n=== END FILE ===\n"}
	pipe, store := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	skill, _ := store.Get("skills/forge-1/SKILL.md")
	if strings.Contains(string(skill), "hijacked") {
		t.Fatal("water must not overwrite fire-produced SKILL.md")
	}
	if readme, ok := store.Get("skills/forge-1/README.md"); !ok || !strings.Contains(string(readme), "legit readme") {
		t.Fatalf("README.md missing: %q", readme)
	}
}

// R3-UX3: pure-Chinese intents must keep CJK in the skill name instead of
// stripping to the "skill" placeholder; the 40-cap is runes, not bytes.
func TestSkillNameKeepsCJK(t *testing.T) {
	cases := map[string]string{
		"为「风隐工作室」锻一枚提案幻灯片技能": "为风隐工作室锻一枚提案幻灯片技能",
		"Forge a blocker list": "forge-a-blocker-list",
		"！？·…—":                "skill",
	}
	for intent, want := range cases {
		if got := skillName(intent); got != want {
			t.Fatalf("skillName(%q) = %q, want %q", intent, got, want)
		}
	}
	long := strings.Repeat("锻", 50)
	if got := skillName(long); len([]rune(got)) != 40 {
		t.Fatalf("rune cap: got %d runes", len([]rune(got)))
	}
}

// scriptedWaterLLM overrides water-phase content and delegates the rest.
type scriptedWaterLLM struct {
	inner *MockDeepSeek
	water string
}

func (s *scriptedWaterLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	resp, err := s.inner.ChatCompletion(ctx, req)
	if err == nil && ContainsPhase(req, "water") {
		resp.Content = s.water
	}
	return resp, err
}
