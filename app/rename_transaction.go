package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (s *session) result(index int, path, status, note string) error {
	return s.append(record{Type: "result", Index: index, Path: path, Status: status, Note: note})
}

func (s *session) renamePlan(plan record, mode renameMode) error {
	m := *plan.Move
	started := time.Now()
	auto := mode != batchRename
	result := record{Type: "result", Index: plan.Index, Path: m.From, Status: "skipped", Note: plan.Note, Auto: auto}
	fail := func() error {
		switch mode {
		case singleRename:
			result.Type, result.Status = "single-failed", "Rename failed"
		case automaticRename:
			result.Type, result.Status = "automatic-failed", "Rename failed"
		}
		result.RenameMS = elapsedMS(started)
		return s.append(result)
	}
	if err := s.validateMoveParents(m); err != nil {
		result.Note = joinNote(result.Note, "Rename failed: "+err.Error())
		return fail()
	}
	st, err := fingerprint(m.From)
	if err != nil || st != m.Stamp {
		result.Note = joinNote(result.Note, "Rename failed: The original changed or became unavailable during the scan")
		return fail()
	}
	if err := nameAvailable(m.From, m.To); err != nil {
		result.Status = "kept"
		result.Note = joinNote(result.Note, "Rename failed: "+err.Error())
		return fail()
	}
	r := record{Type: "intent", Index: plan.Index, Path: m.From, Move: &m, Note: plan.Note, Auto: auto}
	if mode == singleRename {
		r.Type = "single-intent"
	}
	if err := s.append(r); err != nil {
		return err
	}
	return s.finishPending()
}

func (s *session) validateMoveParents(m move) error {
	if m.NewFolder && m.TargetParent == "" {
		return s.validateProposedFolder(m)
	}
	for _, side := range []struct{ path, parentID string }{{m.From, m.SourceParent}, {m.To, m.TargetParent}} {
		if err := safeParent(s.manifest.Root, side.path); err != nil {
			return err
		}
		if side.parentID != "" {
			parent := filepath.Dir(side.path)
			st, err := fingerprint(parent)
			if err != nil || st.ID != side.parentID {
				return fmt.Errorf("folder changed after the move was planned: %s", parent)
			}
		}
	}
	return nil
}

func (s *session) autoApply(plan record) error {
	if s.canAutoApply(plan) {
		return s.renamePlan(plan, automaticRename)
	}
	return nil
}

func (s *session) applyNext() error {
	if !s.manifest.Preview || s.index >= s.applyThrough {
		return errors.New("There are no approved proposals left to apply")
	}
	plan := s.plans[s.index]
	if s.autoCompleted[plan.Index] || plan.Decision == removedFlaggedFile {
		return s.append(record{Type: "advance", Index: plan.Index})
	}
	if plan.Move != nil && !s.excluded[plan.Index] {
		if plan.Move.Stamp.Dir && s.folderHasUnappliedChild(plan.Path) {
			return s.result(plan.Index, plan.Path, "kept", joinNote(plan.Note, "Folder name needs a fresh scan after a child rename was skipped"))
		}
		return s.renamePlan(plan, batchRename)
	}
	status := "kept"
	if s.manifest.Items[plan.Index].Skip {
		status = "skipped"
	}
	return s.result(plan.Index, plan.Path, status, plan.Note)
}

func (s *session) folderHasUnappliedChild(path string) bool {
	for _, child := range s.plansByParent[path] {
		if _, applied := s.byItem[child.Index]; !applied {
			return true
		}
	}
	return false
}

func (s *session) finishPending() error {
	if s.pending == nil {
		return nil
	}
	r := *s.pending
	if r.Type == "recycle-intent" {
		return s.finishRecycle()
	}
	if r.Transaction != nil {
		return s.finishMetadata(r)
	}
	m := *r.Move
	renameStart := time.Now()
	undo := r.Type == "undo-intent"
	if err := s.validateMoveParents(m); err != nil {
		return err
	}
	current, sourceErr := fingerprint(m.From)
	target, targetErr := fingerprint(m.To)
	sameCase := strings.EqualFold(m.From, m.To)
	moved := targetErr == nil && target == m.Stamp &&
		(errors.Is(sourceErr, os.ErrNotExist) || (sameCase && actualSpelling(m.To) && !actualSpelling(m.From)))
	var problem error
	switch {
	case moved:
	case sourceErr != nil || current != m.Stamp:
		// Neither location uniquely identifies the original. Recover only after inspecting the folder.
		return fmt.Errorf("Could not verify the original or renamed item: %s", m.From)
	default:
		if r.Type == "intent" && r.Auto && (r.Index >= len(s.plans) || !s.plans[r.Index].AutoValidated) {
			return s.append(record{Type: "plan-auto-blocked", Index: r.Index, Path: m.From, Note: "Recovered an old automatic proposal without current safety validation. Review it before applying."})
		}
		if m.NewFolder && m.TargetParent == "" {
			problem = s.prepareMoveFolder(&m)
		}
		if problem == nil {
			problem = nameAvailable(m.From, m.To)
		}
		if problem == nil {
			problem = renameNoReplace(m.From, m.To)
		}
	}
	if problem != nil {
		if undo {
			if err := s.append(record{Type: "undo-failed", Note: problem.Error()}); err != nil {
				return err
			}
			return problem
		}
		failure := record{Type: "result", Index: r.Index, Path: m.From, Status: "kept",
			Note: joinNote(r.Note, "Rename failed: "+problem.Error()), Auto: r.Auto, RenameMS: elapsedMS(renameStart)}
		if r.Type == "single-intent" {
			failure.Type, failure.Status = "single-failed", "Rename failed"
		} else if r.Auto {
			failure.Type, failure.Status = "automatic-failed", "Rename failed"
		}
		return s.append(failure)
	}
	if undo {
		return s.append(record{Type: "undo-result"})
	}
	if m.NewFolder && m.TargetParent == "" {
		targetParent, err := fingerprint(filepath.Dir(m.To))
		if err != nil || !targetParent.Dir {
			return errors.New("The move destination is unavailable")
		}
		m.TargetParent = targetParent.ID
	}
	status := "renamed"
	if filepath.Dir(m.From) != filepath.Dir(m.To) {
		status = "moved"
	}
	return s.append(record{Type: "result", Index: r.Index, Path: m.To, Note: r.Note, Status: status, Move: &m, Auto: r.Auto, RenameMS: elapsedMS(renameStart)})
}

func (s *session) undoNext() error {
	if s.pending != nil {
		return s.finishPending()
	}
	if s.metadataUndone < len(s.repaired) {
		return s.undoMetadata()
	}
	if s.undoCount >= len(s.moves) {
		return nil
	}
	m := s.moves[len(s.moves)-s.undoCount-1]
	if index, found := s.moveIndexByTarget[m.To]; found {
		if restored, ok := s.restoredStamps[index]; ok {
			m.Stamp = restored
		}
	}
	if err := s.validateMoveParents(m); err != nil {
		return err
	}
	st, err := fingerprint(m.To)
	if err != nil || st != m.Stamp {
		return fmt.Errorf("Cannot undo a changed or missing item: %s", m.To)
	}
	if err := nameAvailable(m.To, m.From); err != nil {
		return err
	}
	m.From, m.To = m.To, m.From
	m.SourceParent, m.TargetParent = m.TargetParent, m.SourceParent
	if err := s.append(record{Type: "undo-intent", Move: &m}); err != nil {
		return err
	}
	return s.finishPending()
}

func joinNote(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "; " + b
}
