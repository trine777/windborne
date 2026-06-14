package forgeworker

import "testing"

func TestParseAtomPlan(t *testing.T) {
	cases := []string{
		`{"atoms":[{"id":"a1","action":"读取转写"}]}`,
		"```json\n{\"atoms\":[{\"id\":\"a1\",\"action\":\"读取转写\"}]}\n```",
		"前言散文\n{\"atoms\":[{\"id\":\"a1\",\"action\":\"读取转写\"}]}\n后语",
	}
	for i, c := range cases {
		plan, err := parseAtomPlan(c)
		if err != nil {
			t.Fatalf("case %d: parse err: %v", i, err)
		}
		if len(plan.Atoms) != 1 || plan.Atoms[0].ID != "a1" {
			t.Fatalf("case %d: bad plan %+v", i, plan)
		}
	}
	if _, err := parseAtomPlan("no json here"); err == nil {
		t.Fatal("expected error for non-JSON")
	}
}

func TestLintAtomPlan(t *testing.T) {
	clean := atomPlan{Atoms: []planAtom{
		{ID: "a1", Action: "读取转写全文", Acceptance: "全文载入"},
		{ID: "a2", Action: "切分发言段", Acceptance: "每段一发言者"},
		{ID: "a3", Action: "抽取候选信号", Acceptance: "每信号带锚点"},
		{ID: "a4", Action: "聚类真问题", Acceptance: "同问题归一簇"},
		{ID: "a5", Action: "按优先级排序", Acceptance: "降序输出"},
	}}
	if v := lintAtomPlan(clean); len(v) != 0 {
		t.Fatalf("clean plan should pass, got: %v", v)
	}

	tooFew := atomPlan{Atoms: []planAtom{{ID: "a1", Action: "做事", Acceptance: "ok"}}}
	if v := lintAtomPlan(tooFew); len(v) == 0 {
		t.Fatal("under-min plan should fail")
	}

	coarse := atomPlan{Atoms: []planAtom{
		{ID: "a1", Action: "读取转写然后切分再抽取信号", Acceptance: "ok"}, // 串多动作
		{ID: "a2", Action: "聚类", Acceptance: "ok"},
		{ID: "a3", Action: "评分", Acceptance: "ok"},
	}}
	if v := lintAtomPlan(coarse); len(v) == 0 {
		t.Fatal("coarse welded-action plan should fail")
	}

	noAcc := atomPlan{Atoms: []planAtom{
		{ID: "a1", Action: "读取", Acceptance: ""}, // 缺验收
		{ID: "a2", Action: "切分", Acceptance: "ok"},
		{ID: "a3", Action: "抽取", Acceptance: "ok"},
	}}
	if v := lintAtomPlan(noAcc); len(v) == 0 {
		t.Fatal("missing-acceptance plan should fail")
	}

	dup := atomPlan{Atoms: []planAtom{
		{ID: "a1", Action: "读取", Acceptance: "ok"},
		{ID: "a1", Action: "切分", Acceptance: "ok"}, // id 重复
		{ID: "a3", Action: "抽取", Acceptance: "ok"},
	}}
	if v := lintAtomPlan(dup); len(v) == 0 {
		t.Fatal("duplicate-id plan should fail")
	}
}
