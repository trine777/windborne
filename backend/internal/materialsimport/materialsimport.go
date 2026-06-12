// Package materialsimport implements the batch intake pipeline that moves
// the NailForge raw-materials yard into the windborne materials table via
// POST /internal/ops/materials. The repository carries only the manifest
// (paths + metadata) and this tooling; material bodies live in the local,
// git-ignored data/materials/ directory (docs/ops/materials_import_manifest.md).
//
// Idempotency is server-side: the intake endpoint upserts on
// (source, external_id), so re-running the importer overwrites in place.
package materialsimport

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Closed sets mirror nailforge materials governance (forge-0004).
var (
	validCategories = map[string]bool{"quality_source": true, "domain_reference": true, "generic": true}
	validIPGrades   = map[string]bool{"commercial": true, "internal_only": true}
)

type Manifest struct {
	Version int     `yaml:"version"`
	Groups  []Group `yaml:"groups"`
}

type Group struct {
	Name     string     `yaml:"name"`
	Kind     string     `yaml:"kind"` // skillsmp | files
	Path     string     `yaml:"path"`
	Source   string     `yaml:"source"`
	Category string     `yaml:"category"`
	IPGrade  string     `yaml:"ip_grade"`
	Tags     []string   `yaml:"tags"`
	Items    []FileItem `yaml:"items"`
}

type FileItem struct {
	Path        string   `yaml:"path"`
	Source      string   `yaml:"source"`
	ExternalID  string   `yaml:"external_id"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Tags        []string `yaml:"tags"`
	Category    string   `yaml:"category"`
	IPGrade     string   `yaml:"ip_grade"`
	// Optional §10.5 review-gate fields; the server defaults them to
	// approved/human (human-curated manifests rarely need to set them).
	ReviewStatus string `yaml:"review_status"`
	Origin       string `yaml:"origin"`
}

// Entry is one intake row; the JSON shape matches the nailforge Material
// intake contract (POST /internal/ops/materials).
type Entry struct {
	Source       string     `json:"source"`
	ExternalID   string     `json:"external_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Content      string     `json:"content"`
	Tags         []string   `json:"tags"`
	Category     string     `json:"category"`
	IPGrade      string     `json:"ip_grade"`
	ReviewStatus string     `json:"review_status,omitempty"`
	Origin       string     `json:"origin,omitempty"`
	FetchedAt    *time.Time `json:"fetched_at,omitempty"`
}

func LoadManifest(path string) (Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest: %w", err)
	}
	if len(m.Groups) == 0 {
		return Manifest{}, fmt.Errorf("manifest has no groups")
	}
	for i, g := range m.Groups {
		if g.Name == "" {
			return Manifest{}, fmt.Errorf("group %d: name required", i)
		}
		switch g.Kind {
		case "skillsmp":
			if g.Path == "" || g.Source == "" {
				return Manifest{}, fmt.Errorf("group %s: path and source required", g.Name)
			}
			if err := checkGovernance(g.Name, g.Category, g.IPGrade); err != nil {
				return Manifest{}, err
			}
		case "files":
			if len(g.Items) == 0 {
				return Manifest{}, fmt.Errorf("group %s: files kind needs items", g.Name)
			}
			for _, it := range g.Items {
				if it.Path == "" || it.Source == "" || it.ExternalID == "" || it.Title == "" {
					return Manifest{}, fmt.Errorf("group %s item %q: path, source, external_id and title required", g.Name, it.Path)
				}
				if err := checkGovernance(g.Name+"/"+it.ExternalID, it.Category, it.IPGrade); err != nil {
					return Manifest{}, err
				}
			}
		default:
			return Manifest{}, fmt.Errorf("group %s: unknown kind %q", g.Name, g.Kind)
		}
	}
	return m, nil
}

func checkGovernance(where, category, ipGrade string) error {
	if !validCategories[category] {
		return fmt.Errorf("%s: category %q outside the closed set", where, category)
	}
	if !validIPGrades[ipGrade] {
		return fmt.Errorf("%s: ip_grade %q outside the closed set", where, ipGrade)
	}
	return nil
}

// GroupStats is the dry-run / progress summary for one manifest group.
type GroupStats struct {
	Group       string
	Entries     int
	Chars       int64
	MissingMeta int     // skillsmp fulltext files without a batch index row
	Samples     []Entry // content stripped, capped at 3
}

// sanitizeText drops NUL bytes: a handful of externally collected skill
// files carry 0x00, which Postgres text columns reject (the rest of the
// content is valid UTF-8 and worth keeping).
func sanitizeText(s string) string {
	if !strings.ContainsRune(s, 0) {
		return s
	}
	return strings.ReplaceAll(s, "\x00", "")
}

// StreamGroup walks one group and hands every Entry to emit in a stable
// order. limit > 0 caps the number of entries (smoke runs). emit == nil
// turns the walk into a pure stat collection (dry-run).
func StreamGroup(dir string, g Group, limit int, emit func(Entry) error) (GroupStats, error) {
	stats := GroupStats{Group: g.Name}
	handle := func(e Entry) error {
		e.Title = sanitizeText(e.Title)
		e.Description = sanitizeText(e.Description)
		e.Content = sanitizeText(e.Content)
		stats.Entries++
		stats.Chars += int64(len(e.Content))
		if len(stats.Samples) < 3 {
			sample := e
			sample.Content = ""
			stats.Samples = append(stats.Samples, sample)
		}
		if emit != nil {
			return emit(e)
		}
		return nil
	}

	switch g.Kind {
	case "skillsmp":
		return stats, streamSkillsMP(dir, g, limit, &stats, handle)
	case "files":
		for _, it := range g.Items {
			if limit > 0 && stats.Entries >= limit {
				break
			}
			raw, err := os.ReadFile(filepath.Join(dir, it.Path))
			if err != nil {
				return stats, fmt.Errorf("group %s: %w", g.Name, err)
			}
			tags := it.Tags
			if tags == nil {
				tags = []string{}
			}
			if err := handle(Entry{
				Source: it.Source, ExternalID: it.ExternalID, Title: it.Title,
				Description: it.Description, Content: string(raw), Tags: tags,
				Category: it.Category, IPGrade: it.IPGrade,
				ReviewStatus: it.ReviewStatus, Origin: it.Origin,
			}); err != nil {
				return stats, err
			}
		}
		return stats, nil
	default:
		return stats, fmt.Errorf("unknown kind %q", g.Kind)
	}
}

// skillsMeta is one batch index row joined onto fulltext by id.
type skillsMeta struct {
	Name        string
	Author      string
	Description string
	FetchedAt   *time.Time
}

type batchFile struct {
	Batch struct {
		FetchedAt string `yaml:"fetched_at"`
		Items     []struct {
			ID          string `yaml:"id"`
			Name        string `yaml:"name"`
			Author      string `yaml:"author"`
			Description string `yaml:"description"`
		} `yaml:"items"`
	} `yaml:"batch"`
}

func streamSkillsMP(dir string, g Group, limit int, stats *GroupStats, handle func(Entry) error) error {
	root := filepath.Join(dir, g.Path)
	meta, err := loadBatchMeta(filepath.Join(root, "batches"))
	if err != nil {
		return fmt.Errorf("group %s: %w", g.Name, err)
	}

	fulltextDir := filepath.Join(root, "fulltext")
	names, err := os.ReadDir(fulltextDir)
	if err != nil {
		return fmt.Errorf("group %s: %w", g.Name, err)
	}
	files := make([]string, 0, len(names))
	for _, d := range names {
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, d.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		if limit > 0 && stats.Entries >= limit {
			break
		}
		raw, err := os.ReadFile(filepath.Join(fulltextDir, name))
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		id := strings.TrimSuffix(name, ".md")
		content := string(raw)

		entry := Entry{
			Source:     g.Source,
			ExternalID: id,
			Content:    content,
			Category:   g.Category,
			IPGrade:    g.IPGrade,
			Tags:       append([]string{}, g.Tags...),
		}
		if m, ok := meta[id]; ok {
			entry.Title = m.Name
			entry.Description = m.Description
			entry.FetchedAt = m.FetchedAt
			if m.Author != "" {
				entry.Tags = append(entry.Tags, "author:"+m.Author)
			}
		} else {
			stats.MissingMeta++
		}
		if entry.Title == "" {
			entry.Title = frontmatterName(content)
		}
		if entry.Title == "" {
			entry.Title = id
		}
		if err := handle(entry); err != nil {
			return err
		}
	}
	return nil
}

func loadBatchMeta(batchDir string) (map[string]skillsMeta, error) {
	entries, err := os.ReadDir(batchDir)
	if err != nil {
		return nil, err
	}
	meta := map[string]skillsMeta{}
	for _, d := range entries {
		if d.IsDir() || !(strings.HasSuffix(d.Name(), ".yaml") || strings.HasSuffix(d.Name(), ".yml")) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(batchDir, d.Name()))
		if err != nil {
			return nil, err
		}
		var b batchFile
		if err := yaml.Unmarshal(raw, &b); err != nil {
			return nil, fmt.Errorf("batch %s: %w", d.Name(), err)
		}
		fetched := parseBatchTime(b.Batch.FetchedAt)
		for _, it := range b.Batch.Items {
			if it.ID == "" {
				continue
			}
			meta[it.ID] = skillsMeta{
				Name:        it.Name,
				Author:      it.Author,
				Description: it.Description,
				FetchedAt:   fetched,
			}
		}
	}
	return meta, nil
}

// parseBatchTime accepts the NailForge batch stamp form
// "2026-02-08T22:31:11.345939" (naive local time, no zone) plus RFC3339.
func parseBatchTime(s string) *time.Time {
	if s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05.999999", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			t = t.UTC()
			return &t
		}
	}
	return nil
}

// frontmatterName extracts `name:` from a leading YAML frontmatter block,
// used as the title fallback when a fulltext file has no batch index row.
func frontmatterName(content string) string {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, line := range lines[1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" {
			return ""
		}
		if rest, ok := strings.CutPrefix(trimmed, "name:"); ok {
			return strings.Trim(strings.TrimSpace(rest), `"'`)
		}
	}
	return ""
}
