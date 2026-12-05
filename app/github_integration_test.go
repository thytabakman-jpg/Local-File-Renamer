package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Exact production Go adapter and Python worker, with disposable local Git
// endpoints substituted by test-only transport shims. No real GitHub requests.
func TestGitHubMigrationLoopbackLifecycle(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("local transport fixture uses POSIX executable shims")
	}
	archive := os.Getenv("MIGRATOR_ZIP")
	if archive == "" {
		archive = filepath.Join("..", "packaging", "github-migrator-v3.2.zip")
	}
	data, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err = os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "source")
	dest := filepath.Join(root, "dest")
	run := func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command(realGit, args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Fixture Author", "GIT_AUTHOR_EMAIL=fixture@example.invalid", "GIT_COMMITTER_NAME=Fixture Author", "GIT_COMMITTER_EMAIL=fixture@example.invalid")
		out, e := c.CombinedOutput()
		if e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
		return strings.TrimSpace(string(out))
	}
	for _, p := range []string{source, dest} {
		if err = os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
		run(p, "init", "-b", "main")
		run(p, "config", "receive.denyCurrentBranch", "ignore")
	}
	write := func(dir, path, body string) {
		t.Helper()
		p := filepath.Join(dir, path)
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(source, "old/note.md", "first\n")
	write(source, "old/deleted.md", "historical\n")
	run(source, "add", ".")
	run(source, "commit", "-m", "create")
	run(source, "rm", "old/deleted.md")
	run(source, "commit", "-m", "retire historical member")
	run(source, "mv", "old", "selected")
	run(source, "commit", "-m", "rename directory")
	write(source, "selected/note.md", "second\n")
	run(source, "add", ".")
	run(source, "commit", "-m", "revise")
	write(dest, "README.md", "existing destination\n")
	run(dest, "add", ".")
	run(dest, "commit", "-m", "destination initial")
	oldSource := run(source, "rev-parse", "HEAD")
	oldDest := run(dest, "rev-parse", "HEAD")
	// The production worker validates HTTPS owner/repo inputs; these shims
	// translate exactly two fixture endpoints, never real account URLs.
	shim := fmt.Sprintf(`#!/bin/bash
args=("$@")
changed=0
for i in "${!args[@]}"; do
  case "${args[i]}" in
    https://github.com/fixture/source.git) args[i]=%q; changed=1;;
    https://github.com/fixture/destination.git) args[i]=%q; changed=1;;
  esac
done
if ((changed)); then
  i=0
  while [[ "${args[i]}" == -c ]]; do ((i+=2)); done
  args=("${args[@]:0:i}" -c protocol.file.allow=always "${args[@]:i}")
fi
exec %q "${args[@]}"
`, source, dest, realGit)
	ghshim := fmt.Sprintf(`#!%s
import json,sys
if sys.argv[1:3]==['auth','status']: sys.exit(0)
if sys.argv[1:3]==['repo','view']:
    name=sys.argv[3].removeprefix('https://github.com/')
    if name not in ('fixture/source','fixture/destination'): sys.exit(3)
    print(json.dumps({'visibility':'PRIVATE','nameWithOwner':name}));sys.exit(0)
sys.exit(3)
`, python)
	if e := os.WriteFile(filepath.Join(bin, "git"), []byte(shim), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(bin, "gh"), []byte(ghshim), 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	a := &application{home: filepath.Join(root, "app-home")}
	auth := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("X-Fixture-Auth") != "yes" {
			http.Error(w, "denied", 403)
			return false
		}
		return true
	}
	mux := http.NewServeMux()
	a.registerGitHubRoutes(mux, auth)
	server := httptest.NewServer(mux)
	defer server.Close()
	call := func(endpoint string, body []byte, allowed bool) (int, map[string]any, string) {
		t.Helper()
		req, e := http.NewRequest("POST", server.URL+endpoint, bytes.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		if allowed {
			req.Header.Set("X-Fixture-Auth", "yes")
		}
		resp, e := server.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, e := io.ReadAll(resp.Body)
		if e != nil {
			t.Fatal(e)
		}
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return resp.StatusCode, m, string(b)
	}
	api := func(c githubCommand) map[string]any {
		t.Helper()
		b, _ := json.Marshal(c)
		code, m, raw := call("/api/github-migration", b, true)
		if code != 200 {
			t.Fatalf("action %s: %d %s", c.Action, code, raw)
		}
		return m
	}
	wait := func() map[string]any {
		t.Helper()
		until := time.Now().Add(90 * time.Second)
		for time.Now().Before(until) {
			m := api(githubCommand{Action: "status"})
			if !m["active"].(bool) {
				return m
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("operation timed out")
		return nil
	}
	must := func(m map[string]any) map[string]any {
		t.Helper()
		if m["error"] != "" {
			t.Fatalf("worker failed: %+v", m)
		}
		return m["result"].(map[string]any)
	}
	if code, _, _ := call("/api/github-engine", data, false); code != 403 {
		t.Fatalf("unauthenticated import: %d", code)
	}
	if code, _, _ := call("/api/github-engine", []byte("untrusted"), true); code != 409 {
		t.Fatalf("invalid archive: %d", code)
	}
	if code, _, raw := call("/api/github-engine", data, true); code != 200 {
		t.Fatalf("import: %d %s", code, raw)
	}
	api(githubCommand{Action: "probe"})
	if p := must(wait()); p["github_authenticated"] != true {
		t.Fatalf("probe: %+v", p)
	}
	api(githubCommand{Action: "browse", Source: "fixture/source", SourceBase: "selected"})
	b := wait()
	must(b)
	if p := api(githubCommand{Action: "details", Run: b["run"].(string), Field: "files"}); p["total"].(float64) != 1 {
		t.Fatalf("browse: %+v", p)
	}
	api(githubCommand{Action: "prepare", Authorized: true, Source: "fixture/source", Destination: "fixture/destination", Selections: []string{"selected"}, Disposition: "retain", AllowIndex: true})
	// Initial request has returned; the app owns the subprocess and another
	// client can pause/inspect it without retaining the originating connection.
	api(githubCommand{Action: "pause"})
	paused := wait()
	job := paused["job"].(string)
	if paused["result"].(map[string]any)["status"].(map[string]any)["phase"] != "PAUSED" {
		t.Fatalf("pause did not persist: %+v", paused)
	}
	api(githubCommand{Action: "resume", Job: job, Authorized: true})
	ready := wait()
	preview := must(ready)["preview"].(map[string]any)
	if preview["selected_files"].(float64) != 1 || preview["historical_only_files_count"].(float64) != 1 {
		t.Fatalf("missing selected or historical member: %+v", preview)
	}
	token := preview["approval"].(string)
	if run(source, "rev-parse", "HEAD") != oldSource || run(dest, "rev-parse", "HEAD") != oldDest {
		t.Fatal("preparation wrote a remote")
	}
	unauth, _ := json.Marshal(githubCommand{Action: "publish", Job: job, Approval: token})
	if code, _, _ := call("/api/github-migration", unauth, true); code != 409 {
		t.Fatalf("unapproved publish admitted: %d", code)
	}
	api(githubCommand{Action: "publish", Job: job, Approval: strings.Repeat("0", 64), Authorized: true})
	bad := wait()
	if bad["error"] == "" {
		t.Fatal("wrong digest accepted")
	}
	if run(dest, "rev-parse", "HEAD") != oldDest {
		t.Fatal("wrong approval wrote destination")
	}
	// Direct dispatcher is the same entry point called by the existing MCP bridge.
	if _, e := a.githubAction(githubCommand{Action: "publish", Job: job, Approval: token, Authorized: true}); e != nil {
		t.Fatal(e)
	}
	pub := wait()
	must(pub)
	if run(dest, "show", "HEAD:selected/note.md") != "second" {
		t.Fatal("wrong migrated file contents")
	}
	if run(dest, "show", "HEAD:README.md") != "existing destination" {
		t.Fatal("destination content changed")
	}
	if run(source, "rev-parse", "HEAD") != oldSource {
		t.Fatal("copy modified source")
	}
	run(dest, "merge-base", "--is-ancestor", oldDest, "HEAD")
	foundHistory := false
	for _, commit := range strings.Fields(run(dest, "rev-list", "HEAD")) {
		c := exec.Command(realGit, "show", commit+":selected/deleted.md")
		c.Dir = dest
		if out, e := c.Output(); e == nil && string(out) == "historical\n" {
			foundHistory = true
			break
		}
	}
	if !foundHistory {
		t.Fatal("historical-only member lost from reachable objects")
	}
	if run(dest, "ls-tree", "-r", "--name-only", "HEAD", "selected/deleted.md") != "" {
		t.Fatal("historical-only member restored as current")
	}
	noConfirm, _ := json.Marshal(githubCommand{Action: "finalize", Job: job, Approval: token, Authorized: true})
	if code, _, _ := call("/api/github-migration", noConfirm, true); code != 409 {
		t.Fatalf("unconfirmed finalization admitted: %d", code)
	}
	api(githubCommand{Action: "finalize", Job: job, Approval: token, Authorized: true, HistoryConfirmed: true})
	final := must(wait())
	if final["phase"] != "COMPLETE_COPY" {
		t.Fatalf("final: %+v", final)
	}
	if run(source, "rev-parse", "HEAD") != oldSource {
		t.Fatal("retain changed source")
	}
	api(githubCommand{Action: "publish", Job: job, Approval: token, Authorized: true})
	replayed := must(wait())
	if replayed["phase"] != "COMPLETE_COPY" || replayed["status"].(map[string]any)["history_access_confirmed_by_user"] != true {
		t.Fatalf("publication replay regressed completed history confirmation: %+v", replayed)
	}

	// A new service can discover and inspect the same durable job after restart.
	var restarted githubMigrationService
	listing, e := restarted.action(a.home, githubCommand{Action: "jobs"})
	if e != nil || listing.(map[string]any)["total"] != 1 {
		t.Fatalf("saved jobs: %+v %v", listing, e)
	}
	if _, e = restarted.action(a.home, githubCommand{Action: "inspect", Job: job}); e != nil {
		t.Fatal(e)
	}
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); {
		v, e := restarted.action(a.home, githubCommand{Action: "status"})
		if e != nil {
			t.Fatal(e)
		}
		m := v.(map[string]any)
		if !m["active"].(bool) {
			r := must(m)
			if r["status"].(map[string]any)["phase"] != "COMPLETE_COPY" {
				t.Fatalf("restart: %+v", r)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("restarted inspection timed out")
}
