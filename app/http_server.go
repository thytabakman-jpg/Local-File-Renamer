package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"localrenamer/internal/mcplaunch"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

//go:embed ui/*
var assets embed.FS

func server(a *application) *http.Server {
	nonce := token()
	aFS, _ := fs.Sub(assets, "ui")
	mux := http.NewServeMux()
	static := http.FileServer(http.FS(aFS))
	index, _ := fs.ReadFile(aFS, "index.html")
	indexHTML := strings.ReplaceAll(string(index), "{{APP_VERSION}}", appVersion)
	exe, _ := os.Executable()
	installationID := mcplaunch.InstallationID(exe)
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(mcplaunch.InstallationHeader, installationID)
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, "Local File Renamer v"+appVersion)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.SetCookie(w, &http.Cookie{Name: "local_renamer", Value: nonce, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			w.Header().Set("Cache-Control", "no-store")
			http.ServeContent(w, r, "index.html", time.Time{}, strings.NewReader(indexHTML))
			return
		}
		switch r.URL.Path {
		case "/app.js", "/settings.js", "/chat.js", "/operations.js", "/review.js", "/console.js", "/github.js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case "/style.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		}
		w.Header().Set("Cache-Control", "no-store")
		static.ServeHTTP(w, r)
	})
	auth := func(w http.ResponseWriter, r *http.Request) bool {
		cookie, err := r.Cookie("local_renamer")
		if err != nil || cookie.Value != nonce {
			http.Error(w, "Open the app window first", http.StatusForbidden)
			return false
		}
		if origin := r.Header.Get("Origin"); r.Method == "POST" && origin != "" && origin != "http://127.0.0.1:39173" {
			http.Error(w, "Request must come from the app", http.StatusForbidden)
			return false
		}
		return true
	}
	mux.HandleFunc("GET /api/apply-all", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		q := r.URL.Query()
		revision, err := strconv.ParseUint(q.Get("revision"), 10, 64)
		if err != nil {
			http.Error(w, "Provide the current proposal revision", http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		indices, err := a.applyAllIndices(q.Get("job"), revision, q.Get("filter"), q.Get("folder"))
		a.mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		reply(w, map[string]int{"count": len(indices)})
	})
	a.registerGitHubRoutes(mux, auth)
	a.registerTestRoutes(mux, auth)
	a.registerChatRoutes(mux, auth)
	a.registerPreviewRoutes(mux, auth)
	mux.HandleFunc("POST /api/bridge", a.bridge)
	a.registerStatusRoutes(mux, auth)
	a.registerExportRoutes(mux, auth)
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16 << 10}
	a.registerScanResultRoutes(mux, auth)
	a.registerActionRoute(mux, auth, srv)
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:39173" {
			http.Error(w, "Local requests only", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		mux.ServeHTTP(w, r)
	})
	return srv
}
func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
