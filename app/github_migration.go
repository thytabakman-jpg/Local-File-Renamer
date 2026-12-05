package main

// GitHub migration owns its worker lifecycle, not the migration rules.
// The engine is the exact qualified v3 archive. No user-supplied command is executed.
import (
	"bytes"
	"context"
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
	"time"
	"unicode/utf8"
)

const githubEngineName = "github-migrator-v3.2.zip"
const githubEngineSHA = "5946742ac1179b79f61bf2f82fe700d5c9d5788b1a2322ac3699b9c4dfb51f62"
const githubEngineSize = 186709

//go:embed github_worker.py
var githubWorker string

//go:embed github_link_audit.py
var githubLinkAudit string
var githubJobID = regexp.MustCompile("^[0-9a-f]{32}$")
var githubReceiptID = regexp.MustCompile("^worker-[0-9]+$")
var githubDigest = regexp.MustCompile("^[0-9a-f]{64}$")

type githubCommand struct {
	Action            string   `json:"action"`
	Job               string   `json:"job,omitempty"`
	Source            string   `json:"source,omitempty"`
	Destination       string   `json:"destination,omitempty"`
	SourceBranch      string   `json:"source_branch,omitempty"`
	DestinationBranch string   `json:"destination_branch,omitempty"`
	SourceBase        string   `json:"source_base,omitempty"`
	DestinationBase   string   `json:"destination_base,omitempty"`
	Selections        []string `json:"selections,omitempty"`
	Disposition       string   `json:"disposition,omitempty"`
	AllowIndex        bool     `json:"allow_history_index,omitempty"`
	HistoryMode       string   `json:"history_mode,omitempty"`
	ExpectedCount     int      `json:"expected_count,omitempty"`
	OmitReadmeHistory *bool    `json:"omit_readme_history,omitempty"`
	Authorized        bool     `json:"authorized,omitempty"`
	Approval          string   `json:"approval,omitempty"`
	HistoryConfirmed  bool     `json:"history_confirmed,omitempty"`
	Key               string   `json:"key,omitempty"`
	Choice            string   `json:"choice,omitempty"`
	Field             string   `json:"field,omitempty"`
	Run               string   `json:"run,omitempty"`
	Offset            int      `json:"offset,omitempty"`
}

func (c githubCommand) validate() error {
	switch c.Action {
	case "status", "jobs", "details", "pause", "probe", "receipts":
		return nil
	case "receipt":
		if !githubReceiptID.MatchString(c.Run) {
			return errors.New("Select a valid receipt run identity")
		}
	case "browse":
		if strings.TrimSpace(c.Source) == "" {
			return errors.New("Enter a GitHub source repository")
		}
	case "prepare":
		if !c.Authorized || strings.TrimSpace(c.Source) == "" || strings.TrimSpace(c.Destination) == "" || len(c.Selections) == 0 {
			return errors.New("Prepare requires an explicit source, destination, selection and authorization")
		}
		if c.HistoryMode != "" && c.HistoryMode != "native" && c.HistoryMode != "archive" && c.HistoryMode != "contents" || c.ExpectedCount < 0 {
			return errors.New("Invalid history preservation mode or expected file count")
		}
		if c.Disposition != "" && c.Disposition != "retain" && c.Disposition != "delete" && c.Disposition != "redirect" {
			return errors.New("Invalid source disposition")
		}
	case "inspect", "resume", "resolve", "publish", "finalize":
		if !githubJobID.MatchString(c.Job) {
			return errors.New("Select a saved GitHub migration job ID")
		}
		if c.Action != "inspect" && !c.Authorized {
			return errors.New("Obtain explicit authorization for this job first")
		}
		if (c.Action == "publish" || c.Action == "finalize") && !githubDigest.MatchString(c.Approval) {
			return errors.New("Supply the exact reviewed plan approval digest")
		}
		if c.Action == "finalize" && !c.HistoryConfirmed {
			return errors.New("Source disposition requires separate confirmation of GitHub history access")
		}
		if c.Action == "resolve" && (!githubDigest.MatchString(c.Key) || c.Choice == "") {
			return errors.New("Supply the exact current exception key and known historical choice")
		}
	default:
		return errors.New("Unknown GitHub migration action")
	}
	return nil
}

func githubHome(home string) string { return filepath.Join(home, "github-migrations") }

func githubArchive(data []byte) bool {
	h := sha256.Sum256(data)
	return len(data) == githubEngineSize && hex.EncodeToString(h[:]) == githubEngineSHA
}

func githubReadArchive(home string) ([]byte, error) {
	exe, _ := os.Executable()
	// The installer may include the archive; the authenticated local UI can also
	// import the exact same release once into the user's application data.
	for _, p := range []string{filepath.Join(filepath.Dir(exe), githubEngineName), filepath.Join(githubHome(home), githubEngineName)} {
		f, e := os.Open(p)
		if e != nil {
			continue
		}
		data, e := io.ReadAll(io.LimitReader(f, githubEngineSize+1))
		f.Close()
		if e == nil && githubArchive(data) {
			return data, nil
		}
	}
	return nil, errors.New("Import the exact GitHub Migrator v3.2 ZIP in the GitHub tab; its SHA-256 is verified locally")
}

func githubInstallArchive(home string, data []byte) error {
	if !githubArchive(data) {
		return errors.New("Archive does not match the qualified GitHub Migrator v3.2 release")
	}
	root := githubHome(home)
	if e := os.MkdirAll(root, 0700); e != nil {
		return e
	}
	target := filepath.Join(root, githubEngineName)
	if d, e := os.ReadFile(target); e == nil && githubArchive(d) {
		return nil
	}
	f, e := os.CreateTemp(root, "engine-import-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	e = errors.Join(e, f.Sync(), f.Close())
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), target)
}

func githubPythonCandidates() []struct { path string; args []string } {
	names := []string{"python3", "python"}
	if runtime.GOOS == "windows" {
		names = []string{"py.exe", "python.exe"}
	}
	candidates := []struct { path string; args []string }{}
	for _, name := range names {
		p, e := exec.LookPath(name)
		if e != nil || !filepath.IsAbs(p) {
			continue
		}
		// Windows Store execution aliases are not installed Python runtimes.
		if runtime.GOOS == "windows" && strings.Contains(strings.ToLower(filepath.ToSlash(p)), "/microsoft/windowsapps/") {
			continue
		}
		var args []string
		if name == "py.exe" { args = []string{"-3"} }
		candidates = append(candidates, struct { path string; args []string }{p,args})
	}
	return candidates
}

func githubPython() (string, []string, error) {
	for _, candidate := range githubPythonCandidates() {
		ctx,cancel := context.WithTimeout(context.Background(), 8*time.Second)
		args := append(append([]string{},candidate.args...), "-I", "-B", "-c", "import sys; print('FileSorterPythonOK' if sys.version_info >= (3, 10) else 'unsupported')")
		out,e := exec.CommandContext(ctx,candidate.path,args...).Output()
		cancel()
		if e==nil && strings.TrimSpace(string(out))=="FileSorterPythonOK" { return candidate.path,candidate.args,nil }
	}
	return "", nil, errors.New("No executable Python 3.10+ runtime passed the probe. Install official Python or repair its launcher; reopen File Sorter.")
}

type githubProgress struct {
	Job     string `json:"job"`
	Message string `json:"message"`
}
type githubWorkerReceipt struct {
	Result map[string]any `json:"result"`
	Error  string         `json:"error"`
	Job    string         `json:"job"`
}
type githubMigrationService struct {
	mu                                           sync.Mutex
	closing                                      bool
	done                                         chan struct{}
	run, dir, operation, job, message, lastError string
	result                                       map[string]any
	details                                      map[string][]any
}

func githubReadJSON(path string, dst any) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, dst)
}

func (s *githubMigrationService) progressLocked() {
	if s.dir == "" {
		return
	}
	var p githubProgress
	if githubReadJSON(filepath.Join(s.dir, "progress.json"), &p) == nil {
		if githubJobID.MatchString(p.Job) {
			s.job = p.Job
		}
		s.message = p.Message
	}
}

// Pages are bounded by bytes as well as row count to fit the existing MCP bridge.
// Oversized individual values are represented as lossless JSON fragments, not dropped.
const githubPageBudget = 256 << 10
const githubFragmentBytes = 16 << 10

func githubPage(rows []any, offset int) map[string]any {
	if offset < 0 {
		offset = 0
	}
	if offset > len(rows) {
		offset = len(rows)
	}
	end, used := offset, 0
	for end < len(rows) && end-offset < 100 {
		data, _ := json.Marshal(rows[end])
		if used+len(data)+1 > githubPageBudget && end > offset {
			break
		}
		used += len(data) + 1
		end++
	}
	next := 0
	if end < len(rows) {
		next = end
	}
	return map[string]any{"total": len(rows), "offset": offset, "next_offset": next, "rows": rows[offset:end]}
}

func githubFragments(rows []any) []any {
	out := make([]any, 0, len(rows))
	for i, row := range rows {
		data, _ := json.Marshal(row)
		if len(data) <= githubPageBudget/2 {
			out = append(out, row)
			continue
		}
		parts := [][]byte{}
		for len(data) > 0 {
			n := min(len(data), githubFragmentBytes)
			for n < len(data) && !utf8.RuneStart(data[n]) {
				n--
			}
			parts = append(parts, data[:n])
			data = data[n:]
		}
		for n, p := range parts {
			out = append(out, map[string]any{"row_index": i, "part": n + 1, "parts": len(parts), "json_fragment": string(p)})
		}
	}
	return out
}

// The detailed lists stay local and are paged only for presentation. No
// history, source-file or commit limits are imposed by this interface.
func githubDetailRows(v any) []any {
	switch x := v.(type) {
	case []any:
		return githubFragments(x)
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]any, 0, len(keys))
		for _, k := range keys {
			out = append(out, map[string]any{"key": k, "value": x[k]})
		}
		return githubFragments(out)
	}
	return nil
}
func githubCompact(result map[string]any) (map[string]any, map[string][]any) {
	out := map[string]any{}
	details := map[string][]any{}
	for k, v := range result {
		if k == "result" || k == "preview" || k == "status" || k == "evidence" || k == "ambiguity" || k == "link_audit" {
			if m, ok := v.(map[string]any); ok {
				small, lists := githubCompact(m)
				out[k] = small
				for key, rows := range lists {
					details[k+"."+key] = rows
				}
				continue
			}
		}
		// Page large lists and maps, including ambiguity candidates and verification evidence.
		if rows := githubDetailRows(v); rows != nil {
			details[k] = rows
			out[k+"_count"] = len(rows)
		} else if value, ok := v.(string); ok && len(value) > githubFragmentBytes {
			details[k] = githubFragments([]any{value})
			out[k] = "Full value available in Result details: " + k
		} else {
			out[k] = v
		}
	}
	return out, details
}
func (s *githubMigrationService) statusLocked(home string) map[string]any {
	s.progressLocked()
	_, engineErr := githubReadArchive(home)
	pythonFound := len(githubPythonCandidates()) > 0
	_, gitErr := exec.LookPath("git")
	_, ghErr := exec.LookPath("gh")
	counts := map[string]int{}
	for k, v := range s.details {
		counts[k] = len(v)
	}
	return map[string]any{"engine_ready": engineErr == nil, "python_found": pythonFound, "git_found": gitErr == nil, "gh_found": ghErr == nil, "active": s.done != nil, "closing": s.closing, "run": s.run, "operation": s.operation, "job": s.job, "progress": s.message, "error": s.lastError, "result": s.result, "detail_fields": counts}
}

func (s *githubMigrationService) action(home string, c githubCommand) (any, error) {
	if e := c.validate(); e != nil {
		return nil, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch c.Action {
	case "status":
		return s.statusLocked(home), nil
	case "jobs":
		entries, e := os.ReadDir(filepath.Join(githubHome(home), "jobs"))
		if errors.Is(e, os.ErrNotExist) {
			return githubPage([]any{}, c.Offset), nil
		}
		if e != nil {
			return nil, e
		}
		rows := []any{}
		for _, d := range entries {
			if d.IsDir() && githubJobID.MatchString(d.Name()) {
				rows = append(rows, d.Name())
			}
		}
		return githubPage(rows, c.Offset), nil
	case "receipts":
		entries, e := os.ReadDir(filepath.Join(githubHome(home), "receipts"))
		if errors.Is(e, os.ErrNotExist) {
			return githubPage([]any{}, c.Offset), nil
		}
		if e != nil {
			return nil, e
		}
		type savedReceipt struct { id string; modified int64 }
		records := []savedReceipt{}
		for _, entry := range entries {
			id := strings.TrimSuffix(entry.Name(), ".json")
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !githubReceiptID.MatchString(id) || entry.Name() != id+".json" {
				continue
			}
			if info, err := entry.Info(); err == nil && info.Mode().IsRegular() {
				records = append(records, savedReceipt{id, info.ModTime().UnixNano()})
			}
		}
		sort.Slice(records, func(i, j int) bool {
			if records[i].modified != records[j].modified { return records[i].modified > records[j].modified }
			return records[i].id < records[j].id
		})
		rows := make([]any, 0, len(records))
		for _, record := range records { rows = append(rows, record.id) }
		return githubPage(rows, c.Offset), nil
	case "receipt":
		receipt, e := githubLoadReceipt(githubHome(home), c.Run)
		if e != nil { return nil, e }
		small, details := githubCompact(receipt)
		if c.Field != "" {
			rows, ok := details[c.Field]
			if !ok { return nil, errors.New("No such saved receipt detail field") }
			return githubPage(rows, c.Offset), nil
		}
		counts := map[string]int{}
		for k, rows := range details { counts[k] = len(rows) }
		return map[string]any{"receipt": small, "detail_fields": counts}, nil
	case "details":
		if c.Run == "" || c.Run != s.run || s.done != nil {
			return nil, errors.New("The migration result changed or is still running; refresh status")
		}
		rows, ok := s.details[c.Field]
		if !ok {
			return nil, errors.New("No such detail field in the current result")
		}
		return githubPage(rows, c.Offset), nil
	case "pause":
		if e := s.pauseLocked(); e != nil {
			return nil, e
		}
		return s.statusLocked(home), nil
	}
	if s.closing {
		return nil, errors.New("Application is closing")
	}
	if s.done != nil {
		return nil, errors.New("A GitHub migration operation is already running; check status")
	}
	data, e := githubReadArchive(home)
	if e != nil {
		return nil, e
	}
	python, args, e := githubPython()
	if e != nil {
		return nil, e
	}
	root := githubHome(home)
	if e = os.MkdirAll(filepath.Join(root, "jobs"), 0700); e != nil {
		return nil, e
	}
	dir, e := os.MkdirTemp(root, "worker-")
	if e != nil {
		return nil, e
	}
	archive := filepath.Join(dir, githubEngineName)
	if e = os.WriteFile(archive, data, 0600); e != nil {
		os.RemoveAll(dir)
		return nil, e
	}
	if e = os.WriteFile(filepath.Join(dir, "github_link_audit.py"), []byte(githubLinkAudit), 0600); e != nil {
		os.RemoveAll(dir)
		return nil, e
	}
	input, e := json.Marshal(map[string]any{"command": c, "archive": archive, "workspace": dir, "jobs": filepath.Join(root, "jobs")})
	if e != nil {
		os.RemoveAll(dir)
		return nil, e
	}
	cmd := exec.Command(python, append(args, "-I", "-B", "-u", "-c", githubWorker)...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if e = cmd.Start(); e != nil {
		os.RemoveAll(dir)
		return nil, e
	}
	s.done = make(chan struct{})
	s.dir = dir
	s.run = filepath.Base(dir)
	s.operation = c.Action
	s.job = c.Job
	s.message = "Starting GitHub migration worker"
	s.lastError = ""
	s.result = nil
	s.details = nil
	go s.finish(cmd, dir, c.Action)
	return s.statusLocked(home), nil
}
func (s *githubMigrationService) finish(cmd *exec.Cmd, dir, action string) {
	err := cmd.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.progressLocked()
	var receipt githubWorkerReceipt
	if e := githubReadJSON(filepath.Join(dir, "result.json"), &receipt); e != nil {
		s.lastError = fmt.Sprintf("Worker stopped without a readable receipt (%v). Inspect saved jobs and reconcile remote state before retrying.", err)
	} else {
		if githubJobID.MatchString(receipt.Job) {
			s.job = receipt.Job
		}
		s.result, s.details = githubCompact(receipt.Result)
		s.lastError = receipt.Error
		if len(s.lastError) > githubFragmentBytes {
			s.details["worker_error"] = githubFragments([]any{s.lastError})
			s.lastError = "Full worker error available in Result details: worker_error"
		}
		if err != nil && s.lastError == "" {
			s.lastError = "Worker exited unsuccessfully; inspect the saved job before retrying"
		}
	}
	// Keep a durable local result independently of the transient worker directory.
	// The receipt is private application data, not a public repository artifact.
	failure := receipt.Error
	if failure == "" { failure = s.lastError }
	if e := githubSaveReceipt(filepath.Dir(dir), filepath.Base(dir), action, s.job, receipt.Result, failure); e != nil {
		s.lastError = strings.TrimSpace(s.lastError + " Receipt persistence failed: " + e.Error())
	} else {
		os.RemoveAll(dir)
	}
	s.dir = ""
	close(s.done)
	s.done = nil
}
// githubSaveReceipt writes one immutable operation receipt before discarding its worker workspace.
func githubSaveReceipt(root, run, action, job string, result map[string]any, failure string) error {
	if !githubReceiptID.MatchString(run) {
		return errors.New("Invalid receipt run identity")
	}
	dir := filepath.Join(root, "receipts")
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	summary := "Operation: "+action+"; run: "+run
	if job!="" { summary += "; saved job: "+job }
	if status,ok:=result["status"].(map[string]any);ok {
		if phase,ok:=status["phase"].(string);ok { summary += "; phase: "+phase }
	}
	if preview,ok:=result["preview"].(map[string]any);ok {
		summary += fmt.Sprintf("; selected files: %v; history mode: %v", preview["selected_files"],preview["history_mode"])
	}
	if failure!="" { summary += "; stopped: "+failure } else { summary += "; no worker error reported (see verification evidence)" }
	data, e := json.MarshalIndent(map[string]any{"run": run, "operation": action, "job": job, "summary": summary, "result": result, "error": failure}, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".receipt-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	e = errors.Join(e, f.Sync(), f.Close())
	if e != nil {
		return e
	}
	target := filepath.Join(dir, run+".json")
	// The random run ID is immutable; never overwrite an earlier receipt.
	if _, e := os.Lstat(target); !errors.Is(e, os.ErrNotExist) {
		return errors.New("Receipt identity already exists or cannot be verified")
	}
	return os.Rename(f.Name(), target)
}

func githubLoadReceipt(root, run string) (map[string]any, error) {
	if !githubReceiptID.MatchString(run) {
		return nil, errors.New("Invalid receipt identity")
	}
	path := filepath.Join(root, "receipts", run+".json")
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() {
		return nil, errors.New("Saved receipt unavailable")
	}
	var record map[string]any
	if e := githubReadJSON(path, &record); e != nil {
		return nil, errors.New("Saved receipt unreadable")
	}
	if record["run"] != run {
		return nil, errors.New("Saved receipt identity mismatch")
	}
	return record, nil
}

func (s *githubMigrationService) pauseLocked() error {
	if s.done == nil || (s.operation != "prepare" && s.operation != "resume" && s.operation != "resolve") {
		return errors.New("Only active preparation can pause; publication must reconcile to a durable result")
	}
	return os.WriteFile(filepath.Join(s.dir, "pause"), []byte("pause"), 0600)
}
func (s *githubMigrationService) close() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closing = true
	if s.done != nil {
		_ = s.pauseLocked()
	}
	return s.done
}
