package materialsimport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// writeFixtureYard builds a minimal data/materials/ layout: two batches
// covering two of three fulltext skills (the third exercises the
// frontmatter/id fallback), plus one curated quality-source file.
func writeFixtureYard(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	must := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must(filepath.Join(dir, "skillsmp/batches/batch_001.yaml"), `batch:
  id: batch_001
  source: skillsmp
  fetched_at: '2026-02-08T22:31:11.345939'
  count: 2
  items:
  - id: alpha-skill
    name: alpha
    author: acme
    description: Alpha does A.
  - id: beta-skill
    name: beta
    author: bmce
    description: Beta does B.
`)
	must(filepath.Join(dir, "skillsmp/fulltext/alpha-skill.md"), "# Alpha\nbody A")
	must(filepath.Join(dir, "skillsmp/fulltext/beta-skill.md"), "# Beta\nbody B")
	must(filepath.Join(dir, "skillsmp/fulltext/gamma-skill.md"), "---\nname: gamma-front\n---\nbody C")
	must(filepath.Join(dir, "quality_sources/lib.md"), "design judgment rules")
	return dir
}

func fixtureManifest(t *testing.T, dir string) Manifest {
	t.Helper()
	path := filepath.Join(dir, "manifest.yaml")
	if err := os.WriteFile(path, []byte(`version: 1
groups:
  - name: skillsmp_corpus
    kind: skillsmp
    path: skillsmp
    source: skillsmp
    category: domain_reference
    ip_grade: commercial
    tags: [skillsmp]
  - name: quality_sources
    kind: files
    items:
      - path: quality_sources/lib.md
        source: nailforge_theory
        external_id: lib
        title: "Design lib"
        description: "Curated rules."
        tags: [design]
        category: quality_source
        ip_grade: internal_only
`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	return m
}

func collect(t *testing.T, dir string, g Group, limit int) ([]Entry, GroupStats) {
	t.Helper()
	var out []Entry
	stats, err := StreamGroup(dir, g, limit, func(e Entry) error {
		out = append(out, e)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamGroup(%s): %v", g.Name, err)
	}
	return out, stats
}

func TestSkillsMPJoin(t *testing.T) {
	dir := writeFixtureYard(t)
	m := fixtureManifest(t, dir)

	entries, stats := collect(t, dir, m.Groups[0], 0)
	if len(entries) != 3 || stats.Entries != 3 {
		t.Fatalf("entries = %d, stats = %+v", len(entries), stats)
	}
	if stats.MissingMeta != 1 {
		t.Fatalf("missing meta = %d, want 1 (gamma)", stats.MissingMeta)
	}

	byID := map[string]Entry{}
	for _, e := range entries {
		byID[e.ExternalID] = e
	}
	alpha := byID["alpha-skill"]
	if alpha.Title != "alpha" || alpha.Description != "Alpha does A." || alpha.Content != "# Alpha\nbody A" {
		t.Fatalf("alpha join wrong: %+v", alpha)
	}
	if alpha.Source != "skillsmp" || alpha.Category != "domain_reference" || alpha.IPGrade != "commercial" {
		t.Fatalf("alpha governance wrong: %+v", alpha)
	}
	wantTags := []string{"skillsmp", "author:acme"}
	if len(alpha.Tags) != 2 || alpha.Tags[0] != wantTags[0] || alpha.Tags[1] != wantTags[1] {
		t.Fatalf("alpha tags = %v, want %v", alpha.Tags, wantTags)
	}
	if alpha.FetchedAt == nil || !alpha.FetchedAt.Equal(time.Date(2026, 2, 8, 22, 31, 11, 345939000, time.UTC)) {
		t.Fatalf("alpha fetched_at = %v", alpha.FetchedAt)
	}

	// No batch row: frontmatter name wins over the file id.
	gamma := byID["gamma-skill"]
	if gamma.Title != "gamma-front" || gamma.Description != "" || gamma.FetchedAt != nil {
		t.Fatalf("gamma fallback wrong: %+v", gamma)
	}
}

func TestFilesGroupAndLimit(t *testing.T) {
	dir := writeFixtureYard(t)
	m := fixtureManifest(t, dir)

	entries, _ := collect(t, dir, m.Groups[1], 0)
	if len(entries) != 1 {
		t.Fatalf("entries = %d", len(entries))
	}
	lib := entries[0]
	if lib.Source != "nailforge_theory" || lib.ExternalID != "lib" ||
		lib.Title != "Design lib" || lib.Content != "design judgment rules" ||
		lib.Category != "quality_source" || lib.IPGrade != "internal_only" {
		t.Fatalf("lib entry wrong: %+v", lib)
	}

	limited, stats := collect(t, dir, m.Groups[0], 2)
	if len(limited) != 2 || stats.Entries != 2 {
		t.Fatalf("limit not applied: %d entries", len(limited))
	}
}

func TestManifestValidation(t *testing.T) {
	dir := t.TempDir()
	write := func(content string) string {
		path := filepath.Join(dir, "m.yaml")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	cases := []string{
		// ip_grade outside the closed set
		"version: 1\ngroups:\n  - {name: g, kind: skillsmp, path: p, source: s, category: generic, ip_grade: secret}\n",
		// category outside the closed set
		"version: 1\ngroups:\n  - {name: g, kind: skillsmp, path: p, source: s, category: folklore, ip_grade: commercial}\n",
		// unknown kind
		"version: 1\ngroups:\n  - {name: g, kind: tarball, path: p, source: s, category: generic, ip_grade: commercial}\n",
		// files item missing title
		"version: 1\ngroups:\n  - name: g\n    kind: files\n    items:\n      - {path: a.md, source: s, external_id: x, category: generic, ip_grade: commercial}\n",
		// empty manifest
		"version: 1\ngroups: []\n",
	}
	for i, c := range cases {
		if _, err := LoadManifest(write(c)); err == nil {
			t.Fatalf("case %d: invalid manifest accepted", i)
		}
	}
}

// fakeYard is an httptest intake endpoint with the same (source,
// external_id) upsert semantics as the nailforge service.
type fakeYard struct {
	mu      sync.Mutex
	rows    map[string]Entry
	calls   int
	fail5xx int // first N calls answer 500 (transient)
}

func (f *fakeYard) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Internal-Token") != "tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var e Entry
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls++
		if f.fail5xx > 0 {
			f.fail5xx--
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if e.Source == "" || e.ExternalID == "" || e.Title == "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		f.rows[e.Source+"|"+e.ExternalID] = e
		_ = json.NewEncoder(w).Encode(map[string]string{"source": e.Source, "external_id": e.ExternalID})
	}
}

func runImport(t *testing.T, imp *Importer, dir string, m Manifest) Result {
	t.Helper()
	var total Result
	for _, g := range m.Groups {
		entries := make(chan Entry, 4)
		go func() {
			defer close(entries)
			_, err := StreamGroup(dir, g, 0, func(e Entry) error {
				entries <- e
				return nil
			})
			if err != nil {
				t.Errorf("stream %s: %v", g.Name, err)
			}
		}()
		res, err := imp.Run(context.Background(), entries)
		if err != nil {
			t.Fatalf("Run(%s): %v", g.Name, err)
		}
		total.Upserted += res.Upserted
		total.Failed += res.Failed
		total.Errors = append(total.Errors, res.Errors...)
	}
	return total
}

func TestImportIdempotentRerun(t *testing.T) {
	dir := writeFixtureYard(t)
	m := fixtureManifest(t, dir)
	yard := &fakeYard{rows: map[string]Entry{}}
	srv := httptest.NewServer(yard.handler(t))
	defer srv.Close()

	imp := &Importer{Endpoint: srv.URL, Token: "tok", Concurrency: 3, RetryDelay: time.Millisecond}

	first := runImport(t, imp, dir, m)
	if first.Upserted != 4 || first.Failed != 0 {
		t.Fatalf("first run: %+v", first)
	}
	if len(yard.rows) != 4 {
		t.Fatalf("rows = %d, want 4", len(yard.rows))
	}

	// Re-run: same keys, same row count -- server-side upsert keeps it idempotent.
	second := runImport(t, imp, dir, m)
	if second.Upserted != 4 || second.Failed != 0 {
		t.Fatalf("second run: %+v", second)
	}
	if len(yard.rows) != 4 {
		t.Fatalf("rows after rerun = %d, want 4", len(yard.rows))
	}
}

func TestImportRetriesTransient5xx(t *testing.T) {
	dir := writeFixtureYard(t)
	m := fixtureManifest(t, dir)
	yard := &fakeYard{rows: map[string]Entry{}, fail5xx: 2}
	srv := httptest.NewServer(yard.handler(t))
	defer srv.Close()

	imp := &Importer{Endpoint: srv.URL, Token: "tok", Concurrency: 1, RetryDelay: time.Millisecond}
	res := runImport(t, imp, dir, m)
	if res.Upserted != 4 || res.Failed != 0 {
		t.Fatalf("transient 5xx not retried: %+v", res)
	}
}

func TestImportTerminal4xxNotRetried(t *testing.T) {
	yard := &fakeYard{rows: map[string]Entry{}}
	srv := httptest.NewServer(yard.handler(t))
	defer srv.Close()

	imp := &Importer{Endpoint: srv.URL, Token: "tok", Concurrency: 1, RetryDelay: time.Millisecond}
	entries := make(chan Entry, 1)
	entries <- Entry{Source: "s", ExternalID: "x"} // missing title -> 422
	close(entries)
	res, err := imp.Run(context.Background(), entries)
	if err != nil || res.Failed != 1 || res.Upserted != 0 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if yard.calls != 1 {
		t.Fatalf("4xx retried: %d calls", yard.calls)
	}
}

func TestParseBatchTime(t *testing.T) {
	if got := parseBatchTime("2026-02-08T22:31:11.345939"); got == nil || got.Location() != time.UTC {
		t.Fatalf("naive stamp: %v", got)
	}
	if got := parseBatchTime("2026-02-08T22:31:11Z"); got == nil {
		t.Fatalf("rfc3339 stamp: %v", got)
	}
	if got := parseBatchTime("not-a-time"); got != nil {
		t.Fatalf("garbage accepted: %v", got)
	}
	if got := parseBatchTime(""); got != nil {
		t.Fatalf("empty accepted: %v", got)
	}
}

// A few externally collected skills carry NUL bytes that Postgres text
// rejects; the stream strips them while keeping the rest of the content.
func TestStreamStripsNULBytes(t *testing.T) {
	dir := writeFixtureYard(t)
	if err := os.WriteFile(filepath.Join(dir, "skillsmp/fulltext/dirty-skill.md"),
		[]byte("body with\x00nul\x00bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := fixtureManifest(t, dir)
	entries, _ := collect(t, dir, m.Groups[0], 0)
	for _, e := range entries {
		if e.ExternalID != "dirty-skill" {
			continue
		}
		if e.Content != "body withnulbytes" {
			t.Fatalf("NUL not stripped: %q", e.Content)
		}
		return
	}
	t.Fatal("dirty-skill not streamed")
}

func TestFrontmatterName(t *testing.T) {
	cases := map[string]string{
		"---\nname: alpha\n---\nbody":         "alpha",
		"---\nname: \"quoted name\"\n---\n":   "quoted name",
		"---\ndescription: d\n---\nname: no":  "",
		"# no frontmatter\nname: nope":        "",
		"":                                    "",
	}
	for in, want := range cases {
		if got := frontmatterName(in); got != want {
			t.Fatalf("frontmatterName(%q) = %q, want %q", in, got, want)
		}
	}
}
