package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"localrenamer/internal/version"
	"net/http"
	"os"
	"path/filepath"
)

const bridgeURL = "http://127.0.0.1:39173/api/bridge"

type bridgeCommand struct {
	GitHub        *githubCommand             `json:"github,omitempty"`
	Test          *testPlan                  `json:"test_plan,omitempty"`
	Action        string                     `json:"action"`
	Operation     scanOperation              `json:"operation,omitempty"`
	Job           string                     `json:"job,omitempty"`
	IncludeNames  bool                       `json:"include_names,omitempty"`
	Root          string                     `json:"root,omitempty"`
	Partial       bool                       `json:"without_ai,omitempty"`
	Folders       *bool                      `json:"rename_folders,omitempty"`
	Repair        *bool                      `json:"repair_metadata,omitempty"`
	Sort          *bool                      `json:"suggest_moves,omitempty"`
	Filter        string                     `json:"filter,omitempty"`
	Limit         int                        `json:"limit,omitempty"`
	PlanID        string                     `json:"plan_id,omitempty"`
	ClientVersion string                     `json:"client_version,omitempty"`
	Offset        int                        `json:"offset,omitempty"`
	Index         *int                       `json:"index,omitempty"`
	Indices       []int                      `json:"indices,omitempty"`
	Destinations  []moveDestinationOverride  `json:"destinations,omitempty"`
	Revision      *uint64                    `json:"revision,omitempty"`
	Rules         *namingRules               `json:"rules,omitempty"`
	Name          *string                    `json:"filename,omitempty"`
	Kind          string                     `json:"classification,omitempty"`
	Group         string                     `json:"group,omitempty"`
	Value         string                     `json:"value,omitempty"`
	Refresh       bool                       `json:"refresh_assessment,omitempty"`
	Resume        bool                       `json:"resume_saved_selection,omitempty"`
	Profile       string                     `json:"profile,omitempty"`
	Settings      *scanSettings              `json:"settings,omitempty"`
	Activate      bool                       `json:"activate,omitempty"`
	Authorized    bool                       `json:"authorized,omitempty"`
	First         string                     `json:"first,omitempty"`
	Second        string                     `json:"second,omitempty"`
	Destination   string                     `json:"destination,omitempty"`
	Fields        []string                   `json:"fields,omitempty"`
	Changes       map[string]json.RawMessage `json:"changes,omitempty"`
	Reset         bool                       `json:"reset,omitempty"`
	ScopeMode     string                     `json:"scope_mode,omitempty"`
	Extensions    []string                   `json:"include_extensions,omitempty"`
	Subfolders    *bool                      `json:"subfolders,omitempty"`
	Fresh         bool                       `json:"fresh,omitempty"`
	MediaSamples  *bool                      `json:"media_samples,omitempty"`
}

const appVersion = version.Current
const bridgeVersion = 9
const bridgeResponseLimit = 512 << 10

func bridgeKeyPath(home string) string { return filepath.Join(home, "desktop-connection.key") }

func (a *application) setBridge(enabled bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.v.Closing {
		return errors.New("Renamer is closing")
	}
	if enabled == a.v.BridgeEnabled {
		return nil
	}
	path := bridgeKeyPath(a.home)
	if !enabled {
		a.bridgeKey, a.v.BridgeEnabled = "", false
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	key := token()
	f, err := os.CreateTemp(a.home, "desktop-connection-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(key)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	a.bridgeKey, a.v.BridgeEnabled = key, true
	return nil
}

func (a *application) bridge(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	allowed := a.bridgeKey != "" && !a.v.Closing && r.Header.Get("Origin") == "" &&
		subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+a.bridgeKey)) == 1
	a.mu.Unlock()
	if !allowed {
		http.Error(w, "Allow the local ChatGPT connection in the renamer first.", 403)
		return
	}
	var cmd bridgeCommand
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
	if decoder.Decode(&cmd) != nil {
		http.Error(w, "Invalid renamer command", 400)
		return
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		http.Error(w, "Invalid extra renamer JSON", 400)
		return
	}
	response, err := a.bridgeAction(cmd)
	if err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	reply(w, response)
}
