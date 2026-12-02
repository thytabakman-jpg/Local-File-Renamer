package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func (a *application) scanJobs() {
	var jobs []job
	dirs, _ := os.ReadDir(filepath.Join(a.home, "runs"))
	for i := len(dirs) - 1; i >= 0; i-- {
		d := dirs[i]
		if !d.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(a.home, "runs", d.Name(), "manifest.json"))
		if err != nil {
			continue
		}
		var m struct {
			Root      string
			Created   time.Time
			Operation scanOperation
		}
		if json.Unmarshal(b, &m) == nil {
			jobs = append(jobs, job{d.Name(), m.Root, m.Created.Local().Format("2006-01-02 15:04"), m.Operation})
		}
	}
	a.v.Jobs = jobs
}

func (a *application) syncSession(full bool) {
	s := a.s
	if s == nil {
		return
	}
	a.v.Root = s.manifest.Root
	a.v.Operation = s.manifest.Operation
	a.v.Clock = s.clock
	if !a.scanActive && a.v.Clock.Stopped.IsZero() && !a.v.Clock.Started.IsZero() {
		a.v.Clock = stoppedClock(a.v.Clock, s.clockLast, true)
	}
	a.v.Partial = s.partial
	a.v.ExecutionMode = s.settings().Execution.Mode
	a.v.PreviewOnly = a.v.ExecutionMode == "preview_only"
	jobID := filepath.Base(s.dir)
	if a.v.Job != jobID {
		a.v.ScopeDescription = s.settings().Scope.description()
	}
	a.v.Job = jobID
	a.v.Total = len(s.manifest.Items)
	a.v.FileTotal = s.fileCount
	a.v.FilesAssessed, a.v.FilesSkipped, a.v.FilesVerified = s.filesAssessed, s.filesSkipped, s.filesVerified
	a.v.FilesNotAssessed = s.filesNotAssessed
	a.v.Inventory = s.manifest.Inventory
	a.v.Done = s.index
	if s.manifest.Preview {
		a.v.Done = len(s.plans)
	}
	a.v.Renamed = s.renamed - s.moved
	a.v.Moved = s.moved
	a.v.AutoRenamed = len(s.automaticMoves)
	a.v.ManualChanges = s.renamed - a.v.AutoRenamed
	a.v.Kept = s.filesKept
	if s.applyThrough > 0 || !s.manifest.Preview {
		a.v.Kept = s.kept
	}
	a.v.Skipped = s.filesSkipped
	if s.applyThrough > 0 || !s.manifest.Preview {
		a.v.Skipped = s.skipped
	}
	a.v.Flagged = len(s.flags) + len(s.planFlags) - s.resolvedPlanFlags
	a.v.MetadataDone = len(s.repaired) - s.metadataUndone
	a.v.UndoLeft = len(s.moves) - s.undoCount + a.v.MetadataDone
	a.v.Pending = s.pending != nil
	a.v.ApprovedWaiting = len(s.selection)
	a.v.Revision = s.planRevision
	if full {
		a.v.ReviewStart, a.v.ReviewEnd = s.applyThrough, s.reviewEnd()
		a.v.Proposed = s.reviewCount()
		a.v.OutcomeReason = s.zeroChangeReason(a.v.Busy, a.v.Proposed)
		flags := s.flagRows()
		a.v.Flags = nil
		for _, r := range flags[max(0, len(flags)-100):] {
			path := s.currentPath(r.Path, r.Index)
			status := r.Status
			if r.Type == "plan" {
				status = planOutcome(r)
			}
			a.v.Flags = append(a.v.Flags, flagRow{path, status, r.Note})
		}
	}
	if !a.v.Busy {
		switch {
		case (s.undoCount > 0 || s.metadataUndone > 0) && a.v.UndoLeft == 0:
			a.v.Phase = "undone"
		case s.undoCount > 0 || s.metadataUndone > 0 || s.pending != nil && (s.pending.Type == "undo-intent" || s.pending.Type == "metadata-undo-intent"):
			a.v.Phase = "undo-paused"
		case s.manifest.Preview && s.applyPending():
			a.v.Phase = "apply-paused"
		case s.manifest.Preview && len(s.plans) == len(s.manifest.Items) && !s.automaticRenamePending():
			a.v.Phase = "complete"
			if a.v.Proposed > 0 {
				a.v.Phase = "preview"
			}
		case !s.manifest.Preview:
			a.v.Phase = "complete"
			if s.index < len(s.manifest.Items) {
				a.v.Phase = "legacy-paused"
			}
		default:
			a.v.Phase = "paused"
		}
	}
}
func (a *application) snapshot() view {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.v
	if a.scanActive && a.s != nil {
		v.Proposed = a.s.reviewCount()
		v.Drafts = max(0, len(a.cleanup)-a.cleanupThrough)
		flags := a.s.liveFlags()
		v.Flags = make([]flagRow, 0, len(flags))
		for _, r := range flags {
			v.Flags = append(v.Flags, flagRow{Path: r.Path, Status: planOutcome(r), Reason: r.Note})
		}
	}
	v.ModelName, _, _ = modelProfileFor(a.activeSettings().AI.Model)
	v.ModelReady = modelReadyFor(a.modelDir, a.activeSettings().AI.Model)
	_, _, assets := modelProfileFor(a.activeSettings().AI.Model)
	v.DownloadSize = 0
	for _, asset := range assets {
		v.DownloadSize += asset.size
	}
	v.Clock = v.Clock.at(time.Now())
	return v
}
func (a *application) selectJob(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.v.Busy || a.v.Closing {
		return errors.New("Pause the active run first")
	}
	for _, j := range a.v.Jobs {
		if j.ID != id {
			continue
		}
		s, err := openSession(filepath.Join(a.home, "runs", id))
		if err != nil {
			return err
		}
		a.loadSession(s)
		a.v.StartError = ""
		return nil
	}
	return errors.New("Run could not be found")
}
func (a *application) loadSession(s *session) {
	a.s.close()
	a.s = s
	s.cacheDir = filepath.Join(a.home, "assessment-cache")
	s.online = a.online
	a.cleanup, a.cleanupThrough = nil, 0
	a.v.Message = ""
	if s.pending != nil && (s.pending.Type == "single-intent" || s.pending.Type == "recycle-intent") {
		err := validateRoot(s.manifest.Root)
		if err == nil {
			err = s.finishPending()
		}
		if err != nil {
			a.v.Message = err.Error()
		}
	}
	a.syncSession(true)
}
