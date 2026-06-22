package forgeworker

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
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

// mandatoryPackageFiles is the reject-if-missing closed set (§11.3).
var mandatoryPackageFiles = []string{PackageEntry, PackageAgentContext}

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
	if len(pkg.files) > maxPackageFiles {
		violations = append(violations, fmt.Sprintf("package has %d files, limit is %d", len(pkg.files), maxPackageFiles))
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
		manifestFileName + " and " + zipFileName + " are generator-owned and must not be emitted."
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
