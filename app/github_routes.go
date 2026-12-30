package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// Both the browser and authenticated existing STDIO bridge use one dispatcher.
func (a *application) githubAction(c githubCommand) (any, error) {
	return a.github.action(a.home, c)
}
func (a *application) registerGitHubRoutes(mux *http.ServeMux, auth func(http.ResponseWriter, *http.Request) bool) {
	mux.HandleFunc("POST /api/github-migration", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		var c githubCommand
		d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,256<<10)); d.DisallowUnknownFields()
		if d.Decode(&c) != nil {
			http.Error(w, "Invalid GitHub migration command", http.StatusBadRequest)
			return
		}
		var extra any
		if d.Decode(&extra) != io.EOF {
			http.Error(w, "Invalid extra JSON", http.StatusBadRequest)
			return
		}
		v, err := a.githubAction(c)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		reply(w, v)
	})
	mux.HandleFunc("POST /api/github-receipt", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		var c struct { Run string `json:"run"` }
		d := json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)); d.DisallowUnknownFields()
		var extra any
		if d.Decode(&c) != nil || d.Decode(&extra) != io.EOF {
			http.Error(w, "Invalid receipt request", http.StatusBadRequest)
			return
		}
		record, err := githubLoadReceipt(githubHome(a.home), c.Run)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type","application/json")
		w.Header().Set("Content-Disposition","attachment; filename=\"Migration Receipt "+c.Run+".json\"")
		w.Header().Set("Cache-Control","no-store")
		_ = json.NewEncoder(w).Encode(record)
	})
	mux.HandleFunc("POST /api/github-engine", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		data,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,githubEngineSize+1))
		if e == nil {
			a.github.mu.Lock()
			if a.github.closing || a.github.done != nil {
				e = errors.New("Wait for the migration worker to finish before importing its engine")
			} else {
				e = githubInstallArchive(a.home, data)
			}
			a.github.mu.Unlock()
		}
		if e != nil {
			http.Error(w, e.Error(), http.StatusConflict)
			return
		}
		reply(w,map[string]bool{"ok":true})
	})
}
func githubBridgeTool() map[string]any {
	str:=map[string]any{"type":"string"}
	flag:=map[string]any{"type":"boolean"}
	properties:=map[string]any{
		"action":map[string]any{"type":"string","enum":[]string{"probe","browse","prepare","status","jobs","details","receipts","receipt","inspect","pause","resume","resolve","publish","finalize"}},
		"job":str,"source":str,"destination":str,"source_branch":str,"destination_branch":str,
		"source_base":str,"destination_base":str,"selections":map[string]any{"type":"array","items":str},
		"disposition":map[string]any{"type":"string","enum":[]string{"retain","delete","redirect"}},
		"allow_history_index":flag,"history_mode":map[string]any{"type":"string","enum":[]string{"native","archive","contents"}},"expected_count":map[string]any{"type":"integer","minimum":0},"omit_readme_history":flag,"authorized":flag,"approval":str,"history_confirmed":flag,
		"key":str,"choice":str,"field":str,"run":str,"offset":map[string]any{"type":"integer","minimum":0},
	}
	return bridgeTool("github_migration","Operate the independent local GitHub migration engine. Start prepare with explicit user authorization, then poll status. Jobs and details are paged; receipts lists immutable completed operation IDs; receipt reads a saved run and optionally pages its field without changing active state; inspect a saved job to retrieve its exact preview and approval digest. Publish only after the user approves that exact plan and destination access. Finalize is separately authorized only after the user verifies GitHub history access; retain is the default. Never infer approval, disclose unresolved versions, and do not repeat a write without reconciliation. No GitHub credentials or arbitrary commands accepted.",map[string]any{"github":toolSchema(properties,"action")},"github")
}
