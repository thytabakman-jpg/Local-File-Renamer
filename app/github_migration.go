package main

// GitHub migration owns its worker lifecycle, not the migration rules.
// The engine is the exact qualified v3 archive. No user-supplied command is executed.
import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
)

const githubEngineName = "github-migrator-v3.zip"
const githubEngineSHA = "121198f92f20fb2a801f8882e6922977f05c9f552c8a9a5a704cf15018c3ba4f"
const githubEngineSize = 54635
//go:embed github_worker.py
var githubWorker string
var githubJobID = regexp.MustCompile("^[0-9a-f]{32}$")
var githubDigest = regexp.MustCompile("^[0-9a-f]{64}$")

type githubCommand struct {
	Action string `json:"action"`
	Job string `json:"job,omitempty"`
	Source string `json:"source,omitempty"`
	Destination string `json:"destination,omitempty"`
	SourceBranch string `json:"source_branch,omitempty"`
	DestinationBranch string `json:"destination_branch,omitempty"`
	SourceBase string `json:"source_base,omitempty"`
	DestinationBase string `json:"destination_base,omitempty"`
	Selections []string `json:"selections,omitempty"`
	Disposition string `json:"disposition,omitempty"`
	AllowIndex bool `json:"allow_history_index,omitempty"`
	Authorized bool `json:"authorized,omitempty"`
	Approval string `json:"approval,omitempty"`
	HistoryConfirmed bool `json:"history_confirmed,omitempty"`
	Key string `json:"key,omitempty"`
	Choice string `json:"choice,omitempty"`
	Field string `json:"field,omitempty"`
	Run string `json:"run,omitempty"`
	Offset int `json:"offset,omitempty"`
}

func (c githubCommand) validate() error {
	switch c.Action {
	case "status", "jobs", "details", "pause", "probe":
		return nil
	case "browse":
		if strings.TrimSpace(c.Source)=="" { return errors.New("Enter a GitHub source repository") }
	case "prepare":
		if !c.Authorized || strings.TrimSpace(c.Source)=="" || strings.TrimSpace(c.Destination)=="" || len(c.Selections)==0 { return errors.New("Prepare requires an explicit source, destination, selection and authorization") }
		if c.Disposition!="" && c.Disposition!="retain" && c.Disposition!="delete" && c.Disposition!="redirect" { return errors.New("Invalid source disposition") }
	case "inspect", "resume", "resolve", "publish", "finalize":
		if !githubJobID.MatchString(c.Job) { return errors.New("Select a saved GitHub migration job ID") }
		if c.Action!="inspect" && !c.Authorized { return errors.New("Obtain explicit authorization for this job first") }
		if (c.Action=="publish" || c.Action=="finalize") && !githubDigest.MatchString(c.Approval) { return errors.New("Supply the exact reviewed plan approval digest") }
		if c.Action=="finalize" && !c.HistoryConfirmed { return errors.New("Source disposition requires separate confirmation of GitHub history access") }
		if c.Action=="resolve" && (!githubDigest.MatchString(c.Key) || c.Choice=="") { return errors.New("Supply the exact current exception key and known historical choice") }
	default: return errors.New("Unknown GitHub migration action")
	}
	return nil
}

func githubHome(home string) string { return filepath.Join(home,"github-migrations") }

func githubArchive(data []byte) bool {
	h:=sha256.Sum256(data)
	return len(data)==githubEngineSize && hex.EncodeToString(h[:])==githubEngineSHA
}

func githubReadArchive(home string) ([]byte,error) {
	exe,_:=os.Executable()
	// The installer may include the archive; the authenticated local UI can also
	// import the exact same release once into the user's application data.
	for _,p:=range []string{filepath.Join(filepath.Dir(exe),githubEngineName),filepath.Join(githubHome(home),githubEngineName)} {
		f,e:=os.Open(p); if e!=nil { continue }
		data,e:=io.ReadAll(io.LimitReader(f,githubEngineSize+1)); f.Close()
		if e==nil && githubArchive(data) { return data,nil }
	}
	return nil,errors.New("Import the exact GitHub Migrator v3 ZIP in the GitHub tab; its SHA-256 is verified locally")
}

func githubInstallArchive(home string,data []byte) error {
	if !githubArchive(data) { return errors.New("Archive does not match the qualified GitHub Migrator v3 release") }
	root:=githubHome(home)
	if e:=os.MkdirAll(root,0700); e!=nil { return e }
	target:=filepath.Join(root,githubEngineName)
	if d,e:=os.ReadFile(target); e==nil && githubArchive(d) { return nil }
	f,e:=os.CreateTemp(root,"engine-import-"); if e!=nil { return e }
	defer os.Remove(f.Name())
	_,e=f.Write(data); e=errors.Join(e,f.Sync(),f.Close()); if e!=nil { return e }
	return os.Rename(f.Name(),target)
}

func githubPython() (string,[]string,error) {
	names:=[]string{"python3","python"}
	if runtime.GOOS=="windows" { names=[]string{"py.exe","python.exe"} }
	for _,name:=range names {
		p,e:=exec.LookPath(name)
		if e!=nil || !filepath.IsAbs(p) { continue }
		if name=="py.exe" { return p,[]string{"-3"},nil }
		return p,nil,nil
	}
	return "",nil,errors.New("Install Python 3.10 or newer; reopen File Sorter after updating PATH")
}

type githubProgress struct {
	Job string `json:"job"`
	Message string `json:"message"`
}
type githubWorkerReceipt struct {
	Result map[string]any `json:"result"`
	Error string `json:"error"`
	Job string `json:"job"`
}
type githubMigrationService struct {
	mu sync.Mutex
	closing bool
	done chan struct{}
	run,dir,operation,job,message,lastError string
	result map[string]any
}

func githubReadJSON(path string,dst any) error {
	b,e:=os.ReadFile(path); if e!=nil { return e }; return json.Unmarshal(b,dst)
}

func (s *githubMigrationService) progressLocked() {
	if s.dir=="" { return }
	var p githubProgress
	if githubReadJSON(filepath.Join(s.dir,"progress.json"),&p)==nil {
		if githubJobID.MatchString(p.Job) { s.job=p.Job }
		s.message=p.Message
	}
}

func githubPage(rows []any,offset int) map[string]any {
	if offset<0 { offset=0 }; if offset>len(rows) { offset=len(rows) }
	end:=offset+100; if end>len(rows) { end=len(rows) }
	next:=0; if end<len(rows) { next=end }
	return map[string]any{"total":len(rows),"offset":offset,"next_offset":next,"rows":rows[offset:end]}
}

// The detailed lists stay local and are paged only for presentation. No
// history, source-file or commit limits are imposed by this interface.
func githubDetailRows(v any) []any {
	switch x:=v.(type) {
	case []any: return x
	case map[string]any:
		keys:=make([]string,0,len(x)); for k:=range x { keys=append(keys,k) }; sort.Strings(keys)
		out:=make([]any,0,len(keys)); for _,k:=range keys { out=append(out,map[string]any{"key":k,"value":x[k]}) }; return out
	}
	return nil
}
func githubCompact(result map[string]any) (map[string]any,map[string][]any) {
	out:=map[string]any{}; details:=map[string][]any{}
	for k,v:=range result {
		if k=="preview" {
			if m,ok:=v.(map[string]any); ok {
				small,lists:=githubCompact(m); out[k]=small
				for key,rows:=range lists { details["preview."+key]=rows }
				continue
			}
		}
		// Keep status/ambiguity and small evidence available as structured data;
		// page all other maps and lists, including selected paths.
		if k=="status" || k=="evidence" { out[k]=v; continue }
		if rows:=githubDetailRows(v); rows!=nil { details[k]=rows; out[k+"_count"]=len(rows) } else { out[k]=v }
	}
	return out,details
}
func (s *githubMigrationService) statusLocked(home string) map[string]any {
	s.progressLocked()
	_,engineErr:=githubReadArchive(home); _,_,pyErr:=githubPython()
	_,gitErr:=exec.LookPath("git"); _,ghErr:=exec.LookPath("gh")
	small,details:=githubCompact(s.result)
	counts:=map[string]int{}; for k,v:=range details { counts[k]=len(v) }
	return map[string]any{"engine_ready":engineErr==nil,"python_found":pyErr==nil,"git_found":gitErr==nil,"gh_found":ghErr==nil,"active":s.done!=nil,"closing":s.closing,"run":s.run,"operation":s.operation,"job":s.job,"progress":s.message,"error":s.lastError,"result":small,"detail_fields":counts}
}

func (s *githubMigrationService) action(home string,c githubCommand) (any,error) {
	if e:=c.validate(); e!=nil { return nil,e }
	s.mu.Lock(); defer s.mu.Unlock()
	switch c.Action {
	case "status": return s.statusLocked(home),nil
	case "jobs":
		entries,e:=os.ReadDir(filepath.Join(githubHome(home),"jobs"))
		if errors.Is(e,os.ErrNotExist) { return githubPage([]any{},c.Offset),nil }; if e!=nil { return nil,e }
		rows:=[]any{}; for _,d:=range entries { if d.IsDir() && githubJobID.MatchString(d.Name()) { rows=append(rows,d.Name()) } }
		return githubPage(rows,c.Offset),nil
	case "details":
		if c.Run=="" || c.Run!=s.run || s.done!=nil { return nil,errors.New("The migration result changed or is still running; refresh status") }
		_,lists:=githubCompact(s.result); rows,ok:=lists[c.Field]; if !ok { return nil,errors.New("No such detail field in the current result") }
		return githubPage(rows,c.Offset),nil
	case "pause":
		if e:=s.pauseLocked(); e!=nil { return nil,e }; return s.statusLocked(home),nil
	}
	if s.closing { return nil,errors.New("Application is closing") }
	if s.done!=nil { return nil,errors.New("A GitHub migration operation is already running; check status") }
	data,e:=githubReadArchive(home); if e!=nil { return nil,e }
	python,args,e:=githubPython(); if e!=nil { return nil,e }
	root:=githubHome(home)
	if e=os.MkdirAll(filepath.Join(root,"jobs"),0700); e!=nil { return nil,e }
	dir,e:=os.MkdirTemp(root,"worker-"); if e!=nil { return nil,e }
	archive:=filepath.Join(dir,githubEngineName)
	if e=os.WriteFile(archive,data,0600); e!=nil { os.RemoveAll(dir); return nil,e }
	input,e:=json.Marshal(map[string]any{"command":c,"archive":archive,"workspace":dir,"jobs":filepath.Join(root,"jobs")})
	if e!=nil { os.RemoveAll(dir); return nil,e }
	cmd:=exec.Command(python,append(args,"-I","-B","-u","-c",githubWorker)...)
	cmd.Dir=dir; cmd.Stdin=bytes.NewReader(input); cmd.Stdout=io.Discard; cmd.Stderr=io.Discard
	if e=cmd.Start(); e!=nil { os.RemoveAll(dir); return nil,e }
	s.done=make(chan struct{}); s.dir=dir; s.run=filepath.Base(dir); s.operation=c.Action; s.job=c.Job
	s.message="Starting GitHub migration worker"; s.lastError=""; s.result=nil
	go s.finish(cmd,dir)
	return s.statusLocked(home),nil
}
func (s *githubMigrationService) finish(cmd *exec.Cmd,dir string) {
	err:=cmd.Wait()
	s.mu.Lock(); defer s.mu.Unlock()
	s.progressLocked()
	var receipt githubWorkerReceipt
	if e:=githubReadJSON(filepath.Join(dir,"result.json"),&receipt); e!=nil {
		s.lastError=fmt.Sprintf("Worker stopped without a readable receipt (%v). Inspect saved jobs and reconcile remote state before retrying.",err)
	} else {
		if githubJobID.MatchString(receipt.Job) { s.job=receipt.Job }
		s.result=receipt.Result; s.lastError=receipt.Error
		if err!=nil && s.lastError=="" { s.lastError="Worker exited unsuccessfully; inspect the saved job before retrying" }
	}
	s.dir=""; os.RemoveAll(dir); close(s.done); s.done=nil
}
func (s *githubMigrationService) pauseLocked() error {
	if s.done==nil || (s.operation!="prepare" && s.operation!="resume" && s.operation!="resolve") {
		return errors.New("Only active preparation can pause; publication must reconcile to a durable result")
	}
	return os.WriteFile(filepath.Join(s.dir,"pause"),[]byte("pause"),0600)
}
func (s *githubMigrationService) close() <-chan struct{} {
	s.mu.Lock(); defer s.mu.Unlock(); s.closing=true
	if s.done!=nil { _=s.pauseLocked() }
	return s.done
}
