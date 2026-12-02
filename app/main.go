package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"localrenamer/internal/mcplaunch"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--choose-folder" {
		path, err := nativeFolderPicker(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Fprint(os.Stdout, path)
		return
	}
	home, err := dataHome()
	if err != nil {
		showError(err)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--mcp" {
		runMCP(home, os.Stdin, os.Stdout)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		showError(err)
		return
	}
	backend := filepath.Join(filepath.Dir(exe), "engine")
	if override := os.Getenv("LOCAL_RENAMER_ENGINE"); override != "" {
		backend = override
	}
	models := filepath.Join(home, "models")
	if override := os.Getenv("LOCAL_RENAMER_MODELS"); override != "" {
		models = override
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:39173")
	if err != nil {
		res, probeErr := (&http.Client{Timeout: 2 * time.Second, Transport: loopbackTransport}).Get("http://127.0.0.1:39173/status")
		if probeErr == nil {
			b, _ := io.ReadAll(io.LimitReader(res.Body, 100))
			res.Body.Close()
			running := strings.TrimSpace(string(b))
			if res.StatusCode == http.StatusOK && running == "Local File Renamer v"+appVersion && res.Header.Get(mcplaunch.InstallationHeader) == mcplaunch.InstallationID(exe) {
				_ = openURL("http://127.0.0.1:39173/")
				return
			}
			if res.StatusCode == http.StatusOK && strings.HasPrefix(running, "Local File Renamer v") {
				showError(fmt.Errorf("%s is still running. Use Close app in its browser window at http://127.0.0.1:39173/, then reopen Local File Renamer from the Start menu", running))
				return
			}
		}
		showError(fmt.Errorf("The app's local port is in use: %w", err))
		return
	}
	defer listener.Close()
	a, err := newApp(home, backend, models)
	if err != nil {
		showError(err)
		return
	}
	defer a.chat.cancel()
	srv := server(a)
	if os.Getenv("LOCAL_RENAMER_HEADLESS") == "" {
		go func() {
			time.Sleep(130 * time.Millisecond)
			if err := openURL("http://127.0.0.1:39173/"); err != nil {
				showError(err)
			}
		}()
	}
	if err = srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		showError(err)
	}
}
