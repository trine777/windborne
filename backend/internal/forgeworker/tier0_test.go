package forgeworker

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	theoryHeader   = "# 认知原子论 · Cognitive Atomic Theory"
	manualHeader   = "# 灵钉冶坊 · 操作手册"
	manualV4Header = "# NailForge 操作手册 v0.4"
	bluePrtHeader  = "# 灵钉冶坊 · 设计蓝图"
)

func discardLog() *slog.Logger { return slog.New(slog.DiscardHandler) }

func TestLoadTier0Embed(t *testing.T) {
	tz, err := LoadTier0("", 600000, discardLog())
	if err != nil {
		t.Fatalf("LoadTier0: %v", err)
	}
	if tz.Truncated {
		t.Fatalf("embedded tier0 must fit the 600000 default cap (chars=%d)", tz.Chars)
	}
	if tz.Source != "embed" {
		t.Fatalf("source = %q, want embed", tz.Source)
	}
	if tz.Chars != len([]rune(tz.System)) || tz.Chars == 0 {
		t.Fatalf("chars accounting wrong: chars=%d len=%d", tz.Chars, len([]rune(tz.System)))
	}
	// Fixed concatenation order (站主裁决): theory -> manual v0.3 ->
	// manual v0.4 -> blueprint.
	prev := -1
	for _, header := range []string{theoryHeader, manualHeader, manualV4Header, bluePrtHeader} {
		idx := strings.Index(tz.System, header)
		if idx <= prev {
			t.Fatalf("tier0 order broken: %q at %d (prev %d)", header, idx, prev)
		}
		prev = idx
	}
	if !strings.HasPrefix(tz.System, theoryHeader) {
		t.Fatalf("theory must be the very first block")
	}
}

func TestLoadTier0Truncation(t *testing.T) {
	tz, err := LoadTier0("", 100, discardLog())
	if err != nil {
		t.Fatalf("LoadTier0: %v", err)
	}
	if !tz.Truncated {
		t.Fatalf("expected truncation at 100 chars")
	}
	if tz.Chars != 100 || len([]rune(tz.System)) != 100 {
		t.Fatalf("truncated chars = %d (len %d), want 100", tz.Chars, len([]rune(tz.System)))
	}
	if !strings.HasPrefix(tz.System, theoryHeader[:10]) {
		t.Fatalf("truncation must keep the head of the theory text: %q", tz.System[:20])
	}
}

func TestLoadTier0ZeroCapMeansUnlimited(t *testing.T) {
	tz, err := LoadTier0("", 0, discardLog())
	if err != nil {
		t.Fatalf("LoadTier0: %v", err)
	}
	if tz.Truncated {
		t.Fatalf("maxChars=0 must not truncate")
	}
}

func TestLoadTier0DirOverride(t *testing.T) {
	dir := t.TempDir()
	bodies := make([]string, len(tier0Files))
	for i, name := range tier0Files {
		bodies[i] = "override body of " + name
		mustWrite(t, filepath.Join(dir, name), bodies[i])
	}

	tz, err := LoadTier0(dir, 600000, discardLog())
	if err != nil {
		t.Fatalf("LoadTier0: %v", err)
	}
	if tz.System != strings.Join(bodies, "\n\n") {
		t.Fatalf("override not applied in order: %q", tz.System)
	}
	if tz.Source != dir {
		t.Fatalf("source = %q, want %q", tz.Source, dir)
	}
}

func TestLoadTier0DirPartialFallsBackToEmbed(t *testing.T) {
	// Only the theory file is overridden; the other three must fall back to
	// the embedded snapshots (missing files) -- same for an empty file.
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "ATOMIC_THEORY.md"), "override theory body")

	tz, err := LoadTier0(dir, 600000, discardLog())
	if err != nil {
		t.Fatalf("LoadTier0: %v", err)
	}
	if !strings.HasPrefix(tz.System, "override theory body") {
		t.Fatalf("theory override not applied")
	}
	for _, header := range []string{manualHeader, manualV4Header, bluePrtHeader} {
		if !strings.Contains(tz.System, header) {
			t.Fatalf("missing embedded fallback block %q", header)
		}
	}

	mustWrite(t, filepath.Join(dir, "OPERATION_MANUAL.md"), "   \n")
	tz, err = LoadTier0(dir, 600000, discardLog())
	if err != nil {
		t.Fatalf("LoadTier0: %v", err)
	}
	if !strings.Contains(tz.System, manualHeader) {
		t.Fatalf("empty override file must fall back to embedded snapshot")
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
