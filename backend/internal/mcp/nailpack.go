package mcp

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// NailPack is the parsed essence of a nail_pack.zip
// (forge_order_loop_spec §11: SKILL.md + AGENTS.md + README.md +
// manifest.json).
type NailPack struct {
	Name    string
	Version string
	ForgeID string
	Spec    string // the forge spec recorded in manifest.json
	SkillMD string
}

type manifestDoc struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	ForgeID string `json:"forge_id"`
	Spec    string `json:"spec"`
}

// ParseNailPack opens a nail package archive and extracts the fields
// the upgrade brief needs.
func ParseNailPack(data []byte) (NailPack, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return NailPack{}, fmt.Errorf("not a valid nail package (zip): %w", err)
	}
	var pack NailPack
	var haveManifest bool
	for _, f := range zr.File {
		switch f.Name {
		case "manifest.json":
			raw, err := readZipFile(f, 4<<20)
			if err != nil {
				return NailPack{}, fmt.Errorf("read manifest.json: %w", err)
			}
			var m manifestDoc
			if err := json.Unmarshal(raw, &m); err != nil {
				return NailPack{}, fmt.Errorf("decode manifest.json: %w", err)
			}
			pack.Name, pack.Version, pack.ForgeID, pack.Spec = m.Name, m.Version, m.ForgeID, m.Spec
			haveManifest = true
		case "SKILL.md":
			raw, err := readZipFile(f, 4<<20)
			if err != nil {
				return NailPack{}, fmt.Errorf("read SKILL.md: %w", err)
			}
			pack.SkillMD = string(raw)
		}
	}
	if !haveManifest {
		return NailPack{}, fmt.Errorf("manifest.json missing: not a nail package")
	}
	return pack, nil
}

func readZipFile(f *zip.File, limit int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, limit))
}

// intentMaxChars mirrors the gateway-side D2 shape gate
// (INTENT_MAX_CHARS default 4000, api_spec §5): the assembled upgrade
// brief must fit or the forge submit is rejected with INTENT_TOO_LONG.
const intentMaxChars = 4000

// BuildUpgradeBrief assembles the upgrade intent_brief: there is no
// dedicated reforge/upgrade endpoint (the forge_jobs "reforge" rounds
// are the in-job fire<->earth audit loop), so upgrading a nail is a NEW
// forge order whose brief carries the old pack's essentials plus the
// upgrade request. Budget order: the upgrade request is never cut, the
// old spec digest absorbs all truncation.
func BuildUpgradeBrief(pack NailPack, upgradeBrief string) (string, error) {
	upgradeBrief = strings.TrimSpace(upgradeBrief)
	if upgradeBrief == "" {
		return "", fmt.Errorf("upgrade_brief is required")
	}
	source := strings.TrimSpace(pack.Spec)
	if source == "" {
		source = strings.TrimSpace(pack.SkillMD)
	}
	header := fmt.Sprintf("Upgrade an existing nail %q (version %s, original forge %s). Preserve its working capabilities and apply the upgrade below.\n\n## Upgrade request\n%s\n\n## Original nail forge spec (baseline to preserve)\n",
		pack.Name, orDefault(pack.Version, "unknown"), orDefault(pack.ForgeID, "unknown"), upgradeBrief)
	budget := intentMaxChars - len([]rune(header))
	if budget < 200 {
		return "", fmt.Errorf("upgrade_brief is too long: the assembled intent brief must stay under %d chars (gateway INTENT_TOO_LONG gate); shorten it by ~%d chars", intentMaxChars, 200-budget)
	}
	digest := []rune(source)
	if len(digest) > budget {
		marker := []rune("\n[...spec truncated to fit the intent budget...]")
		digest = append(digest[:budget-len(marker)], marker...)
	}
	return header + string(digest), nil
}

func orDefault(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}
