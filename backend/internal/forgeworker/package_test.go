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

func TestParsePackageMultiFile(t *testing.T) {
	out := "chatter before\n" +
		"=== FILE: SKILL.md ===\n# Nail\n\nbody with ```fenced code``` inside.\n=== END FILE ===\n" +
		"some interstitial prose\n" +
		"=== FILE: AGENTS.md ===\nrouting rules\n=== END FILE ===\n" +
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
		"为「风隐工作室」锻一枚提案幻灯片技能":  "为风隐工作室锻一枚提案幻灯片技能",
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
