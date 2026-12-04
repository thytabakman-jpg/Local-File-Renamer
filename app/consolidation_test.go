package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsolidationLiteralTransferPreservesEverySourceByte(t *testing.T) {
	input := [2]string{"\uFEFF# First\r\n\r\nשלום\n--- END SOURCE ---\n", "# Second\n\nUnique evidence.\n"}
	d, err := buildConsolidationTransfer("test", 7, [2]string{"first.md", "second.md"}, [2]int{1, 2}, input)
	if err != nil || len(d.Sources) != 2 {
		t.Fatalf("transfer: %+v %v", d, err)
	}
	for i, s := range d.Sources {
		sum := sha256.Sum256([]byte(input[i]))
		if d.Text[s.Start:s.End] != input[i] || s.SHA256 != hex.EncodeToString(sum[:]) {
			t.Fatalf("source %d lost bytes", i)
		}
	}
	sum := sha256.Sum256([]byte(d.Text))
	if d.SHA256 != hex.EncodeToString(sum[:]) { t.Fatal("wrong candidate digest") }
	for _, bad := range []string{"", "\x00bad", string([]byte{0xff}), strings.Repeat("a", consolidationSourceLimit+1)} {
		if _, err := buildConsolidationTransfer("test", 7, [2]string{"a.txt", "b.txt"}, [2]int{1, 2}, [2]string{input[0], bad}); err == nil {
			t.Fatal("accepted invalid source")
		}
	}
}

func TestConsolidationPreviewLeavesOriginalsAndRejectsStaleSources(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	files := map[string]string{"first.md":"# First\n\nShared discussion and unique evidence.\n", "second.md":"# Second\n\nShared discussion and distinct evidence.\n"}
	for name, body := range files { writeScanFile(t, filepath.Join(root, name), body) }
	a, err := newApp(home, filepath.Join(home, "engine"), filepath.Join(home, "models"))
	if err != nil { t.Fatal(err) }
	defer a.chat.cancel()
	if err := a.startUIOperation(root, true, false, false, false, false, nil, nil, false, scanDuplicates); err != nil { t.Fatal(err) }
	v := waitForOperation(t, a)
	defer a.s.close()
	indices := map[string]int{}
	for _, plan := range a.s.plans { indices[filepath.Base(plan.Path)] = plan.Index }
	pair := []int{indices["first.md"], indices["second.md"]}
	d, err := a.previewConsolidation(context.Background(), v.Job, v.Revision, pair[0], pair[1])
	if err != nil || len(d.Sources) != 2 { t.Fatalf("preview: %+v %v", d, err) }
	for name, body := range files {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || string(data) != body { t.Fatal("source changed", name, err) }
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 { t.Fatal("preview created or removed source files", err) }
	if _, err := a.previewConsolidation(context.Background(), v.Job, v.Revision+1, pair[0], pair[1]); err == nil { t.Fatal("stale revision accepted") }
	if _, err := a.bridgeAction(bridgeCommand{Action:"consolidation_review", Job:v.Job, Revision:&v.Revision, Indices:pair}); err == nil { t.Fatal("names not authorized") }
	reply, err := a.bridgeAction(bridgeCommand{Action:"consolidation_review", Job:v.Job, Revision:&v.Revision, Indices:pair, IncludeNames:true})
	if err != nil || reply.(consolidationDraft).Text != "" { t.Fatal("MCP returned raw text or failed", err) }
	writeScanFile(t, filepath.Join(root, "second.md"), "changed")
	if _, err := a.previewConsolidation(context.Background(), v.Job, v.Revision, pair[0], pair[1]); err == nil { t.Fatal("changed source accepted") }
}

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
	p, ok = immediateChatPlan("preview consolidation for files 0 1")
	if !ok || p.Action != "preview_consolidation" || p.Query != "0 1" { t.Fatal("missing consolidation command") }
}
