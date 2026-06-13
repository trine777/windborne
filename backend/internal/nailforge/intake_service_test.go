package nailforge

import (
	"context"
	"testing"
	"time"
)

// ---- A. attachment upload + ownership isolation (forge-0008 §A) ----

func TestUploadAttachmentTextExtractedAndBound(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	up, err := f.svc.UploadAttachment(ctx, UploadAttachmentInput{
		AccountID: "acct-1", Filename: "notes.md", ContentType: "text/markdown",
		Data: []byte("# heading\nuser-brought ore"),
	})
	if err != nil {
		t.Fatalf("UploadAttachment: %v", err)
	}
	if up.DraftID == "" || up.Attachment.Kind != AttachmentKindText {
		t.Fatalf("unexpected upload result: %+v", up)
	}

	// Submit a forge binding this draft.
	res, err := f.svc.CreateForge(ctx, CreateForgeInput{
		AccountID: "acct-1", IntentBrief: "build a parser skill",
		AttachmentDraftID: up.DraftID,
	})
	if err != nil {
		t.Fatalf("CreateForge: %v", err)
	}
	// Worker read returns the extracted text.
	attaches, err := f.svc.ForgeAttachments(ctx, res.ForgeID)
	if err != nil {
		t.Fatalf("ForgeAttachments: %v", err)
	}
	if len(attaches) != 1 || attaches[0].ExtractedText == "" {
		t.Fatalf("expected 1 bound attachment with extracted text, got %+v", attaches)
	}
}

func TestUploadAttachmentRejectsUnsupportedType(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.UploadAttachment(context.Background(), UploadAttachmentInput{
		AccountID: "acct-1", Filename: "x.exe", ContentType: "application/octet-stream",
		Data: []byte("MZ..."),
	})
	if got := codeOf(t, err); got != "UPLOAD_NOT_SUPPORTED" {
		t.Fatalf("code = %s, want UPLOAD_NOT_SUPPORTED", got)
	}
}

func TestUploadAttachmentBinaryNoExtraction(t *testing.T) {
	f := newFixture(t)
	up, err := f.svc.UploadAttachment(context.Background(), UploadAttachmentInput{
		AccountID: "acct-1", Filename: "ref.pdf", ContentType: "application/pdf",
		Data: []byte("%PDF-1.7 binary"),
	})
	if err != nil {
		t.Fatalf("UploadAttachment: %v", err)
	}
	if up.Attachment.Kind != AttachmentKindBinary {
		t.Fatalf("kind = %s, want binary", up.Attachment.Kind)
	}
	a, err := f.repo.GetAttachment(context.Background(), up.Attachment.ID)
	if err != nil {
		t.Fatalf("GetAttachment: %v", err)
	}
	if a.ExtractedText != "" {
		t.Fatalf("binary attachment must not carry extracted text")
	}
}

func TestAttachmentOwnershipIsolation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	up, err := f.svc.UploadAttachment(ctx, UploadAttachmentInput{
		AccountID: "owner", Filename: "n.txt", ContentType: "text/plain", Data: []byte("hi"),
	})
	if err != nil {
		t.Fatalf("UploadAttachment: %v", err)
	}
	// A different account cannot list the owner's draft attachments.
	others, err := f.svc.ListDraftAttachments(ctx, "intruder", up.DraftID)
	if err != nil {
		t.Fatalf("ListDraftAttachments: %v", err)
	}
	if len(others) != 0 {
		t.Fatalf("cross-account draft listing must be empty, got %d", len(others))
	}
	// Nor delete it (returns ErrNotFound, not leaking existence).
	if err := f.svc.DeleteAttachment(ctx, "intruder", up.Attachment.ID); err == nil {
		t.Fatalf("cross-account delete must fail")
	}
	// Owner can still see + delete it.
	mine, _ := f.svc.ListDraftAttachments(ctx, "owner", up.DraftID)
	if len(mine) != 1 {
		t.Fatalf("owner must see own attachment, got %d", len(mine))
	}
	if err := f.svc.DeleteAttachment(ctx, "owner", up.Attachment.ID); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
}

func TestBindAttachmentsCrossAccountNotBound(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	up, _ := f.svc.UploadAttachment(ctx, UploadAttachmentInput{
		AccountID: "owner", Filename: "n.txt", ContentType: "text/plain", Data: []byte("hi"),
	})
	// Intruder submits a forge claiming the owner's draft id; nothing binds.
	res, err := f.svc.CreateForge(ctx, CreateForgeInput{
		AccountID: "intruder", IntentBrief: "build a parser skill", AttachmentDraftID: up.DraftID,
	})
	if err != nil {
		t.Fatalf("CreateForge: %v", err)
	}
	attaches, _ := f.svc.ForgeAttachments(ctx, res.ForgeID)
	if len(attaches) != 0 {
		t.Fatalf("intruder must not bind owner's attachments, got %d", len(attaches))
	}
}

// ---- B. clarify flow + accounting discipline (forge-0008 §B) ----

func TestClarifyRaiseAnswerReenqueuesNoBilling(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	job := f.createQueued(t, "acct-1")
	billsBefore := len(f.wallet.calls)
	enqueuedBefore := len(f.queue.msgs)

	turn, err := f.svc.RaiseClarify(ctx, job.ID, []string{"what output format?"})
	if err != nil {
		t.Fatalf("RaiseClarify: %v", err)
	}
	got, _ := f.repo.GetJob(ctx, job.ID)
	if got.Status != StatusClarifying {
		t.Fatalf("status = %s, want clarifying", got.Status)
	}

	// Owner-facing view exposes the pending clarify turn.
	view, err := f.svc.Job(ctx, "acct-1", job.ID)
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	if view.PendingClarify == nil || len(view.PendingClarify.Questions) != 1 {
		t.Fatalf("pending clarify not surfaced: %+v", view.PendingClarify)
	}

	// Answer -> queued + re-enqueue with ClarifyRound set, zero new billing.
	_, err = f.svc.AnswerClarify(ctx, "acct-1", job.ID, AnswerClarifyInput{
		TurnID: turn.ID, Answer: "a markdown table",
	})
	if err != nil {
		t.Fatalf("AnswerClarify: %v", err)
	}
	got, _ = f.repo.GetJob(ctx, job.ID)
	if got.Status != StatusQueued {
		t.Fatalf("status after answer = %s, want queued", got.Status)
	}
	if len(f.wallet.calls) != billsBefore {
		t.Fatalf("clarification must not touch billing: %v", f.wallet.calls[billsBefore:])
	}
	if len(f.queue.msgs) != enqueuedBefore+1 {
		t.Fatalf("answer must re-enqueue exactly once")
	}
	if last := f.queue.msgs[len(f.queue.msgs)-1]; last.ClarifyRound != turn.TurnSeq {
		t.Fatalf("re-enqueue clarify_round = %d, want %d", last.ClarifyRound, turn.TurnSeq)
	}
}

func TestAnswerClarifyStaleTurnRejected(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	job := f.createQueued(t, "acct-1")
	if _, err := f.svc.RaiseClarify(ctx, job.ID, []string{"q?"}); err != nil {
		t.Fatalf("RaiseClarify: %v", err)
	}
	_, err := f.svc.AnswerClarify(ctx, "acct-1", job.ID, AnswerClarifyInput{
		TurnID: "wrong-turn", Answer: "x",
	})
	if got := codeOf(t, err); got != "ClarifyTurnStale" {
		t.Fatalf("code = %s, want ClarifyTurnStale", got)
	}
}

func TestAnswerClarifyNotClarifyingRejected(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	job := f.createQueued(t, "acct-1") // still queued, never raised
	_, err := f.svc.AnswerClarify(ctx, "acct-1", job.ID, AnswerClarifyInput{
		TurnID: "any", Answer: "x",
	})
	if got := codeOf(t, err); got != "ForgeSessionClosed" {
		t.Fatalf("code = %s, want ForgeSessionClosed", got)
	}
}

func TestAnswerClarifyOwnershipIsolation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	job := f.createQueued(t, "owner")
	turn, _ := f.svc.RaiseClarify(ctx, job.ID, []string{"q?"})
	_, err := f.svc.AnswerClarify(ctx, "intruder", job.ID, AnswerClarifyInput{
		TurnID: turn.ID, Answer: "x",
	})
	if err == nil {
		t.Fatalf("cross-account clarify answer must fail")
	}
}

func TestClarifySweeperExpiresZeroBilling(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	job := f.createQueued(t, "acct-1")
	if _, err := f.svc.RaiseClarify(ctx, job.ID, []string{"q?"}); err != nil {
		t.Fatalf("RaiseClarify: %v", err)
	}
	releasesBefore := f.wallet.count("release")

	// Advance past the clarify deadline and sweep.
	f.clock.Advance(25 * time.Hour)
	if err := f.svc.ClarifySweepOnce(ctx); err != nil {
		t.Fatalf("ClarifySweepOnce: %v", err)
	}
	got, _ := f.repo.GetJob(ctx, job.ID)
	if got.Status != StatusRejected || got.FailReason != FailClarifyTimeout {
		t.Fatalf("swept job = %s/%s, want rejected/clarify_timeout", got.Status, got.FailReason)
	}
	if got.BillingState != BillingReleased {
		t.Fatalf("billing_state = %s, want released", got.BillingState)
	}
	if f.wallet.count("release") != releasesBefore+1 {
		t.Fatalf("sweeper must release the held reservation exactly once")
	}
}
