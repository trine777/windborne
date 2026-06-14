package forgeworker

import "testing"

func TestThinIntent(t *testing.T) {
	cases := []struct {
		brief string
		thin  bool
	}{
		{"", true},
		{"   ", true},
		{"test", true},
		{"测试", true},
		{"测试一下", true},
		{"hi", true},
		{"asdf", true},
		{"x", true},
		{"做个", true},      // too few meaningful runes
		{"!!!???", true}, // punctuation only -> zero meaningful runes
		{"build a markdown table parser", false},
		{"做一个能解析 CSV 并校验字段的技能", false},
		{"总结会议纪要并提取行动项", false},
	}
	for _, tc := range cases {
		if got := thinIntent(tc.brief); got != tc.thin {
			t.Fatalf("thinIntent(%q) = %v, want %v", tc.brief, got, tc.thin)
		}
	}
}

func TestDeterministicClarifyNeeded(t *testing.T) {
	// A thin intent with no prior clarify and no supplied ore -> clarify.
	if need, qs := deterministicClarifyNeeded(&run{intentBrief: "test"}); !need || len(qs) == 0 {
		t.Fatalf("thin intent should need deterministic clarify, got need=%v qs=%v", need, qs)
	}
	// A thin intent is NOT re-clarified once a round was already settled.
	if need, _ := deterministicClarifyNeeded(&run{intentBrief: "test", clarifyRounds: 1}); need {
		t.Fatalf("already-clarified thin intent must not re-clarify")
	}
	// A thin brief but the owner supplied readable ore -> proceed (they
	// brought substance to transform).
	if need, _ := deterministicClarifyNeeded(&run{intentBrief: "test", suppliedOre: true}); need {
		t.Fatalf("supplied-ore intent must bypass the deterministic floor")
	}
	// A substantive intent -> no deterministic clarify.
	if need, _ := deterministicClarifyNeeded(&run{intentBrief: "build a robust CSV validation skill"}); need {
		t.Fatalf("substantive intent must not trip the floor")
	}
}
