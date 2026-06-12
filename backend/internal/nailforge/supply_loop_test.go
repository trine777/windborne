package nailforge

// Quality-source supply loop tests (forge_order_loop_spec §10):
// gap aggregation, ticket disposition and the review gate on retrieval.

import (
	"context"
	"testing"
)

func TestReportMaterialGapsAggregates(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	// Same (domain, gap) from two forges merges; whitespace/case folds.
	if _, err := f.svc.ReportMaterialGaps(ctx, "forge-1", []MaterialGap{
		{Domain: "Presentation", Gap: "Positive  Voice Paradigms", Detail: "d1"},
	}); err != nil {
		t.Fatalf("report 1: %v", err)
	}
	if _, err := f.svc.ReportMaterialGaps(ctx, "forge-2", []MaterialGap{
		{Domain: "presentation", Gap: "positive voice paradigms", Detail: "d2"},
		{Domain: "fintech", Gap: "caliber anchors"},
		{Domain: "x", Gap: "   "}, // empty gap skipped
	}); err != nil {
		t.Fatalf("report 2: %v", err)
	}

	open, err := f.svc.OpsListMaterialRequests(ctx, RequestOpen, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(open) != 2 {
		t.Fatalf("open tickets = %d, want 2 (aggregated): %+v", len(open), open)
	}
	// seen_count DESC: the recurring presentation gap ranks first.
	first := open[0]
	if first.Domain != "presentation" || first.GapKey != "positive voice paradigms" || first.SeenCount != 2 {
		t.Fatalf("top ticket = %+v", first)
	}
	if first.Detail != "d2" || first.LastForgeID != "forge-2" {
		t.Fatalf("aggregation must refresh detail/last_forge_id: %+v", first)
	}

	// Disposition: fulfilled closes the ticket; the same gap afterwards
	// opens a fresh row (recurrence is a new signal).
	if _, err := f.svc.OpsSetMaterialRequestStatus(ctx, first.ID, RequestFulfilled, "11111111-1111-4111-8111-111111111111"); err != nil {
		t.Fatalf("set status: %v", err)
	}
	if _, err := f.svc.ReportMaterialGaps(ctx, "forge-3", []MaterialGap{
		{Domain: "presentation", Gap: "positive voice paradigms"},
	}); err != nil {
		t.Fatalf("report 3: %v", err)
	}
	open, err = f.svc.OpsListMaterialRequests(ctx, RequestOpen, 0)
	if err != nil {
		t.Fatalf("list 2: %v", err)
	}
	fresh := 0
	for _, req := range open {
		if req.Domain == "presentation" && req.SeenCount == 1 {
			fresh++
		}
	}
	if fresh != 1 {
		t.Fatalf("recurrence after fulfilled must open a fresh row: %+v", open)
	}

	// Status validation closed set.
	if _, err := f.svc.OpsSetMaterialRequestStatus(ctx, first.ID, "open", ""); err == nil {
		t.Fatal("re-opening through the status endpoint must be rejected")
	}
}

func TestReviewGateFiltersRetrieval(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	pending, err := f.svc.OpsUpsertMaterial(ctx, Material{
		Source: "machine_distilled", ExternalID: "distilled-x-y",
		Title: "distilled voice rules", Content: "rule about voice paradigms",
		Category: MaterialCategoryQualitySource, IPGrade: IPGradeCommercial,
		ReviewStatus: ReviewPendingReview, Origin: OriginMachineDistilled,
		DistilledFrom: []string{"22222222-2222-4222-8222-222222222222"},
	})
	if err != nil {
		t.Fatalf("upsert pending: %v", err)
	}

	hits, err := f.svc.SearchMaterials(ctx, "voice paradigms", "", 5)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("pending_review ore must not reach the forge retrieval surface: %+v", hits)
	}

	if _, err := f.svc.OpsReviewMaterial(ctx, pending.ID, "approve"); err != nil {
		t.Fatalf("approve: %v", err)
	}
	hits, err = f.svc.SearchMaterials(ctx, "voice paradigms", "", 5)
	if err != nil {
		t.Fatalf("search 2: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != pending.ID {
		t.Fatalf("approved ore must be retrievable: %+v", hits)
	}

	// Reject pulls it back out; action closed set is enforced.
	if _, err := f.svc.OpsReviewMaterial(ctx, pending.ID, "reject"); err != nil {
		t.Fatalf("reject: %v", err)
	}
	hits, _ = f.svc.SearchMaterials(ctx, "voice paradigms", "", 5)
	if len(hits) != 0 {
		t.Fatalf("rejected ore must not be retrievable: %+v", hits)
	}
	if _, err := f.svc.OpsReviewMaterial(ctx, pending.ID, "promote"); err == nil {
		t.Fatal("unknown review action must be rejected")
	}
}

func TestOpsUpsertMaterialValidatesReviewClosedSets(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	if _, err := f.svc.OpsUpsertMaterial(ctx, Material{
		Source: "s", ExternalID: "e", Title: "t", ReviewStatus: "maybe",
	}); err == nil {
		t.Fatal("review_status outside the closed set must be rejected")
	}
	if _, err := f.svc.OpsUpsertMaterial(ctx, Material{
		Source: "s", ExternalID: "e", Title: "t", Origin: "alien",
	}); err == nil {
		t.Fatal("origin outside the closed set must be rejected")
	}
	// Defaults: human intake lands approved/human.
	m, err := f.svc.OpsUpsertMaterial(ctx, Material{Source: "s", ExternalID: "e2", Title: "t"})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if m.ReviewStatus != ReviewApproved || m.Origin != OriginHuman {
		t.Fatalf("defaults wrong: %+v", m)
	}
}
