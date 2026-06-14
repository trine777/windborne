package forgeworker

import (
	"context"
	"strings"
	"testing"
)

// The decompose node pauses the forge when the control plane opens the
// selection gate (N > PackagesPerUnit): no fire, no billing commit, and the
// message is acked (Run returns nil) so the owner's decision re-enqueues.
func TestDecomposeGatePausesBeforeFire(t *testing.T) {
	control := newFakeControl("paid")
	control.decompResult = DecompositionResult{ProposedCount: 7, BilledUnits: 2, GateRequired: true}
	pipe, _ := newTestPipeline(control, &MockDeepSeek{DecomposePackages: 7})
	pipe.Cfg.DecompEnabled = true

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(control.bills) != 0 {
		t.Fatalf("paused gate must not bill, got %v", control.bills)
	}
	trace := strings.Join(control.nodes(), ",")
	if !strings.Contains(trace, "decompose/ok") {
		t.Fatalf("trace missing decompose node: %s", trace)
	}
	if strings.Contains(trace, "fire/") {
		t.Fatalf("paused gate must not reach fire: %s", trace)
	}
	if len(control.recordedDecomp) != 1 || len(control.recordedDecomp[0]) != 7 {
		t.Fatalf("expected 7 packages recorded, got %+v", control.recordedDecomp)
	}
}

// A single-package proposal (N <= PackagesPerUnit) is auto-decided: no
// pause, the forge proceeds straight to fire and commits.
func TestDecomposeNoGateProceeds(t *testing.T) {
	control := newFakeControl("paid")
	control.decompResult = DecompositionResult{ProposedCount: 1, BilledUnits: 1, GateRequired: false}
	pipe, _ := newTestPipeline(control, &MockDeepSeek{DecomposePackages: 1})
	pipe.Cfg.DecompEnabled = true

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing actions = %v, want [commit]", got)
	}
	trace := strings.Join(control.nodes(), ",")
	if !strings.Contains(trace, "decompose/ok") || !strings.Contains(trace, "fire/ok") {
		t.Fatalf("trace missing decompose+fire: %s", trace)
	}
}

// On resume after the owner decided, the worker reads the decided plan back
// and proceeds to fire WITHOUT re-proposing (no RecordDecomposition call),
// folding the kept package scope into the fire context.
func TestDecomposeResumeUsesDecidedPlan(t *testing.T) {
	control := newFakeControl("paid")
	control.decompPlan = &DecompositionPlan{
		Status: "decided", ProposedCount: 7, BilledCount: 7, BilledUnits: 2,
		Packages: []DecompositionPackage{
			{Title: "alpha parser"}, {Title: "beta formatter"},
		},
	}
	llm := &capturingLLM{inner: &MockDeepSeek{}}
	pipe, _ := newTestPipeline(control, llm)
	pipe.Cfg.DecompEnabled = true

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(control.recordedDecomp) != 0 {
		t.Fatalf("resume must not re-propose, got %+v", control.recordedDecomp)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing actions = %v, want [commit]", got)
	}
	llm.mu.Lock()
	defer llm.mu.Unlock()
	var fireScoped bool
	for _, req := range llm.reqs {
		if ContainsPhase(req, "fire") && strings.Contains(req.Messages[1].Content, "Decomposition scope") &&
			strings.Contains(req.Messages[1].Content, "alpha parser") {
			fireScoped = true
		}
	}
	if !fireScoped {
		t.Fatalf("fire context missing the decomposition scope block")
	}
}
