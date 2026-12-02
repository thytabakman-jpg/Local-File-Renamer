package main

import (
	"errors"
	"fmt"
	"slices"
)

func (a *application) prepareChatApproval(v view, plan chatPlan) (*chatApproval, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.s
	if s == nil || a.v.Busy || a.v.Job != v.Job || a.v.Revision != v.Revision {
		return nil, errors.New("Review the current run before making changes")
	}
	p := &chatApproval{Token: token(), job: v.Job, revision: v.Revision}
	if plan.Action == "undo" {
		if v.UndoLeft == 0 {
			return nil, errors.New("There are no changes to undo for this run")
		}
		p.undo, p.Label = true, "Undo changes in this run"
		return p, nil
	}
	if v.PreviewOnly || v.Phase != "preview" && v.Phase != "paused" {
		return nil, errors.New("The selected run is unavailable for applying changes")
	}
	if len(plan.Indices) == 0 || len(plan.Indices) > 100 {
		return nil, errors.New("Specify the proposal numbers to apply")
	}
	seen := make(map[int]bool, len(plan.Indices))
	for _, i := range plan.Indices {
		if i < s.applyThrough || i >= s.reviewEnd() || seen[i] || !s.reviewable(s.plans[i]) {
			return nil, errors.New("Some proposal numbers are no longer available. Ask to see the latest proposals.")
		}
		seen[i] = true
		row := s.plans[i]
		proposal := proposalRow{Index: i, From: s.currentPath(row.Path, i), Note: row.Note, Metadata: row.Metadata}
		if row.Move != nil && !s.autoCompleted[i] {
			proposal.To = row.Move.To
		}
		p.proposals = append(p.proposals, proposal)
	}
	p.Label = fmt.Sprintf("Apply %d selected proposal(s)", len(plan.Indices))
	p.indices = slices.Clone(plan.Indices)
	return p, nil
}

func (a *application) approveChat(key string) error {
	c := &a.chat
	if !c.turn.TryLock() {
		return errors.New("Wait for the current chat message")
	}
	defer c.turn.Unlock()
	p := c.pending
	if p == nil || key == "" || p.Token != key {
		return errors.New("That chat selection expired. Review the current proposals first.")
	}
	if p.undo {
		if err := a.undoJobRevision(p.job, &p.revision); err != nil {
			return err
		}
	} else if err := a.applySelected(p.job, p.revision, p.indices, false); err != nil {
		return err
	}
	c.pending = nil
	c.history = append(c.history, "User approved: "+p.Label)
	return nil
}
