package nailforge

import (
	"context"
	"testing"
)

func TestDeleteSkillSoftHidesFromList(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	skill := seedSkill(t, f, "acct_1")

	// Pre-condition: the skill is in the owner's list.
	if skills, _ := f.repo.ListSkills(ctx, "acct_1", nil, 10); len(skills) != 1 {
		t.Fatalf("seed list = %d skills, want 1", len(skills))
	}

	if err := f.svc.DeleteSkill(ctx, "acct_1", skill.ID); err != nil {
		t.Fatalf("DeleteSkill: %v", err)
	}

	// Decision 1: hidden from /me/skills.
	if skills, _ := f.repo.ListSkills(ctx, "acct_1", nil, 10); len(skills) != 0 {
		t.Fatalf("list after delete = %d skills, want 0 (soft-hidden)", len(skills))
	}
	// GetSkill (detail read / owner download) now 404s.
	if _, err := f.repo.GetSkill(ctx, skill.ID); err == nil {
		t.Fatalf("GetSkill after delete returned no error, want ErrNotFound")
	}
	// Decision 1: the row is retained (deleted_at stamped, not dropped).
	if deleted, _ := f.repo.SkillDeleted(ctx, "acct_1", skill.ID); !deleted {
		t.Fatalf("SkillDeleted = false, want true (row retained with deleted_at)")
	}
}

func TestDeleteSkillRejectsNonOwner(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	skill := seedSkill(t, f, "acct_1")

	// acct_2 cannot delete acct_1's skill → not-found (no ownership leak).
	if err := f.svc.DeleteSkill(ctx, "acct_2", skill.ID); codeOf(t, err) != "ErrNotFound" {
		t.Fatalf("non-owner delete code = %s, want ErrNotFound", codeOf(t, err))
	}
	// The skill is untouched in acct_1's library.
	if skills, _ := f.repo.ListSkills(ctx, "acct_1", nil, 10); len(skills) != 1 {
		t.Fatalf("owner list after foreign delete = %d, want 1 (intact)", len(skills))
	}
}

func TestDeleteSkillNotFound(t *testing.T) {
	f := newFixture(t)
	if err := f.svc.DeleteSkill(context.Background(), "acct_1", NewUUID()); codeOf(t, err) != "ErrNotFound" {
		t.Fatalf("delete missing skill code = %s, want ErrNotFound", codeOf(t, err))
	}
}

func TestDeleteSkillIsIdempotent(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	skill := seedSkill(t, f, "acct_1")

	if err := f.svc.DeleteSkill(ctx, "acct_1", skill.ID); err != nil {
		t.Fatalf("first delete: %v", err)
	}
	// Re-deleting an already soft-deleted skill is a no-op success (the
	// post-state is already the desired one).
	if err := f.svc.DeleteSkill(ctx, "acct_1", skill.ID); err != nil {
		t.Fatalf("second delete should be idempotent success, got: %v", err)
	}
}

func TestDeleteSkillValidatesInput(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.DeleteSkill(ctx, "", "some-id"); codeOf(t, err) != "ValidationError" {
		t.Fatalf("empty account code = %s, want ValidationError", codeOf(t, err))
	}
	if err := f.svc.DeleteSkill(ctx, "acct_1", "  "); codeOf(t, err) != "ValidationError" {
		t.Fatalf("blank skill id code = %s, want ValidationError", codeOf(t, err))
	}
}
