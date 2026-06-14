package nailforge

import (
	"context"
	"strings"
	"testing"
)

// seedSkill lands a forged skill for the account directly through the
// repository (skips the full forge flow).
func seedSkill(t *testing.T, f *fixture, accountID string) Skill {
	t.Helper()
	ctx := context.Background()
	now := f.clock.Now().UTC()
	jobID := NewUUID()
	job := ForgeJob{
		ID: jobID, AccountID: accountID, Status: StatusDone,
		BillingState: BillingCommitted, CreatedAt: now, UpdatedAt: now,
	}
	if err := f.repo.InsertJob(ctx, job); err != nil {
		t.Fatalf("InsertJob: %v", err)
	}
	skill := Skill{
		ID: NewUUID(), AccountID: accountID, ForgeJobID: jobID,
		Name: "原名", Version: "0.1.0",
		Manifest:    map[string]any{"name": "原名", "version": "0.1.0"},
		ArtifactRef: "skills/" + jobID + ".tar.gz",
		DocStatus:   DocStatusComplete, BundleState: BundleFull,
		PublishState: PublishStateUnpublished, CreatedAt: now, UpdatedAt: now,
	}
	job.SkillID = skill.ID
	if err := f.repo.LandIntent(ctx, job, skill, nil); err != nil {
		t.Fatalf("LandIntent: %v", err)
	}
	return skill
}

func TestRenameWritesNameAndManifestKeepingVersion(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	skill := seedSkill(t, f, "acct_1")

	out, err := f.svc.Rename(ctx, "acct_1", skill.ID, "  解析器·改  ")
	if err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if out.Name != "解析器·改" {
		t.Fatalf("returned name = %q, want trimmed 解析器·改", out.Name)
	}
	got, err := f.repo.GetSkill(ctx, skill.ID)
	if err != nil {
		t.Fatalf("GetSkill: %v", err)
	}
	if got.Name != "解析器·改" {
		t.Fatalf("name column = %q, want 解析器·改", got.Name)
	}
	// M4: manifest.name is the single source and must track the rename.
	if got.Manifest["name"] != "解析器·改" {
		t.Fatalf("manifest.name = %v, want 解析器·改", got.Manifest["name"])
	}
	if got.Version != "0.1.0" || got.Manifest["version"] != "0.1.0" {
		t.Fatalf("version drifted: col=%q manifest=%v", got.Version, got.Manifest["version"])
	}
}

func TestRenameRejectsNonOwner(t *testing.T) {
	f := newFixture(t)
	skill := seedSkill(t, f, "acct_1")
	_, err := f.svc.Rename(context.Background(), "acct_2", skill.ID, "偷个名")
	if codeOf(t, err) != "SkillNotOwned" {
		t.Fatalf("code = %s, want SkillNotOwned", codeOf(t, err))
	}
}

func TestRenameValidatesName(t *testing.T) {
	f := newFixture(t)
	skill := seedSkill(t, f, "acct_1")
	for _, name := range []string{"   ", strings.Repeat("长", 81)} {
		if _, err := f.svc.Rename(context.Background(), "acct_1", skill.ID, name); codeOf(t, err) != "ValidationError" {
			t.Fatalf("name %q code = %s, want ValidationError", name, codeOf(t, err))
		}
	}
}

func TestRenameIsIdempotent(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	skill := seedSkill(t, f, "acct_1")
	if _, err := f.svc.Rename(ctx, "acct_1", skill.ID, "稳定名"); err != nil {
		t.Fatalf("first rename: %v", err)
	}
	out, err := f.svc.Rename(ctx, "acct_1", skill.ID, "稳定名")
	if err != nil {
		t.Fatalf("second rename: %v", err)
	}
	if out.Name != "稳定名" {
		t.Fatalf("name = %q, want 稳定名", out.Name)
	}
}
