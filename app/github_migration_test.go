package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)
func TestGitHubMigrationCommandGates(t *testing.T) {
	job:="0123456789abcdef0123456789abcdef"
	digest:="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	for _,c:=range []githubCommand{
		{Action:"arbitrary-shell"},{Action:"inspect",Job:"../../private"},
		{Action:"prepare",Source:"owner/a",Destination:"owner/b",Selections:[]string{"."}},
		{Action:"publish",Job:job,Approval:digest},
		{Action:"publish",Job:job,Authorized:true,Approval:"yes"},
		{Action:"finalize",Job:job,Authorized:true,Approval:digest},
		{Action:"resolve",Job:job,Authorized:true,Key:digest},
	} { if c.validate()==nil { t.Fatalf("unsafe command admitted: %+v",c) } }
	for _,c:=range []githubCommand{
		{Action:"status"},{Action:"inspect",Job:job},
		{Action:"prepare",Authorized:true,Source:"owner/a",Destination:"owner/b",Selections:[]string{"."}},
		{Action:"publish",Job:job,Authorized:true,Approval:digest},
		{Action:"finalize",Job:job,Authorized:true,Approval:digest,HistoryConfirmed:true},
	} { if e:=c.validate();e!=nil { t.Fatal(e) } }
}
func TestGitHubMigrationArchiveAndPages(t *testing.T) {
	home:=t.TempDir()
	if githubInstallArchive(home,[]byte("not the engine"))==nil { t.Fatal("accepted untrusted archive") }
	rows:=make([]any,251)
	p:=githubPage(rows,100)
	if p["total"]!=251 || p["next_offset"]!=200 || len(p["rows"].([]any))!=100 { t.Fatalf("bad page: %+v",p) }
	small,lists:=githubCompact(map[string]any{"preview":map[string]any{"approval":"exact","paths":map[string]any{"a":"b"}}})
	if small["preview"].(map[string]any)["approval"]!="exact" || len(lists["preview.paths"])!=1 { t.Fatal("lost approval or paths") }
	compact,fields:=githubCompact(map[string]any{"status":map[string]any{"phase":"BLOCKED","ambiguity":map[string]any{"path":"a","candidates":[]any{"b","c"}}}})
	if compact["status"].(map[string]any)["phase"]!="BLOCKED" || len(fields["status.ambiguity.candidates"])!=2 {t.Fatal("lost nested status or ambiguity choices")}
}
func TestGitHubMigrationEngineProbe(t *testing.T) {
	archive:=os.Getenv("MIGRATOR_ZIP")
	if archive=="" { archive=filepath.Join("..","packaging","github-migrator-v3.zip") }
	data,e:=os.ReadFile(archive);if e!=nil {t.Fatal(e)}
	home:=t.TempDir()
	if e=githubInstallArchive(home,data);e!=nil {t.Fatal(e)}
	if _,e=os.Stat(filepath.Join(githubHome(home),githubEngineName));e!=nil {t.Fatal(e)}
	var s githubMigrationService
	if _,e=s.action(home,githubCommand{Action:"probe"});e!=nil {t.Fatal(e)}
	deadline:=time.Now().Add(time.Minute)
	for time.Now().Before(deadline) {
		v,e:=s.action(home,githubCommand{Action:"status"});if e!=nil {t.Fatal(e)}
		m:=v.(map[string]any)
		if !m["active"].(bool) {
			if m["error"]!="" || m["result"].(map[string]any)["engine_version"]!="3.0" {t.Fatalf("probe failed: %+v",m)}
			s.close();if _,e=s.action(home,githubCommand{Action:"probe"});e==nil {t.Fatal("started worker after close")}
			return
		}
		time.Sleep(50*time.Millisecond)
	}
	t.Fatal("probe did not finish")
}

func TestGitHubMigrationBridgeDispatch(t *testing.T) {
 a:=&application{home:t.TempDir()}
 v,e:=a.bridgeAction(bridgeCommand{Action:"github_migration",GitHub:&githubCommand{Action:"status"}})
 if e!=nil {t.Fatal(e)}
 if v==nil {t.Fatal("missing migration status")}
 if _,e=a.bridgeAction(bridgeCommand{Action:"github_migration"});e==nil {t.Fatal("missing nested command admitted")}
}
