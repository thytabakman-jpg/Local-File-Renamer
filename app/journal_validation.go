package main

import (
	"errors"
	"path/filepath"
)

func (s *session) validateRecycleIntent(r record) error {
	if r.BatchID != "" {
		batch := s.exactBatches[r.BatchID]
		if batch == nil || !batch.includes(r.Index) || s.batchRecycled[r.BatchID][r.Index] {
			return errors.New("recycle request does not match its exact duplicate approval")
		}
	}
	if s.pending != nil || r.Index < s.applyThrough || r.Index >= len(s.plans) || s.autoCompleted[r.Index] ||
		r.Path != s.manifest.Items[r.Index].Path || r.Stamp.ID == "" || r.Stamp.Dir {
		return errors.New("recycle request does not match an unapplied file")
	}
	return nil
}

func (s *session) validateApplySelection(r record) error {
	if len(s.selection) != 0 || len(r.Selection) == 0 {
		return errors.New("invalid pending selection")
	}
	for _, i := range r.Selection {
		if i < s.applyThrough || i >= len(s.plans) {
			return errors.New("selection index does not match an assessed item")
		}
	}
	selected := make(map[int]bool)
	for _, i := range r.Selection {
		selected[i] = true
	}
	for _, override := range r.MoveOverrides {
		i, move := override.Index, override.Move
		if s.manifest.Operation != scanMove || !selected[i] || s.plans[i].Move == nil ||
			move.From != s.plans[i].Move.From || move.Stamp != s.plans[i].Move.Stamp ||
			!within(s.manifest.Root, move.To) || filepath.Base(move.To) != filepath.Base(move.From) {
			return errors.New("destination override does not match an approved file")
		}
		delete(selected, i)
	}
	return nil
}

func (s *session) validateRecord(r record) error {
	switch r.Type {
	case "plan":
		if r.Index != len(s.plans) || r.Index >= len(s.manifest.Items) {
			return errors.New("plan index does not match scan inventory")
		}
	case "image-refinement":
		if !s.canRefine(r.Index) || r.Move == nil || r.Path != s.plans[r.Index].Path ||
			r.Move.From != s.byItem[r.Index].move.To {
			return errors.New("refinement does not match the earlier image rename")
		}
	case "plan-revision":
		if r.Index < s.applyThrough || r.Index >= len(s.plans) || s.autoCompleted[r.Index] ||
			r.Path != s.manifest.Items[r.Index].Path {
			return errors.New("revision does not match an unapplied plan")
		}
	case "exact-batch-approved":
		if s.manifest.Operation != scanDuplicates || r.ExactBatch == nil || r.ExactBatch.Revision != s.planRevision ||
			len(r.ExactBatch.Groups) == 0 || r.ExactBatch.ID != exactBatchID(filepath.Base(s.dir), r.ExactBatch.Revision, r.ExactBatch.Groups) {
			return errors.New("invalid exact duplicate approval")
		}
	case "recycle-intent":
		return s.validateRecycleIntent(r)
	case "recycle-result":
		if s.pending == nil || s.pending.Type != "recycle-intent" || s.pending.Index != r.Index ||
			s.pending.Path != r.Path || (r.Status != "present" && r.Status != "absent") {
			return errors.New("recycle result does not match its request")
		}
	case "apply-selection":
		return s.validateApplySelection(r)
	case "selected-metadata":
		if len(s.selection) == 0 || r.Index != s.selection[0] || s.plans[r.Index].Metadata == nil {
			return errors.New("metadata approval does not match the selected item")
		}
	case "selection-done":
		if len(s.selection) == 0 || r.Index != s.selection[0] {
			return errors.New("selection result does not match its approval")
		}
	case "approved", "apply-batch":
		if r.Type == "apply-batch" && (r.Index <= s.applyThrough || r.Index > len(s.plans)) {
			return errors.New("invalid approval range")
		}
	case "result":
		if r.Index < 0 || r.Index >= len(s.manifest.Items) || r.Auto && r.Index >= len(s.plans) {
			return errors.New("invalid result index")
		}
	case "single-failed", "automatic-failed":
		if r.Index < 0 || r.Index >= len(s.plans) {
			return errors.New("invalid single rename result index")
		}
	case "intent", "undo-intent", "single-intent":
		if r.Move == nil {
			return errors.New("missing recorded move")
		}
	case "metadata-intent", "metadata-undo-intent":
		if r.Transaction == nil {
			return errors.New("missing recorded metadata operation")
		}
	}
	return nil
}
