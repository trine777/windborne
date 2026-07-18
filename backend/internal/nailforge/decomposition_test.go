package nailforge

import (
	"context"
	"testing"
)

func pkgs(n int) []DecompositionPackage {
	out := make([]DecompositionPackage, n)
	for i := range out {
		out[i] = DecompositionPackage{Title: "package", Responsibilities: []string{"do a thing"}}
	}
	return out
}

func TestDecompUnitsLadder(t *testing.T) {
	cases := []struct {
		count     int
		wantUnits int
		wantOver  bool
	}{
		{1, 1, false}, {5, 1, false},
		{6, 2, false}, {10, 2, false},
		{11, 3, false}, {15, 3, false},
		{16, 3, true}, {99, 3, true},
		{0, 1, false},
	}
	for _, c := range cases {
		units, over := DecompUnits(c.count, 5, 3)
		if units != c.wantUnits || over != c.wantOver {
			t.Errorf("DecompUnits(%d)=(%d,%v), want (%d,%v)", c.count, units, over, c.wantUnits, c.wantOver)
		}
	}
}

func TestRecordDecompositionNoGate(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct")

	res, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(3))
	if err != nil {
		t.Fatalf("RecordDecomposition: %v", err)
	}
	if res.GateRequired {
		t.Fatalf("3 packages must not open the gate")
	}
	if res.BilledUnits != 1 || res.Status != DecompDecided {
		t.Fatalf("res=%+v, want 1 unit decided", res)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusQueued {
		t.Fatalf("status=%s, want queued (no pause)", got.Status)
	}
	if got.Decomposition == nil || got.Decomposition.Status != DecompDecided || got.Decomposition.BilledUnits != 1 {
		t.Fatalf("decomposition=%+v", got.Decomposition)
	}
}

func TestRecordDecompositionOpensGate(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct")

	res, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(7))
	if err != nil {
		t.Fatalf("RecordDecomposition: %v", err)
	}
	if !res.GateRequired || res.BilledUnits != 2 || res.OverLimit {
		t.Fatalf("res=%+v, want gate 2 units no over-limit", res)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusClarifying {
		t.Fatalf("status=%s, want clarifying", got.Status)
	}
	if got.Decomposition.Status != DecompPending {
		t.Fatalf("decomposition status=%s, want pending", got.Decomposition.Status)
	}
}

func TestRecordDecompositionOverLimitGate(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct")
	res, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(16))
	if err != nil {
		t.Fatalf("RecordDecomposition: %v", err)
	}
	if !res.GateRequired || !res.OverLimit {
		t.Fatalf("res=%+v, want gate + over_limit", res)
	}
}

func TestDecideContinuePlacesExtraReservation(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct") // free primary
	if _, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(7)); err != nil {
		t.Fatalf("record: %v", err)
	}
	freeBefore := f.wallet.count("reserve_free")
	paidBefore := f.wallet.count("reserve") - freeBefore

	view, err := f.svc.DecideDecomposition(context.Background(), "acct", job.ID, DecideDecompositionInput{Action: DecompActionContinue})
	if err != nil {
		t.Fatalf("DecideDecomposition: %v", err)
	}
	if view.Status != StatusQueued {
		t.Fatalf("status=%s, want queued", view.Status)
	}
	if view.Decomposition == nil || view.Decomposition.BilledUnits != 2 || view.Decomposition.BilledCount != 7 {
		t.Fatalf("decomposition view=%+v", view.Decomposition)
	}
	// Exactly one extra PAID reservation placed (unit 2); free quota only
	// covered the primary.
	paidAfter := f.wallet.count("reserve") - f.wallet.count("reserve_free")
	if paidAfter-paidBefore != 1 {
		t.Fatalf("paid reserves delta=%d, want 1", paidAfter-paidBefore)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if len(got.ExtraReservations) != 1 || got.ExtraReservations[0].State != ExtraReservationReserved {
		t.Fatalf("extra reservations=%+v", got.ExtraReservations)
	}
	if got.ReservationKind != ReservationKindFree {
		t.Fatalf("primary kind=%s, want free (free quota offset only the primary)", got.ReservationKind)
	}
	// Re-enqueued for the worker to resume.
	if len(f.queue.msgs) < 2 {
		t.Fatalf("expected re-enqueue, msgs=%d", len(f.queue.msgs))
	}
}

func TestDecideSubsetDowngradeNoExtraReservation(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct")
	if _, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(7)); err != nil {
		t.Fatalf("record: %v", err)
	}
	paidBefore := f.wallet.count("reserve") - f.wallet.count("reserve_free")

	view, err := f.svc.DecideDecomposition(context.Background(), "acct", job.ID, DecideDecompositionInput{
		Action: DecompActionSubset, KeepIndices: []int{0, 2, 4}, // trim 7 -> 3, tier 1
	})
	if err != nil {
		t.Fatalf("DecideDecomposition: %v", err)
	}
	if view.Decomposition.BilledUnits != 1 || view.Decomposition.BilledCount != 3 {
		t.Fatalf("decomposition view=%+v, want 1 unit / 3 packages", view.Decomposition)
	}
	paidAfter := f.wallet.count("reserve") - f.wallet.count("reserve_free")
	if paidAfter != paidBefore {
		t.Fatalf("subset downgrade must place no extra reservation (delta=%d)", paidAfter-paidBefore)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if len(got.ExtraReservations) != 0 {
		t.Fatalf("extra reservations=%+v, want none", got.ExtraReservations)
	}
}

func TestDecideOverLimitGuards(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct")
	if _, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(16)); err != nil {
		t.Fatalf("record: %v", err)
	}
	// Continue at 16 packages is blocked: the owner MUST trim to <= 15.
	if _, err := f.svc.DecideDecomposition(context.Background(), "acct", job.ID, DecideDecompositionInput{Action: DecompActionContinue}); err != ErrDecompOverLimit {
		t.Fatalf("continue err=%v, want ErrDecompOverLimit", err)
	}
	// Keeping 16 is still over the ceiling.
	keep16 := make([]int, 16)
	for i := range keep16 {
		keep16[i] = i
	}
	if _, err := f.svc.DecideDecomposition(context.Background(), "acct", job.ID, DecideDecompositionInput{Action: DecompActionSubset, KeepIndices: keep16}); err != ErrDecompOverLimit {
		t.Fatalf("subset 16 err=%v, want ErrDecompOverLimit", err)
	}
	// Trimming to 5 lands tier 1.
	view, err := f.svc.DecideDecomposition(context.Background(), "acct", job.ID, DecideDecompositionInput{Action: DecompActionSubset, KeepIndices: []int{0, 1, 2, 3, 4}})
	if err != nil {
		t.Fatalf("subset 5: %v", err)
	}
	if view.Decomposition.BilledUnits != 1 {
		t.Fatalf("billed units=%d, want 1", view.Decomposition.BilledUnits)
	}
}

func TestDecideInsufficientKeepsGateOpen(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct")
	if _, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(7)); err != nil {
		t.Fatalf("record: %v", err)
	}
	f.wallet.reserveErr = WalletErrInsufficient

	_, err := f.svc.DecideDecomposition(context.Background(), "acct", job.ID, DecideDecompositionInput{Action: DecompActionContinue})
	if err != ErrInsufficient {
		t.Fatalf("err=%v, want ErrInsufficient", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusClarifying || got.Decomposition.Status != DecompPending {
		t.Fatalf("gate must stay open: status=%s decomp=%s", got.Status, got.Decomposition.Status)
	}
	if len(got.ExtraReservations) != 0 {
		t.Fatalf("no extra reservation should persist on insufficient: %+v", got.ExtraReservations)
	}
}

func TestExtraReservationCommitReleaseIdempotent(t *testing.T) {
	f := newFixture(t)
	job := ForgeJob{
		ID: "job-x", AccountID: "acct", Status: StatusForging,
		BillingState: BillingReserved, ReservationID: "res-primary", ReservationKind: ReservationKindPaid,
		ExtraReservations: []ExtraReservation{
			{ReservationID: "res-2", Kind: ReservationKindPaid, Seq: 2, State: ExtraReservationReserved},
			{ReservationID: "res-3", Kind: ReservationKindPaid, Seq: 3, State: ExtraReservationReserved},
		},
	}
	if err := f.svc.commitExtras(context.Background(), &job); err != nil {
		t.Fatalf("commitExtras: %v", err)
	}
	if c := f.wallet.count("commit:"); c != 2 {
		t.Fatalf("commit calls=%d, want 2", c)
	}
	// Second commit is a no-op (already committed) -> no new wallet calls.
	if err := f.svc.commitExtras(context.Background(), &job); err != nil {
		t.Fatalf("commitExtras replay: %v", err)
	}
	if c := f.wallet.count("commit:"); c != 2 {
		t.Fatalf("commit calls after replay=%d, want 2 (idempotent)", c)
	}
	for _, e := range job.ExtraReservations {
		if e.State != ExtraReservationCommitted {
			t.Fatalf("extra %s state=%s, want committed", e.ReservationID, e.State)
		}
	}

	// Release path on a fresh reserved job is likewise idempotent.
	rel := ForgeJob{ExtraReservations: []ExtraReservation{
		{ReservationID: "res-9", Kind: ReservationKindPaid, Seq: 2, State: ExtraReservationReserved},
	}}
	f.svc.releaseExtras(context.Background(), &rel)
	f.svc.releaseExtras(context.Background(), &rel)
	if c := f.wallet.count("release:res-9"); c != 1 {
		t.Fatalf("release calls=%d, want 1 (idempotent)", c)
	}
	if rel.ExtraReservations[0].State != ExtraReservationReleased {
		t.Fatalf("extra state=%s, want released", rel.ExtraReservations[0].State)
	}
}

func TestExtraReservationCommitFailsClosedWhenNotHeld(t *testing.T) {
	f := newFixture(t)
	job := ForgeJob{ExtraReservations: []ExtraReservation{
		{ReservationID: "released-res", Kind: ReservationKindPaid, Seq: 2, State: ExtraReservationReserved},
	}}
	f.wallet.commitErr = WalletErrResNotHeld
	if err := f.svc.commitExtras(context.Background(), &job); err != WalletErrResNotHeld {
		t.Fatalf("commitExtras err=%v, want WalletErrResNotHeld", err)
	}
	if job.ExtraReservations[0].State != ExtraReservationReserved {
		t.Fatalf("extra state=%s, must remain reserved after failed commit", job.ExtraReservations[0].State)
	}
}

func TestDecompositionSweepReleasesTimedOutGate(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct")
	if _, err := f.svc.RecordDecomposition(context.Background(), job.ID, pkgs(7)); err != nil {
		t.Fatalf("record: %v", err)
	}
	// Push past CLARIFY_DEADLINE so the gate is stale.
	f.clock.Advance(25 * 60 * 60 * 1e9) // 25h
	if err := f.svc.DecompositionSweepOnce(context.Background()); err != nil {
		t.Fatalf("DecompositionSweepOnce: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusRejected || got.FailReason != FailDecomposeTimeout {
		t.Fatalf("status=%s reason=%s, want rejected/decompose_timeout", got.Status, got.FailReason)
	}
	if got.BillingState != BillingReleased {
		t.Fatalf("billing=%s, want released (zero charge)", got.BillingState)
	}
}
