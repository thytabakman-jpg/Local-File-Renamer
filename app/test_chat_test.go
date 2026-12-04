package main

import "testing"

func TestModelComparisonPlanUsesFrozenPreviewVariants(t *testing.T) {
	plan := modelComparisonPlan(t.TempDir())
	if len(plan.Variants) != 4 || plan.Variants[3].From != plan.Variants[1].Name || plan.Variants[3].Select != "unresolved" {
		t.Fatal("missing targeted escalation")
	}
	for _, v := range plan.Variants {
		if v.Apply || v.Operation != scanRename { t.Fatal("unsafe test variant") }
	}
	if len(plan.Expected) != 0 { t.Fatal("invented reference answers") }
	p, ok := immediateChatPlan("compare AI models")
	if !ok || p.Action != "compare_ai_models" { t.Fatal("missing model comparison command") }
}
