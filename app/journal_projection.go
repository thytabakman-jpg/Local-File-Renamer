package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

func (s *session) countFileAssessment(r record, increment int) {
	if r.Index >= s.fileCount {
		return
	}
	switch planOutcome(r) {
	case "Skipped":
		s.filesSkipped += increment
	case "Not assessed":
		s.filesNotAssessed += increment
	case "Analysis failed":
	case "Name verified":
		s.filesVerified += increment
		s.filesKept += increment
		s.filesAssessed += increment
	case "Kept existing name", "Name kept by operator", "Name kept by preference", "Location kept":
		s.filesKept += increment
		s.filesAssessed += increment
	default:
		s.filesAssessed += increment
	}
}

func (s *session) accept(r record) {
	if !r.At.IsZero() {
		s.clockLast = r.At
	}
	if (r.Type == "result" || r.Type == "single-error" || r.Type == "single-failed" || r.Type == "automatic-failed") && s.outcomes != nil {
		s.outcomes[r.Index] = r
	}

	switch r.Type {
	case "scan-start", "scan-stop":
		s.clock = r.Clock
		s.operationError = r.Note
	case "operation-error":
		s.operationError = r.Note
	case "scan-mode":
		s.partial = r.Partial
	case "image-refinement", "plan-revision":
		s.acceptPlanRevision(r)
	case "plan":
		s.countFileAssessment(r, 1)
		s.plans = append(s.plans, r)
		s.planRevision++
		s.planVersions = append(s.planVersions, s.planRevision)
		s.indexPlan(r)
	case "apply-selection":
		s.acceptApplySelection(r)
	case "selection-done":
		s.selection = s.selection[1:]
	case "selected-metadata":
		s.metadataPlans = append(s.metadataPlans, s.plans[r.Index])
	case "approved", "apply-batch":
		s.acceptBatchApproval(r)
	case "advance":
		s.index = r.Index + 1
	case "intent", "undo-intent", "single-intent", "metadata-intent", "metadata-undo-intent":
		s.planRevision++
		s.pending = &r
	case "recycle-intent":
		// Exact duplicate plans retain their original revision during retry.
		s.pending = &r
	case "exact-batch-approved":
		s.acceptExactBatchApproval(r)
	case "recycle-result":
		s.acceptRecycleResult(r)
	case "plan-auto-blocked":
		s.pending = nil
		s.flags = append(s.flags, r)
	case "automatic-failed":
		s.autoHeld[r.Index] = true
		s.flags = append(s.flags, r)
		s.pending = nil
	case "single-failed":
		if s.pending != nil && s.pending.Type == "single-intent" && s.pending.Index == r.Index {
			s.pending = nil
		}
	case "result":
		s.acceptRenameResult(r)
	case "metadata-result":
		s.planRevision++
		s.pending = nil
		s.metadataIndex++
		if r.Transaction != nil {
			s.repaired = append(s.repaired, r)
		}
		if r.Note != "" {
			s.flags = append(s.flags, r)
		}
	case "metadata-undo-result":
		s.planRevision++
		s.pending = nil
		s.metadataUndone++
		s.restoredStamps[r.Index] = r.Stamp
	case "undo-result":
		s.planRevision++
		s.pending = nil
		s.undoCount++
	case "undo-failed":
		s.planRevision++
		s.pending = nil
		s.undoFailures++
	}
}

func (s *session) acceptPlanRevision(r record) {
	if r.Type == "image-refinement" {
		delete(s.autoCompleted, r.Index)
	}
	s.countFileAssessment(s.plans[r.Index], -1)
	s.countFileAssessment(r, 1)
	s.plans[r.Index] = r
	delete(s.outcomes, r.Index)
	s.planRevision++
	s.planVersions[r.Index] = s.planRevision
	s.reindexPlans()
}

func (s *session) acceptApplySelection(r record) {
	for _, override := range r.MoveOverrides {
		plan := &s.plans[override.Index]
		move := override.Move
		plan.Move = &move
		plan.Reason = "The operator approved a different destination folder"
		s.planRevision++
		s.planVersions[override.Index] = s.planRevision
	}
	if len(r.MoveOverrides) != 0 {
		s.reindexPlans()
	}
	s.selection = append([]int(nil), r.Selection...)
}

func (s *session) acceptBatchApproval(r record) {
	s.planRevision++
	end := r.Index
	if r.Type == "approved" { // Releases 2.0 and 2.1 saved a single full-run approval.
		end = len(s.plans)
	}
	for _, i := range r.Excluded {
		s.excluded[i] = true
	}
	for _, plan := range s.plans[s.applyThrough:end] {
		if plan.Metadata != nil && !s.excluded[plan.Index] {
			s.metadataPlans = append(s.metadataPlans, plan)
		}
	}
	s.applyThrough = end
}

func (s *session) acceptExactBatchApproval(r record) {
	if s.exactBatches == nil {
		s.exactBatches = make(map[string]*exactRecycleBatch)
		s.batchRecycled = make(map[string]map[int]bool)
	}
	r.ExactBatch.approvedCopies = make(map[int]bool)
	for _, group := range r.ExactBatch.Groups {
		for _, index := range group.Indices {
			r.ExactBatch.approvedCopies[index] = true
		}
	}
	s.exactBatches[r.ExactBatch.ID] = r.ExactBatch
	s.batchRecycled[r.ExactBatch.ID] = make(map[int]bool)
}

func (s *session) acceptRecycleResult(r record) {
	batchID := s.pending.BatchID
	s.pending = nil
	s.planRevision++
	s.planVersions[r.Index] = s.planRevision
	if r.Status == "present" {
		if s.recycleErrors == nil {
			s.recycleErrors = make(map[int]bool)
		}
		s.recycleErrors[r.Index] = true
	}
	if r.Status == "absent" {
		delete(s.recycleErrors, r.Index)
		if batchID != "" {
			s.batchRecycled[batchID][r.Index] = true
		}
		s.recycled++
		plan := s.plans[r.Index]
		s.countFileAssessment(plan, -1)
		plan.Move, plan.Metadata = nil, nil
		plan.Digest, plan.TextDigest = "", ""
		plan.Note, plan.Decision, plan.Reason = "", removedFlaggedFile, "The file is no longer in the scanned folder after a Recycle Bin request"
		plan.Auto, plan.AutoValidated, plan.Unknown = false, false, false
		s.countFileAssessment(plan, 1)
		s.plans[r.Index] = plan
		delete(s.outcomes, r.Index)
		if s.manifest.Operation != scanDuplicates {
			s.reindexPlans()
		}
	}
}

func (s *session) acceptRenameResult(r record) {
	if r.Move != nil && s.automaticMoves != nil && r.Auto && s.pending != nil && s.pending.Type == "intent" {
		reason := "Matched the automatic naming rules"
		if r.Index < len(s.plans) && s.plans[r.Index].Reason != "" {
			reason = s.plans[r.Index].Reason
		}
		s.automaticMoves[r.Index] = indexedMove{move: *r.Move, position: len(s.moves), reason: reason}
	}
	s.planRevision++
	if r.Index < len(s.planVersions) {
		s.planVersions[r.Index] = s.planRevision
	}
	s.pending = nil
	if r.Auto {
		s.autoCompleted[r.Index] = true
	} else if r.Index >= s.index {
		s.index = r.Index + 1
	}
	if r.Index >= 0 && r.Index < len(s.plans) && s.plans[r.Index].Note != "" {
		s.resolvedPlanFlags++
	}
	switch r.Status {
	case "renamed":
		s.renamed++
	case "moved":
		s.renamed++
		s.moved++
	case "kept":
		s.kept++
	case "skipped":
		s.skipped++
	}
	if r.Note != "" {
		s.flags = append(s.flags, r)
	}
	if r.Move != nil {
		im := indexedMove{move: *r.Move, position: len(s.moves)}
		s.byItem[r.Index] = im
		s.moveIndexByTarget[r.Move.To] = r.Index
		if r.Move.Stamp.Dir {
			s.folderByPath[r.Move.From] = im
		}
		s.moves = append(s.moves, *r.Move)
	}
}

func (s *session) namingRules() namingRules { return s.settings().Naming }

func (s *session) indexPlan(r record) {
	if r.Note != "" {
		s.planFlags = append(s.planFlags, r)
	}
	if r.Move != nil {
		s.proposedNames[r.Move.From] = r.Move.To
		s.proposedTargets[strings.ToLower(r.Move.To)] = true
		parent := filepath.Dir(r.Path)
		s.plansByParent[parent] = append(s.plansByParent[parent], r)
		if target := filepath.Dir(r.Move.To); parent != target {
			s.relocationParents[parent] = true
			s.relocationParents[target] = true
		}
	}
}

func (s *session) reindexPlans() {
	s.planFlags = nil
	clear(s.proposedNames)
	clear(s.proposedTargets)
	clear(s.plansByParent)
	clear(s.relocationParents)
	for _, plan := range s.plans {
		s.indexPlan(plan)
	}
}

func (s *session) reviewEnd() int {
	if len(s.plans) == len(s.manifest.Items) {
		return len(s.plans)
	}
	return min(len(s.plans), s.fileCount)
}

func (s *session) reviewable(plan record) bool {
	return plan.Metadata != nil && !s.metadataApproved(plan.Index) || plan.Move != nil && !s.autoCompleted[plan.Index]
}

func (s *session) reviewCount() int {
	count := 0
	for i := s.applyThrough; i < s.reviewEnd(); i++ {
		if s.reviewable(s.plans[i]) {
			count++
		}
	}
	return count
}

func (s *session) applyPending() bool {
	return len(s.selection) > 0 || s.index < s.applyThrough || s.metadataIndex < len(s.metadataPlans)
}

func (s *session) automaticRenamePending() bool {
	if n := len(s.plans); s.manifest.Auto && n > 0 {
		plan := s.plans[n-1]
		return s.canAutoApply(plan)
	}
	return false
}

func (s *session) liveFlags() []record {
	rows := make([]record, 0, 100)
	for i := len(s.planFlags) - 1; i >= 0 && len(rows) < 100; i-- {
		plan := s.planFlags[i]
		if plan.Index >= s.index && !s.autoCompleted[plan.Index] {
			rows = append(rows, plan)
		}
	}
	return rows
}

func (s *session) flagRows() []record {
	resolved := s.index
	flags := append([]record(nil), s.flags...)
	for _, r := range s.planFlags {
		if r.Index >= resolved && !s.autoCompleted[r.Index] {
			flags = append(flags, r)
		}
	}
	return flags
}

func (s *session) availableForPlan(from, to string) error {
	if s.proposedTargets[strings.ToLower(to)] {
		return fmt.Errorf("Proposed name conflict: %s", filepath.Base(to))
	}
	return nameAvailable(from, to)
}

func (s *session) canRefine(index int) bool {
	return index >= s.applyThrough && index >= 0 && index < len(s.plans) && s.plans[index].Rough &&
		s.autoCompleted[index] && s.byItem[index].move.To != "" && s.undoCount == 0
}

func (s *session) currentPath(path string, index int) string {
	active := len(s.moves) - s.undoCount
	if im, ok := s.byItem[index]; ok {
		path = im.move.To
		for position := im.position; position >= active; position-- {
			if candidate := s.moves[position]; candidate.To == path {
				path = candidate.From
			}
		}
	}
	for p := filepath.Dir(path); p != s.manifest.Root && p != filepath.Dir(p); p = filepath.Dir(p) {
		if im, ok := s.folderByPath[p]; ok && im.position < active {
			path = im.move.To + strings.TrimPrefix(path, p)
		}
	}
	return path
}
