package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func (a *application) registerChatRoutes(mux *http.ServeMux, auth func(http.ResponseWriter, *http.Request) bool) {
	mux.HandleFunc("POST /api/chat", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		var req struct {
			chatRequest
			Approve string
			Reset   bool
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.NewDecoder(http.MaxBytesReader(w, r.Body, 40<<10)).Decode(&req) != nil {
			http.Error(w, "Invalid local chat request", 400)
			return
		}
		var response chatReply
		var err error
		switch {
		case req.Reset:
			err = a.resetChat()
		case req.Approve != "":
			err = a.approveChat(req.Approve)
			response.Message = "The approved operation started. See scan status for the result."
		default:
			response, err = a.talk(r.Context(), req.chatRequest)
		}
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, response)
	})
	mux.HandleFunc("GET /api/chat-scan", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		q := r.URL.Query()
		response, err := a.chatScanUpdate(q.Get("id"), q.Get("exact") == "1", q.Get("results") == "1")
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, response)
	})
}

func (a *application) registerPreviewRoutes(mux *http.ServeMux, auth func(http.ResponseWriter, *http.Request) bool) {
	mux.HandleFunc("GET /api/file-preview", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r) {
			a.serveFilePreview(w, r)
		}
	})
	mux.HandleFunc("GET /api/recommended-names", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		q := r.URL.Query()
		index, indexErr := strconv.Atoi(q.Get("index"))
		revision, revisionErr := strconv.ParseUint(q.Get("revision"), 10, 64)
		if indexErr != nil || revisionErr != nil {
			http.Error(w, "Select a file from the current review", 400)
			return
		}
		names, err := a.recommendedNames(r.Context(), q.Get("job"), revision, index)
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, names)
	})
}

func (a *application) registerStatusRoutes(mux *http.ServeMux, auth func(http.ResponseWriter, *http.Request) bool) {
	mux.HandleFunc("GET /api/diagnostics", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		value, err := a.diagnostic(r.URL.Query().Get("job"), true)
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, value)
	})
	mux.HandleFunc("GET /api/kept-locations", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		q := r.URL.Query()
		offset, err := strconv.Atoi(q.Get("offset"))
		revision, revErr := strconv.ParseUint(q.Get("revision"), 10, 64)
		if err != nil || revErr != nil {
			http.Error(w, "Choose the current Move File results", 400)
			return
		}
		page, err := a.bridgeResults(bridgeCommand{Job: q.Get("job"), Filter: "kept_locations",
			Offset: offset, Revision: &revision, IncludeNames: true})
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, page)
	})
	mux.HandleFunc("GET /api/model-evidence", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		q := r.URL.Query()
		index, err := strconv.Atoi(q.Get("index"))
		if err != nil {
			http.Error(w, "Choose an assessed file", 400)
			return
		}
		data, err := a.modelTrace(q.Get("job"), index)
		if err != nil {
			http.Error(w, "No model evidence was saved for this assessment", 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=model-evidence-%d.json", index))
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
	a.registerCacheRoutes(mux, auth)
	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		info, err := a.settingsInfo(r.URL.Query().Get("profile"))
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, info)
	})
	mux.HandleFunc("GET /api/rules", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r) {
			reply(w, a.getRules())
		}
	})
	mux.HandleFunc("GET /api/compare", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		q := r.URL.Query()
		offset, _ := strconv.Atoi(q.Get("offset"))
		value, err := a.compareRuns(q.Get("first"), q.Get("second"), max(0, offset), true)
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, value)
	})
	mux.HandleFunc("GET /api/report", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		report, err := a.report(r.URL.Query().Get("job"))
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, report)
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r) {
			reply(w, a.snapshot())
		}
	})
	mux.HandleFunc("GET /api/preview", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		page, err := a.proposalPage(r.URL.Query().Get("job"), max(0, offset))
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, page.Rows)
	})
	mux.HandleFunc("GET /api/inspection", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		page, err := a.reviewInspections(max(0, offset), r.URL.Query().Get("unknown") == "1", r.URL.Query().Get("filter"))
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, page)
	})
}

func (a *application) registerExportRoutes(mux *http.ServeMux, auth func(http.ResponseWriter, *http.Request) bool) {
	csvDownload := func(w http.ResponseWriter, filename string, export func(*csv.Writer) error) {
		var data strings.Builder
		if err := export(csv.NewWriter(&data)); err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
		fmt.Fprint(w, "\uFEFF"+data.String())
	}
	mux.HandleFunc("GET /api/flags", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r) {
			csvDownload(w, "renaming-exceptions.csv", a.export)
		}
	})
	mux.HandleFunc("GET /api/inspection.csv", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r) {
			unknown := r.URL.Query().Get("unknown") == "1"
			filename := "file-inspection.csv"
			if unknown {
				filename = "unknown-publication-fields.csv"
			}
			csvDownload(w, filename, func(c *csv.Writer) error { return a.exportInspections(c, unknown) })
		}
	})
}

func (a *application) registerScanResultRoutes(mux *http.ServeMux, auth func(http.ResponseWriter, *http.Request) bool) {
	mux.HandleFunc("GET /api/compare-duplicates", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		q := r.URL.Query()
		first, firstErr := strconv.Atoi(q.Get("first"))
		second, secondErr := strconv.Atoi(q.Get("second"))
		if firstErr != nil || secondErr != nil {
			http.Error(w, "Choose two files", http.StatusBadRequest)
			return
		}
		report, err := a.compareDuplicateFiles(r.Context(), q.Get("job"), first, second)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		reply(w, report)
	})
	mux.HandleFunc("GET /api/scan-results", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		results, err := a.scanResults(r.URL.Query().Get("job"))
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, results)
	})
}
