package forgeworker

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

// nail package form (forge_order_loop_spec §11): the forge delivers a
// project folder consumed by a general agent executor (Hermes-class) as
// execution CONTEXT -- SKILL.md carries the task contract, AGENTS.md the
// environment-driven operations routing -- not an embedded fixed script.
// fire emits the package as sentinel-delimited file blocks in ONE LLM
// call; Go parses, validates deterministically (missing mandatory file =
// reject-and-reforge, same semantics as the symbol lint) and lands the
// files plus a manifest and a single-object zip for delivery.

const (
	fileBeginPrefix = "=== FILE: "
	fileBeginSuffix = " ==="
	fileEndMarker   = "=== END FILE ==="

	// PackageEntry / PackageAgentContext are the two mandatory LLM-produced
	// files: the agent-skills entry convention and the agent-context
	// convention respectively (§11.1).
	PackageEntry        = "SKILL.md"
	PackageAgentContext = "AGENTS.md"
	// PackageDag is the nail's executable composition: a DAG that chains the
	// SKILL.md Execution Steps as modules (input_from edges = data flow). Prose
	// SKILL.md is the human gloss; dag.yaml is the composable executable form.
	PackageDag = "dag.yaml"

	// Go-owned object names inside the package prefix; the LLM must not
	// claim them.
	manifestFileName = "manifest.json"
	zipFileName      = "nail_pack.zip"

	maxPackageFiles    = 24
	maxPackageFileSize = 1 << 20 // 1MiB per file; LLM output is far below
)

// canonicalAgentRoutingTable is deliberately copyable. The structural gate
// requires these labels and columns exactly, so both the initial fire prompt
// and a reforge critique must show the model the shape it is expected to
// produce instead of describing it only in prose.
const canonicalAgentRoutingTable = `
## Situation Routing
| situation | detection | action |
|---|---|---|
| first run | no valid prior artifact or run trace exists | validate inputs and execute SKILL.md |
| re-run | a prior artifact or successful run trace exists | validate the artifact before refreshing it |
| missing or malformed inputs | a required input is absent or invalid | stop and report the exact input defect |
| partially completed prior work | only some expected outputs or traces exist | validate completed work and resume the missing work |
| leftover failure state | a previous failure trace or partial side effect remains | diagnose and repair or escalate before retrying |
`

// canonicalAgentAcceptanceSelfCheck is protocol scaffolding, not generated
// domain content. It delegates the actual checks to SKILL.md, so inserting it
// when the model wholly omits the section cannot invent facts or weaken the
// paid-package gate. Existing sections are never overwritten or padded.
const canonicalAgentAcceptanceSelfCheck = `## Acceptance Self-Check
Run every acceptance criterion in SKILL.md against the produced artifact and live environment. Record the observed evidence and pass/fail outcome for each criterion; do not report completion while any required criterion is unverified or failing.
`

// mandatoryPackageFiles is the reject-if-missing closed set (§11.3).
var mandatoryPackageFiles = []string{PackageEntry, PackageAgentContext}

var skillFrontmatterNameRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// zipEpoch pins zip member timestamps so repeated packaging of identical
// content is byte-stable.
var zipEpoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// packageFile is one parsed file block in output order.
type packageFile struct {
	Path    string
	Content string
}

// nailPackage is the parsed multi-file fire/water output.
type nailPackage struct {
	files []packageFile
	index map[string]int
}

func newNailPackage() *nailPackage {
	return &nailPackage{index: map[string]int{}}
}

func (p *nailPackage) add(filePath, content string) {
	if i, ok := p.index[filePath]; ok {
		p.files[i].Content = content
		return
	}
	p.index[filePath] = len(p.files)
	p.files = append(p.files, packageFile{Path: filePath, Content: content})
}

func (p *nailPackage) get(filePath string) (string, bool) {
	i, ok := p.index[filePath]
	if !ok {
		return "", false
	}
	return p.files[i].Content, true
}

func (p *nailPackage) paths() []string {
	out := make([]string, 0, len(p.files))
	for _, f := range p.files {
		out = append(out, f.Path)
	}
	return out
}

// concat joins every file body (path-labelled) for whole-package scans:
// the symbol lint legend lives in SKILL.md but must cover symbols used
// anywhere in the package (§11.4).
func (p *nailPackage) concat() string {
	var b strings.Builder
	for _, f := range p.files {
		fmt.Fprintf(&b, "<!-- file: %s -->\n%s\n", f.Path, f.Content)
	}
	return b.String()
}

// renderPackage rebuilds canonical sentinel blocks after deterministic
// protocol-only repairs. Text outside blocks is non-deliverable by contract.
func renderPackage(p *nailPackage) string {
	var b strings.Builder
	for _, f := range p.files {
		fmt.Fprintf(&b, "%s%s%s\n%s", fileBeginPrefix, f.Path, fileBeginSuffix, f.Content)
		if !strings.HasSuffix(f.Content, "\n") {
			b.WriteByte('\n')
		}
		b.WriteString(fileEndMarker + "\n")
	}
	return b.String()
}

// normalizeMandatoryPackagePaths repairs common model-only packaging drift
// (`folder/SKILL.md`, `skill.md`) to required root canonical names. It acts
// only when exactly one basename matches, leaving ambiguous packages invalid.
func normalizeMandatoryPackagePaths(pkg *nailPackage) int {
	repaired := 0
	for _, want := range mandatoryPackageFiles {
		if _, ok := pkg.get(want); ok {
			continue
		}
		match := -1
		for i, f := range pkg.files {
			if !strings.EqualFold(path.Base(f.Path), want) {
				continue
			}
			if match >= 0 {
				match = -2
				break
			}
			match = i
		}
		if match < 0 {
			continue
		}
		old := pkg.files[match].Path
		delete(pkg.index, old)
		pkg.files[match].Path = want
		pkg.index[want] = match
		repaired++
	}
	return repaired
}

// normalizeAgentAcceptanceSelfCheck repairs one narrow, recurring protocol
// drift observed with the real provider: a complete AGENTS.md occasionally
// omits only the mandatory Acceptance Self-Check heading, then repeats the
// same omission on reforge. The injected section is intentionally generic and
// points at the domain-specific criteria already present in SKILL.md.
//
// A present-but-shallow section remains untouched and is rejected by
// validateAgentContract; this normalizer must not turn malformed author
// content into a passing package.
func normalizeAgentAcceptanceSelfCheck(pkg *nailPackage) int {
	agents, ok := pkg.get(PackageAgentContext)
	if !ok || strings.TrimSpace(agents) == "" {
		return 0
	}

	normalized := strings.ReplaceAll(agents, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	insertAt := len(lines)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "#") {
			continue
		}
		heading := strings.ToLower(strings.TrimSpace(strings.TrimLeft(trimmed, "#")))
		if strings.Contains(heading, "acceptance self-check") {
			return 0
		}
		if insertAt == len(lines) && strings.Contains(heading, "failure handling & escalation") {
			insertAt = i
		}
	}

	before := strings.TrimRight(strings.Join(lines[:insertAt], "\n"), "\n")
	after := strings.TrimLeft(strings.Join(lines[insertAt:], "\n"), "\n")
	var b strings.Builder
	if before != "" {
		b.WriteString(before)
		b.WriteString("\n\n")
	}
	b.WriteString(strings.TrimSpace(canonicalAgentAcceptanceSelfCheck))
	if after != "" {
		b.WriteString("\n\n")
		b.WriteString(after)
	}
	b.WriteByte('\n')
	pkg.add(PackageAgentContext, b.String())
	return 1
}

// parsePackage extracts sentinel-delimited file blocks from an LLM output.
// Text outside blocks is ignored (models pad with prose); structural
// problems are returned as violations for the deterministic package lint.
func parsePackage(out string) (*nailPackage, []string) {
	pkg := newNailPackage()
	var violations []string

	lines := strings.Split(out, "\n")
	var current string
	var body []string
	inFile := false
	flush := func() {
		content := strings.Join(body, "\n")
		if len(content) > maxPackageFileSize {
			violations = append(violations, fmt.Sprintf("file %s exceeds the %d-byte limit", current, maxPackageFileSize))
		} else {
			pkg.add(current, strings.TrimRight(content, "\n")+"\n")
		}
		current, body, inFile = "", nil, false
	}
	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, fileBeginPrefix) && strings.HasSuffix(trimmed, fileBeginSuffix):
			if inFile {
				// Unterminated previous block: close it leniently.
				flush()
			}
			p := strings.TrimSuffix(strings.TrimPrefix(trimmed, fileBeginPrefix), fileBeginSuffix)
			p = strings.TrimSpace(strings.Trim(strings.TrimSpace(p), "`"))
			if reason, ok := invalidPackagePath(p); !ok {
				violations = append(violations, fmt.Sprintf("file path %q rejected: %s", p, reason))
				current, body, inFile = "", nil, false
				continue
			}
			if _, dup := pkg.index[p]; dup {
				violations = append(violations, fmt.Sprintf("duplicate file block for %q", p))
				current, body, inFile = "", nil, false
				continue
			}
			current, body, inFile = p, nil, true
		case trimmed == fileEndMarker:
			if inFile {
				flush()
			}
		default:
			if inFile {
				body = append(body, line)
			}
		}
	}
	if inFile {
		flush()
	}
	return pkg, violations
}

// invalidPackagePath enforces the path safety rules (§11.4): relative,
// forward-slash, no traversal, no Go-owned reserved names.
func invalidPackagePath(p string) (string, bool) {
	switch {
	case p == "":
		return "empty path", false
	case strings.Contains(p, "\\"):
		return "backslash separators are forbidden", false
	case strings.HasPrefix(p, "/"):
		return "absolute paths are forbidden", false
	case strings.Contains(p, ".."):
		return "path traversal is forbidden", false
	case path.Clean(p) != p:
		return "path must be in clean form", false
	}
	base := path.Base(p)
	if base == manifestFileName || base == zipFileName {
		return "reserved generator-owned name", false
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return "control characters are forbidden", false
		}
	}
	return "", true
}

// validatePackage applies the mandatory-file and size closed set on top of
// parse-level violations.
func validatePackage(pkg *nailPackage, parseViolations []string) []string {
	violations := append([]string(nil), parseViolations...)
	if len(pkg.files) == 0 {
		violations = append(violations,
			"no file blocks found: the package must be emitted as `"+fileBeginPrefix+"<path>"+fileBeginSuffix+"` ... `"+fileEndMarker+"` blocks")
		return violations
	}
	for _, want := range mandatoryPackageFiles {
		if content, ok := pkg.get(want); !ok || strings.TrimSpace(content) == "" {
			violations = append(violations, fmt.Sprintf("mandatory file %s is missing or empty", want))
		}
	}
	if skill, ok := pkg.get(PackageEntry); ok && strings.TrimSpace(skill) != "" {
		violations = append(violations, validateSkillContract(skill)...)
	}
	if agents, ok := pkg.get(PackageAgentContext); ok && strings.TrimSpace(agents) != "" {
		violations = append(violations, validateAgentContract(agents)...)
	}
	if len(pkg.files) > maxPackageFiles {
		violations = append(violations, fmt.Sprintf("package has %d files, limit is %d", len(pkg.files), maxPackageFiles))
	}
	return violations
}

// validateAgentContract prevents a nominal AGENTS.md (for example, a single
// character) from passing the paid-package gate. These sections are the
// minimum routing contract promised by firePackageContract; earth remains a
// semantic audit, not the only completeness check.
func validateAgentContract(agents string) []string {
	normalized := strings.ReplaceAll(agents, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	type section struct {
		name  string
		start int
	}
	var sections []section
	for i, line := range lines {
		heading := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "#"))
		if heading != "" && strings.HasPrefix(strings.TrimSpace(line), "#") {
			sections = append(sections, section{name: strings.ToLower(heading), start: i + 1})
		}
	}

	required := []string{
		"context probe",
		"situation routing",
		"acceptance self-check",
		"failure handling & escalation",
		"state convention",
	}
	var violations []string
	for _, want := range required {
		found := -1
		for i, got := range sections {
			if strings.Contains(got.name, want) {
				found = i
				break
			}
		}
		if found < 0 {
			violations = append(violations, "AGENTS.md section is required: "+want)
			continue
		}
		end := len(lines)
		if found+1 < len(sections) {
			end = sections[found+1].start - 1
		}
		body := strings.TrimSpace(strings.Join(lines[sections[found].start:end], "\n"))
		if len([]rune(body)) < 12 {
			violations = append(violations, "AGENTS.md section is empty or too shallow: "+want)
			continue
		}
		if want == "situation routing" {
			requiredRoutes := []string{
				"first run",
				"re-run",
				"missing or malformed inputs",
				"partially completed prior work",
				"leftover failure state",
			}
			counts := make(map[string]int, len(requiredRoutes))
			headerFound := false
			for _, line := range strings.Split(body, "\n") {
				line = strings.TrimSpace(line)
				if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
					continue
				}
				cells := strings.Split(strings.Trim(line, "|"), "|")
				if len(cells) < 3 {
					continue
				}
				for i := range cells {
					cells[i] = strings.ToLower(strings.Trim(strings.TrimSpace(cells[i]), "`"))
				}
				if cells[0] == "situation" && cells[1] == "detection" && cells[2] == "action" {
					headerFound = true
					continue
				}
				for _, route := range requiredRoutes {
					if cells[0] == route {
						counts[route]++
						if strings.TrimSpace(cells[1]) == "" || strings.TrimSpace(cells[2]) == "" {
							violations = append(violations, "AGENTS.md Situation Routing route has empty detection or action: "+route)
						}
					}
				}
			}
			if !headerFound {
				violations = append(violations, "AGENTS.md Situation Routing must contain an exact situation | detection | action table header")
			}
			for _, route := range requiredRoutes {
				if counts[route] == 0 {
					violations = append(violations, "AGENTS.md Situation Routing is missing required route: "+route)
				} else if counts[route] > 1 {
					violations = append(violations, "AGENTS.md Situation Routing duplicates required route: "+route)
				}
			}
		}
	}
	return violations
}

// validateSkillContract pins the minimum loader/runtime contract in Go. Prompt
// instructions and an LLM audit are not sufficient for a paid artifact.
func validateSkillContract(skill string) []string {
	normalized := strings.ReplaceAll(skill, "\r\n", "\n")
	var violations []string
	if !strings.HasPrefix(normalized, "---\n") {
		violations = append(violations, "SKILL.md must start with YAML frontmatter")
	} else if end := strings.Index(normalized[4:], "\n---\n"); end < 0 {
		violations = append(violations, "SKILL.md frontmatter is not closed")
	} else {
		frontmatter := normalized[4 : 4+end]
		fields := map[string]string{}
		for _, line := range strings.Split(frontmatter, "\n") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				fields[strings.TrimSpace(parts[0])] = strings.Trim(strings.TrimSpace(parts[1]), `"'`)
			}
		}
		if !skillFrontmatterNameRe.MatchString(fields["name"]) {
			violations = append(violations, "SKILL.md frontmatter name must be non-empty kebab-case")
		}
		if fields["description"] == "" {
			violations = append(violations, "SKILL.md frontmatter description is required")
		}
	}
	section, found := executionStepsSection(normalized)
	if !found {
		violations = append(violations, "SKILL.md Execution Steps section is required")
	} else if len(conformanceSplitSteps(section)) == 0 {
		violations = append(violations, "SKILL.md Execution Steps must contain at least one numbered step")
	}
	return violations
}

// packageCritique renders the reforge feedback for structural violations,
// in the same actionable-list style as earth/symbollint critiques.
func packageCritique(violations []string) string {
	return "deterministic package-structure lint failed: " + strings.Join(violations, "; ") +
		". Emit the nail as a multi-file package: every file in its own `" + fileBeginPrefix + "<relative path>" + fileBeginSuffix +
		"` ... `" + fileEndMarker + "` block; " + PackageEntry + " (the self-contained task contract) and " +
		PackageAgentContext + " (the executing agent's operations context) are mandatory; " +
		manifestFileName + " and " + zipFileName + " are generator-owned and must not be emitted. " +
		"In AGENTS.md, copy this exact routing table shape and keep every canonical situation label; replace generic detection/action text with domain-specific rules only when they remain non-empty:\n" +
		canonicalAgentRoutingTable +
		"After the table, include the exact heading `## Acceptance Self-Check` with concrete acceptance probes."
}

// buildManifest produces the Go-owned machine-readable package manifest
// (§11.3). File entries follow package order, manifest/zip excluded.
func buildManifest(name, version, forgeID, spec string, pkg *nailPackage, attachments []map[string]any, generatedAt time.Time) map[string]any {
	files := make([]map[string]any, 0, len(pkg.files))
	for _, f := range pkg.files {
		sum := sha256.Sum256([]byte(f.Content))
		files = append(files, map[string]any{
			"path":   f.Path,
			"bytes":  len(f.Content),
			"sha256": hex.EncodeToString(sum[:]),
		})
	}
	manifest := map[string]any{
		"name":          name,
		"version":       version,
		"forge_id":      forgeID,
		"entry":         PackageEntry,
		"agent_context": PackageAgentContext,
		"files":         files,
		"spec":          spec,
		"generated_at":  generatedAt.UTC().Format(time.RFC3339),
	}
	// Provenance for user-brought attachments (forge-0008 §A): record the
	// source so the nail never silently absorbs user ore. machine_read=false
	// marks binary attachments the forge could not read.
	if len(attachments) > 0 {
		manifest["user_attachments"] = attachments
	}
	return manifest
}

// buildZip archives manifest.json plus every package file (stdlib
// archive/zip, fixed timestamps; deterministic member order:
// manifest.json first, then files sorted by path).
func buildZip(manifestJSON []byte, pkg *nailPackage) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name string, content []byte) error {
		w, err := zw.CreateHeader(&zip.FileHeader{
			Name:     name,
			Method:   zip.Deflate,
			Modified: zipEpoch,
		})
		if err != nil {
			return err
		}
		_, err = w.Write(content)
		return err
	}
	if err := write(manifestFileName, manifestJSON); err != nil {
		return nil, err
	}
	sorted := append([]packageFile(nil), pkg.files...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	for _, f := range sorted {
		if err := write(f.Path, []byte(f.Content)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// packageContentType picks the object content type by extension.
func packageContentType(filePath string) string {
	switch {
	case strings.HasSuffix(filePath, ".md"):
		return "text/markdown"
	case strings.HasSuffix(filePath, ".json"):
		return "application/json"
	case strings.HasSuffix(filePath, ".yaml"), strings.HasSuffix(filePath, ".yml"):
		return "application/yaml"
	case strings.HasSuffix(filePath, ".zip"):
		return "application/zip"
	default:
		return "text/plain"
	}
}
