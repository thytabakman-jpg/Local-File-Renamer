package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type captureKey struct{}

type completionTiming struct {
	Prompt     float64 `json:"prompt_ms"`
	Generation float64 `json:"predicted_ms"`
}

type completionCapture struct {
	RecordEvidence         bool `json:"-"`
	PromptMS, GenerationMS int64
	Attempts               []completionAttempt `json:",omitempty"`
}

type completionAttempt struct {
	System, Text  string
	ImageAttached bool            `json:",omitempty"`
	Response      json.RawMessage `json:",omitempty"`
	Error         string          `json:",omitempty"`
}

func (c *completionCapture) add(timing completionTiming, system, text string, image bool, content string, err error) {
	c.PromptMS += int64(timing.Prompt + 0.5)
	c.GenerationMS += int64(timing.Generation + 0.5)
	if !c.RecordEvidence {
		return
	}
	row := completionAttempt{System: system, Text: text, ImageAttached: image}
	if json.Valid([]byte(content)) {
		row.Response = json.RawMessage(content)
	}
	if err != nil {
		row.Error = err.Error()
	}
	c.Attempts = append(c.Attempts, row)
}

func modelTracePath(run string, index int) string {
	return filepath.Join(run, "model-evidence", fmt.Sprintf("%d.json", index))
}

func (a *application) modelTrace(job string, index int) ([]byte, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if job == "" {
		return nil, errors.New("Choose a scan result")
	}
	s, owned, err := a.bridgeRunLocked(job, true)
	if err != nil {
		return nil, err
	}
	if owned {
		defer s.close()
	}
	if index < 0 || index >= len(s.plans) || !s.plans[index].Inspection.ModelTrace {
		return nil, errors.New("No model evidence was saved for this assessment")
	}
	return readBoundedLocalFile(modelTracePath(s.dir, index), 64<<20)
}

// Diagnostic prompts and model responses are opt-in retained data, not journal
// state. Explicit cleanup only touches canonical per-file trace records.
func (s *session) clearModelTraces() error {
	dir := filepath.Join(s.dir, "model-evidence")
	if err := checkLocalDataDirectory(dir, false); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		name := entry.Name()
		index, err := strconv.Atoi(strings.TrimSuffix(name, ".json"))
		if err != nil || index < 0 || index >= s.fileCount || name != strconv.Itoa(index)+".json" {
			continue
		}
		info, err := root.Lstat(name)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !info.Mode().IsRegular() || linked(info) {
			continue
		}
		if err = root.Remove(name); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (s *session) modelTraceAvailable(index int) bool {
	path := modelTracePath(s.dir, index)
	if checkLocalDataDirectory(filepath.Dir(path), false) != nil {
		return false
	}
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && !linked(info) && info.Size() <= 64<<20
}
