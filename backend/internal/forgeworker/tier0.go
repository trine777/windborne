package forgeworker

import (
	"embed"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Tier0 is the resident moat layer of the three-tier context kernel
// (FORGE_RUNTIME §3): cognitive atomic theory (Tier0-T, declarative) +
// operation manual v0.3/v0.4 + blueprint (Tier0-M, procedural incl. the
// ore-dressing production chain). It is loaded once at worker startup and
// shared verbatim by every domain so the DeepSeek prompt-cache prefix
// stays stable across all LLM calls of all forges.
//
// v0.2 ships the full-text resident form gated by THEORY_SOP_MAX_CHARS
// (config_reference §10); the distilled form is still open (TBD-A,
// FORGE_RUNTIME §3.2 / OPEN_ISSUES §5).
type Tier0 struct {
	// System is the tier0Files concatenation (theory + manuals + blueprint):
	// the shared system prefix for every LLM call (contract:
	// system = Tier0 + action).
	System string
	// Chars is the rune count of System after the maxChars cap.
	Chars int
	// Truncated reports whether the maxChars cap cut the full text.
	Truncated bool
	// Source is "embed" or the THEORY_DIR override path actually used.
	Source string
}

// tier0Files is the fixed concatenation order (站主裁决 2026-06-11):
// theory -> manual v0.3 (canon, contract sections) -> manual v0.4 (slim
// workflow supplement) -> blueprint (ore-dressing/production chain, closing
// the FORGE_RUNTIME §3.1 选矿厂四步 gap). The order is a constant so the
// prompt-cache prefix stays byte-stable.
var tier0Files = []string{
	"ATOMIC_THEORY.md",
	"OPERATION_MANUAL.md",
	"OPERATION_MANUAL_v0_4.md",
	"BLUEPRINT.md",
}

// Snapshots from NailForge theory/0_atomic_base/ (IP boundary: only
// market-public theory/ files may enter this repository; theory_formal/
// and warehouse/ must not).
//
//go:embed tier0/ATOMIC_THEORY.md tier0/OPERATION_MANUAL.md tier0/OPERATION_MANUAL_v0_4.md tier0/BLUEPRINT.md
var tier0FS embed.FS

// LoadTier0 reads the Tier0 files in the fixed tier0Files order and caps the
// concatenation at maxChars characters (runes). dir is the optional
// THEORY_DIR override: when set and a same-named file exists there it wins
// over the embedded snapshot (per-file, with WARN + embed fallback when
// missing/empty), so the站主 can hot-swap theory without rebuilding the
// image. Call once at worker startup.
func LoadTier0(dir string, maxChars int, log *slog.Logger) (Tier0, error) {
	if log == nil {
		log = slog.Default()
	}
	parts := make([]string, 0, len(tier0Files))
	anyFromDir := false
	for _, name := range tier0Files {
		content, fromDir, err := loadTier0File(dir, name, log)
		if err != nil {
			return Tier0{}, err
		}
		parts = append(parts, content)
		anyFromDir = anyFromDir || fromDir
	}

	system := strings.Join(parts, "\n\n")
	truncated := false
	if runes := []rune(system); maxChars > 0 && len(runes) > maxChars {
		system = string(runes[:maxChars])
		truncated = true
		log.Warn("tier0 text exceeds THEORY_SOP_MAX_CHARS; truncated",
			slog.Int("full_chars", len(runes)),
			slog.Int("max_chars", maxChars))
	}

	source := "embed"
	if anyFromDir {
		source = dir
	}
	return Tier0{
		System:    system,
		Chars:     len([]rune(system)),
		Truncated: truncated,
		Source:    source,
	}, nil
}

// loadTier0File resolves one Tier0 file: THEORY_DIR override first (when
// non-empty), embedded snapshot as the always-present fallback.
func loadTier0File(dir, name string, log *slog.Logger) (content string, fromDir bool, err error) {
	if dir != "" {
		b, rerr := os.ReadFile(filepath.Join(dir, name))
		switch {
		case rerr == nil && strings.TrimSpace(string(b)) != "":
			return string(b), true, nil
		case rerr == nil:
			log.Warn("THEORY_DIR file is empty; falling back to embedded snapshot",
				slog.String("dir", dir), slog.String("file", name))
		default:
			log.Warn("THEORY_DIR file unreadable; falling back to embedded snapshot",
				slog.String("dir", dir), slog.String("file", name),
				slog.String("error", rerr.Error()))
		}
	}
	b, rerr := tier0FS.ReadFile("tier0/" + name)
	if rerr != nil {
		return "", false, fmt.Errorf("embedded tier0 file %s: %w", name, rerr)
	}
	return string(b), false, nil
}
