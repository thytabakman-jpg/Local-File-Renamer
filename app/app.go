package main

import (
	"context"
	"os"
	"path/filepath"
	"sync"
)

type flagRow struct{ Path, Status, Reason string }
type job struct {
	ID, Root, Date string
	Operation      scanOperation
}
type view struct {
	Inventory                                                               *inventoryCounts
	ScopeDescription                                                        string
	FileTotal, FilesAssessed, FilesSkipped, FilesVerified, FilesNotAssessed int
	StartID, StartJob, StartError, StartingRoot                             string
	StartingScope, StartingMode, ExecutionMode, OutcomeReason               string

	Operation                                                         scanOperation
	ModelName                                                         string
	Clock                                                             scanClock
	BridgeEnabled                                                     bool
	Root, Current, Phase, Message, Job, BackendError                  string
	Total, Done, Renamed, Kept, Skipped, Flagged, UndoLeft, Proposed  int
	ModelReady, Busy, Pausing, Pending, Closing, Partial, PreviewOnly bool
	Downloaded, DownloadSize                                          int64
	MetadataDone, ReviewStart, ReviewEnd, Drafts, ApprovedWaiting     int
	AutoRenamed, ManualChanges, Moved                                 int
	Revision                                                          uint64
	Flags                                                             []flagRow
	Jobs                                                              []job
}

type application struct {
	testMu                  sync.Mutex
	testActive              testReceipt
	testCancel              context.CancelFunc
	testDone                chan struct{}
	testModelPeak           uint64
	modelOwner              *chatSession
	chat                    chatSession
	online                  *onlineLookup
	scanActive              bool
	profiles                profiles
	cleanup                 []proposalRow
	cleanupThrough          int
	bridgeKey               string
	mu                      sync.Mutex
	home, backend, modelDir string
	s                       *session
	v                       view
	cancel, pickerCancel    context.CancelFunc
	jobDone, pickerDone     chan struct{}
	pause                   bool
}

func dataHome() (string, error) {
	if home := os.Getenv("LOCAL_RENAMER_HOME"); home != "" {
		return filepath.Abs(home)
	}
	home, err := os.UserConfigDir()
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		home = local
		err = nil
	}
	return filepath.Join(home, "Local File Renamer"), err
}
func newApp(home, backend, modelDir string) (*application, error) {
	p, err := readProfiles(home)
	a := &application{home: home, backend: backend, modelDir: modelDir, profiles: p, online: newOnlineLookup()}
	a.chat.init()
	if err != nil {
		a.v.Message = "Saved profiles could not be read. Using default settings."
	}
	a.v.Phase = "ready"
	name, _, files := modelProfile()
	a.v.ModelName = name
	for _, f := range files {
		a.v.DownloadSize += f.size
	}
	if err := os.MkdirAll(filepath.Join(home, "runs"), 0700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(home, "assessment-cache"), 0700); err != nil {
		return nil, err
	}
	if err := pruneConfiguredCache(home); err != nil {
		a.v.Message = joinNote(a.v.Message, "Cache cleanup: "+err.Error())
	}
	a.scanJobs()
	if len(a.v.Jobs) > 0 {
		s, err := openSession(filepath.Join(home, "runs", a.v.Jobs[0].ID))
		if err != nil {
			a.v.Message = err.Error()
		} else {
			a.loadSession(s)
		}
	}
	if err := a.setBridge(true); err != nil {
		a.v.Message = joinNote(a.v.Message, "The local ChatGPT connection could not start: "+err.Error())
	}
	return a, nil
}
