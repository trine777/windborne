package mcp

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func buildPack(t *testing.T, manifest map[string]any, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if manifest != nil {
		w, _ := zw.Create("manifest.json")
		raw, _ := json.Marshal(manifest)
		_, _ = w.Write(raw)
	}
	for name, content := range files {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(content))
	}
	_ = zw.Close()
	return buf.Bytes()
}

func TestParseNailPack(t *testing.T) {
	data := buildPack(t, map[string]any{
		"name": "daily-digest", "version": "1.0.0", "forge_id": "f-old",
		"spec": "## Forge Spec: digest\nrules...",
	}, map[string]string{"SKILL.md": "---\nname: daily-digest\n---\ntask contract"})
	pack, err := ParseNailPack(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pack.Name != "daily-digest" || pack.Version != "1.0.0" || pack.ForgeID != "f-old" {
		t.Fatalf("manifest fields: %+v", pack)
	}
	if !strings.Contains(pack.Spec, "Forge Spec") || !strings.Contains(pack.SkillMD, "task contract") {
		t.Fatalf("content fields: %+v", pack)
	}
}

func TestParseNailPackRejectsGarbage(t *testing.T) {
	if _, err := ParseNailPack([]byte("not a zip")); err == nil {
		t.Fatal("garbage must be rejected")
	}
	// a zip without manifest.json is not a nail package
	data := buildPack(t, nil, map[string]string{"README.md": "hi"})
	if _, err := ParseNailPack(data); err == nil || !strings.Contains(err.Error(), "manifest.json") {
		t.Fatalf("want manifest error, got %v", err)
	}
}

func TestBuildUpgradeBrief(t *testing.T) {
	pack := NailPack{Name: "daily-digest", Version: "1.0.0", ForgeID: "f-old", Spec: "spec body"}
	brief, err := BuildUpgradeBrief(pack, "also send the digest to Slack")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, want := range []string{"daily-digest", "1.0.0", "f-old", "also send the digest to Slack", "spec body"} {
		if !strings.Contains(brief, want) {
			t.Fatalf("brief missing %q:\n%s", want, brief)
		}
	}
	if len([]rune(brief)) > intentMaxChars {
		t.Fatalf("brief exceeds intent gate: %d", len([]rune(brief)))
	}
}

func TestBuildUpgradeBriefTruncatesSpecNotRequest(t *testing.T) {
	pack := NailPack{Name: "big", Version: "2", ForgeID: "f", Spec: strings.Repeat("S", 10000)}
	request := "upgrade request " + strings.Repeat("R", 500)
	brief, err := BuildUpgradeBrief(pack, request)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len([]rune(brief)) > intentMaxChars {
		t.Fatalf("brief over budget: %d", len([]rune(brief)))
	}
	if !strings.Contains(brief, request) {
		t.Fatal("the upgrade request must never be truncated")
	}
	if !strings.Contains(brief, "truncated") {
		t.Fatal("truncation marker missing")
	}
}

func TestBuildUpgradeBriefFallsBackToSkillMD(t *testing.T) {
	pack := NailPack{Name: "n", SkillMD: "skill contract text"}
	brief, err := BuildUpgradeBrief(pack, "improve it")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if !strings.Contains(brief, "skill contract text") {
		t.Fatalf("SKILL.md fallback missing:\n%s", brief)
	}
}

func TestBuildUpgradeBriefValidation(t *testing.T) {
	if _, err := BuildUpgradeBrief(NailPack{}, "  "); err == nil {
		t.Fatal("empty upgrade_brief must fail")
	}
	if _, err := BuildUpgradeBrief(NailPack{}, strings.Repeat("x", intentMaxChars)); err == nil {
		t.Fatal("oversized upgrade_brief must fail with guidance")
	}
}
