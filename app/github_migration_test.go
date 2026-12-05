package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGitHubMigrationCommandGates(t *testing.T) {
	job := "0123456789abcdef0123456789abcdef"
	digest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	for _, c := range []githubCommand{
		{Action: "arbitrary-shell"}, {Action: "inspect", Job: "../../private"},
		{Action: "prepare", Source: "owner/a", Destination: "owner/b", Selections: []string{"."}},
		{Action: "publish", Job: job, Approval: digest},
		{Action: "publish", Job: job, Authorized: true, Approval: "yes"},
		{Action: "finalize", Job: job, Authorized: true, Approval: digest},
		{Action: "resolve", Job: job, Authorized: true, Key: digest},
	} {
		if c.validate() == nil {
			t.Fatalf("unsafe command admitted: %+v", c)
		}
	}
	for _, c := range []githubCommand{
		{Action: "status"}, {Action: "inspect", Job: job},
		{Action: "prepare", Authorized: true, Source: "owner/a", Destination: "owner/b", Selections: []string{"."}},
		{Action: "publish", Job: job, Authorized: true, Approval: digest},
		{Action: "finalize", Job: job, Authorized: true, Approval: digest, HistoryConfirmed: true},
	} {
		if e := c.validate(); e != nil {
			t.Fatal(e)
		}
	}
}
func TestGitHubMigrationArchiveAndPages(t *testing.T) {
	home := t.TempDir()
	if githubInstallArchive(home, []byte("not the engine")) == nil {
		t.Fatal("accepted untrusted archive")
	}
	rows := make([]any, 251)
	p := githubPage(rows, 100)
	if p["total"] != 251 || p["next_offset"] != 200 || len(p["rows"].([]any)) != 100 {
		t.Fatalf("bad page: %+v", p)
	}
	small, lists := githubCompact(map[string]any{"preview": map[string]any{"approval": "exact", "paths": map[string]any{"a": "b"}}})
	if small["preview"].(map[string]any)["approval"] != "exact" || len(lists["preview.paths"]) != 1 {
		t.Fatal("lost approval or paths")
	}
	compact, fields := githubCompact(map[string]any{"status": map[string]any{"phase": "BLOCKED", "ambiguity": map[string]any{"path": "a", "candidates": []any{"b", "c"}}}})
	if compact["status"].(map[string]any)["phase"] != "BLOCKED" || len(fields["status.ambiguity.candidates"]) != 2 {
		t.Fatal("lost nested status or ambiguity choices")
	}
}
func TestGitHubMigrationEngineProbe(t *testing.T) {
	archive := os.Getenv("MIGRATOR_ZIP")
	if archive == "" {
		archive = filepath.Join("..", "packaging", "github-migrator-v3.1.zip")
	}
	data, e := os.ReadFile(archive)
	if e != nil {
		t.Fatal(e)
	}
	home := t.TempDir()
	if e = githubInstallArchive(home, data); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(githubHome(home), githubEngineName)); e != nil {
		t.Fatal(e)
	}
	var s githubMigrationService
	if _, e = s.action(home, githubCommand{Action: "probe"}); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(time.Minute)
	for time.Now().Before(deadline) {
		v, e := s.action(home, githubCommand{Action: "status"})
		if e != nil {
			t.Fatal(e)
		}
		m := v.(map[string]any)
		if !m["active"].(bool) {
			if m["error"] != "" || m["result"].(map[string]any)["engine_version"] != "3.1" {
				t.Fatalf("probe failed: %+v", m)
			}
			s.close()
			if _, e = s.action(home, githubCommand{Action: "probe"}); e == nil {
				t.Fatal("started worker after close")
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("probe did not finish")
}

func TestGitHubMigrationBridgeDispatch(t *testing.T) {
	a := &application{home: t.TempDir()}
	v, e := a.bridgeAction(bridgeCommand{Action: "github_migration", GitHub: &githubCommand{Action: "status"}})
	if e != nil {
		t.Fatal(e)
	}
	if v == nil {
		t.Fatal("missing migration status")
	}
	if _, e = a.bridgeAction(bridgeCommand{Action: "github_migration"}); e == nil {
		t.Fatal("missing nested command admitted")
	}
}

func TestGitHubMigrationByteBoundedDetails(t *testing.T) {
	large := strings.Repeat("漢<", 90000)
	original := []any{large, strings.Repeat("a", 120000), strings.Repeat("b", 120000), strings.Repeat("c", 120000)}
	rows := githubDetailRows(original)
	var fragments strings.Builder
	offset := 0
	seen := 0
	for {
		page := githubPage(rows, offset)
		data, err := json.Marshal(page)
		if err != nil || len(data) > 512<<10 {
			t.Fatalf("MCP page size %d: %v", len(data), err)
		}
		for _, row := range page["rows"].([]any) {
			seen++
			if part, ok := row.(map[string]any); ok && part["row_index"] == 0 {
				fragments.WriteString(part["json_fragment"].(string))
			}
		}
		next := page["next_offset"].(int)
		if next == 0 {
			break
		}
		if next <= offset {
			t.Fatal("pagination stalled")
		}
		offset = next
	}
	if seen != len(rows) {
		t.Fatal("lost paged values")
	}
	var recovered string
	if err := json.Unmarshal([]byte(fragments.String()), &recovered); err != nil || recovered != large {
		t.Fatal("oversized row not losslessly recoverable")
	}
	small, details := githubCompact(map[string]any{"status": map[string]any{"reason": large}})
	if len(details["status.reason"]) < 2 || strings.Contains(small["status"].(map[string]any)["reason"].(string), "漢") {
		t.Fatal("oversized status reason was not paged")
	}
}

func TestGitHubMigrationDurableReceipt(t *testing.T) {
	root := t.TempDir()
	run := "worker-123"
	result := map[string]any{"paths": []string{"a.md", "b.md"}}
	if e := githubSaveReceipt(root, run, "prepare", "job", result, "blocked"); e != nil {
		t.Fatal(e)
	}
	var receipt map[string]any
	if e := githubReadJSON(filepath.Join(root, "receipts", run+".json"), &receipt); e != nil {
		t.Fatal(e)
	}
	if receipt["operation"] != "prepare" || receipt["error"] != "blocked" || len(receipt["result"].(map[string]any)["paths"].([]any)) != 2 {
		t.Fatalf("incomplete receipt: %+v", receipt)
	}
	if e := githubSaveReceipt(root, "worker-../../escape", "prepare", "", nil, ""); e == nil {
		t.Fatal("unsafe receipt identity admitted")
	}
}

func TestGitHubMigrationReceiptRetrievalDoesNotChangeActiveState(t *testing.T) {
	home := t.TempDir()
	root := githubHome(home)
	run := "worker-345"
	fullError := strings.Repeat("long error ", 20000)
	if e := githubSaveReceipt(root, run, "prepare", "", map[string]any{"paths": []string{"a", "b"}}, fullError); e != nil { t.Fatal(e) }
	if e := githubSaveReceipt(root, run, "publish", "", nil, ""); e == nil { t.Fatal("overwrote immutable receipt") }
	var s githubMigrationService
	s.run = "worker-789"
	v,e := s.action(home, githubCommand{Action:"receipts"})
	if e != nil || len(v.(map[string]any)["rows"].([]any)) != 1 { t.Fatalf("receipt inventory: %v %v",v,e) }
	v,e = s.action(home, githubCommand{Action:"receipt",Run:run})
	if e != nil || s.run != "worker-789" { t.Fatalf("receipt read changed current operation: %v",e) }
	fields := v.(map[string]any)["detail_fields"].(map[string]int)
	if fields["result.paths"] != 2 || fields["error"] == 0 { t.Fatalf("missing full receipt evidence: %v",fields) }
	if _,e := s.action(home, githubCommand{Action:"receipt",Run:"../private"}); e == nil { t.Fatal("unsafe receipt retrieval") }
	var reopened githubMigrationService
	v,e = reopened.action(home, githubCommand{Action:"receipt",Run:run,Field:"result.paths"})
	if e != nil || len(v.(map[string]any)["rows"].([]any)) != 2 { t.Fatalf("restart retrieval failed: %v %v",v,e) }
}
