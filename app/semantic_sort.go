package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// Review heuristics, not calibrated probabilities. Never authorize a move.
const semanticSortMinMembers = 3
const semanticSortMinScore = 0.65
const semanticSortMinMargin = 0.08
const semanticSortMaxFiles = 2000
const semanticSortMaxQueries = 500

// Use the existing query ceiling for a separate bounded witness challenge.
const semanticSortMaxReferenceChecks = semanticSortMaxQueries

type semanticSortProposal struct {
	query     semanticDocument
	target    semanticFolderScore
	runnerUp  float64
	basis     string
	witnesses []semanticDocument
}

// Saved runs without the explicit positive marker are not admitted as anchors.
// This is a conservative evidence gate, not a proof of placement correctness.
func semanticAnchorEligible(s *session, i int) bool {
	if i < 0 || i >= s.fileCount || i >= len(s.plans) || i >= len(s.manifest.Items) || s.excluded[i] || s.autoCompleted[i] {
		return false
	}
	p := s.plans[i]
	return p.Decision == "Location kept" && p.Inspection.LocationConfirmed && p.Move == nil &&
		p.Note == "" && p.Stamp.ID != "" && !s.manifest.Items[i].Skip && !s.manifest.Items[i].Folder &&
		s.outcomes[i].Type == ""
}

func semanticSortEligible(s *session, i int) bool {
	if i < s.applyThrough || i >= s.fileCount || i >= len(s.plans) || s.excluded[i] || s.autoCompleted[i] {
		return false
	}
	p := s.plans[i]
	// A failed generative assessment can leave usable text. The explicitly
	// requested embedding route may then help without repeating that model.
	// Source/identity failures and non-text cases are not admitted this way.
	unresolved := p.Decision == "Needs review" || p.Decision == "Analysis failed" &&
		p.Inspection.AIContribution == "Analysis failed" && p.Inspection.Text && !p.Inspection.LocationConfirmed
	return p.Type == "plan" && p.Move == nil && unresolved && p.Stamp.ID != "" &&
		!s.manifest.Items[i].Skip && !s.manifest.Items[i].Folder && s.outcomes[i].Type == ""
}

// Reuse the frozen embedding pool, but leave the reference itself and exact
// evidence copies out. A strong alternate folder is a counterexample to using
// the reference uncritically. No counterexample is not proof of correctness.
func semanticReferenceConflict(reference semanticDocument, admitted []semanticDocument) bool {
	var others []semanticMember
	signature := strings.Join(reference.segments, "\x00")
	for _, m := range admitted {
		if m.member.FileID == reference.member.FileID || strings.Join(m.segments, "\x00") == signature {
			continue
		}
		others = append(others, m.member)
	}
	scores := rankSemanticFolders(reference.member, others)
	return defaultSemanticReviewPolicy().evaluate(reference.member, scores, nil).proposed()
}

// Use the saved opted-in evidence. Collect and embed once for all unresolved
// rows; preserve ordinary lexical and generative proposals.
func semanticSortCandidates(ctx context.Context, s *session,
	embed func(context.Context, []semanticDocument) (map[string]semanticVector, int, int, error)) ([]semanticSortProposal, int, error) {
	return semanticSortCandidatesWithDiagnostics(ctx, s, embed, map[string]int{})
}

func semanticSortCandidatesWithDiagnostics(ctx context.Context, s *session,
	embed func(context.Context, []semanticDocument) (map[string]semanticVector, int, int, error), deferrals map[string]int) ([]semanticSortProposal, int, error) {
	if err := checkLocalDataDirectory(s.evidenceDir(), false); err != nil {
		return nil, 0, errors.New("Saved searchable evidence is unavailable; enable it and run Sorter again")
	}
	if s.fileCount > semanticSortMaxFiles {
		return nil, 0, fmt.Errorf("Semantic refinement is limited to %d file entries per run; narrow the scan scope", semanticSortMaxFiles)
	}
	var documents []semanticDocument
	queryCount := 0
	for i := 0; i < s.fileCount; i++ {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		d, state := s.semanticDocumentAt(i)
		if state != "" {
			continue
		}
		if semanticSortEligible(s, i) {
			queryCount++
		}
		documents = append(documents, d)
	}
	if queryCount == 0 {
		return nil, 0, nil
	}
	if queryCount > semanticSortMaxQueries {
		return nil, queryCount, fmt.Errorf("More than %d unresolved files have saved text; narrow the scan scope", semanticSortMaxQueries)
	}
	// Only files whose ordinary assessment kept their location support
	// the reference profiles. Unresolved or proposed moves are not anchors.
	var anchors []semanticDocument
	for _, d := range documents {
		if semanticAnchorEligible(s, d.index) {
			anchors = append(anchors, d)
		}
	}
	profiles, _ := representativeSemanticDocuments(anchors)
	folders := map[string]bool{}
	for _, d := range profiles {
		folders[d.member.Folder] = true
	}
	if len(folders) < 2 {
		deferrals["insufficient positively supported reference folders"] += queryCount
		return nil, queryCount, nil
	}
	docs := append([]semanticDocument(nil), profiles...)
	for _, d := range documents {
		if semanticSortEligible(s, d.index) {
			docs = append(docs, d)
		}
	}
	vectors, _, _, err := embed(ctx, docs)
	if err != nil {
		return nil, queryCount, err
	}
	fill := func(d semanticDocument) (semanticDocument, bool) { return admitSemanticVectors(s, d, vectors) }
	var admitted []semanticDocument
	for _, d := range profiles {
		if m, ok := fill(d); ok {
			admitted = append(admitted, m)
		}
	}
	var proposals []semanticSortProposal
	referenceChecks := map[int]bool{}
	for _, d := range documents {
		if err := ctx.Err(); err != nil {
			return nil, queryCount, err
		}
		if !semanticSortEligible(s, d.index) {
			continue
		}
		q, ok := fill(d)
		if !ok {
			deferrals["stale or unavailable evidence"]++
			continue
		}
		var members []semanticMember
		witnessByPath := map[string]semanticDocument{}
		for _, m := range admitted {
			if m.member.FileID == q.member.FileID || strings.Join(m.segments, "\x00") == strings.Join(q.segments, "\x00") {
				continue
			}
			members = append(members, m.member)
			witnessByPath[m.member.Path] = m
		}
		scores := rankSemanticFolders(q.member, members)
		assessment := defaultSemanticReviewPolicy().evaluate(q.member, scores, s.plans[d.index].Inspection.Location)
		if !assessment.proposed() {
			deferrals[assessment.disposition]++
			continue
		}
		p := semanticSortProposal{query: q, target: assessment.best, runnerUp: assessment.runner, basis: assessment.disposition}
		blocked := ""
		for _, score := range scores[:2] {
			for _, path := range score.Witnesses {
				if err := ctx.Err(); err != nil {
					return nil, queryCount, err
				}
				w, exists := witnessByPath[path]
				if !exists || !semanticAnchorEligible(s, w.index) || !semanticDocumentCurrent(s, w) {
					blocked = "stale or unavailable evidence"
					break
				}
				conflict, checked := referenceChecks[w.index]
				if !checked {
					if len(referenceChecks) >= semanticSortMaxReferenceChecks {
						blocked = "reference audit budget exhausted"
						break
					}
					conflict = semanticReferenceConflict(w, admitted)
					referenceChecks[w.index] = conflict
				}
				if conflict {
					blocked = "conflicting reference placement"
					break
				}
				p.witnesses = append(p.witnesses, w)
			}
			if blocked != "" {
				break
			}
		}
		if blocked != "" {
			deferrals[blocked]++
			continue
		}
		proposals = append(proposals, p)
	}
	return proposals, queryCount, nil
}

func (s *session) semanticMoveRecord(p semanticSortProposal) (record, bool) {
	i := p.query.index
	if !semanticSortEligible(s, i) || !semanticDocumentCurrent(s, p.query) {
		return record{}, false
	}
	for _, w := range p.witnesses {
		if !semanticAnchorEligible(s, w.index) || !semanticDocumentCurrent(s, w) {
			return record{}, false
		}
	}
	prior := s.plans[i]
	if prior.Stamp != p.query.stamp || !within(s.manifest.Root, p.target.Folder) {
		return record{}, false
	}
	inScope := samePath(s.manifest.Root, p.target.Folder)
	for _, item := range s.manifest.Items {
		if item.Folder && !item.Skip && samePath(item.Path, p.target.Folder) {
			inScope = true
			break
		}
	}
	if !inScope {
		return record{}, false
	}
	check := prior.Inspection
	check.AIContribution = joinNote(check.AIContribution, p.basis)
	reason := fmt.Sprintf("Semantic review suggestion: %s scored %.3f versus %.3f for the next folder; %d distinct destination members. No strong alternative was found in the bounded reference challenge; review before applying, because similarity is not destination correctness.", filepath.Base(p.target.Folder), p.target.Score, p.runnerUp, p.target.Members)
	d := decision{Name: filepath.Base(prior.Path), Folder: p.target.Folder, Kind: prior.Kind, Note: prior.Note, Reason: joinNote(prior.Reason, reason), Inspection: check}
	r := s.buildMoveSuggestion(i, d, p.query.stamp, true)
	if r.Move == nil || r.Move.NewFolder {
		return record{}, false
	}
	return r, true
}

func (a *application) startSemanticSort(job string, revision uint64) error {
	ctx, s, opts, err := a.beginSemanticWork("semantic-sort", job, func(s *session) error {
		checked, err := a.editable(job, revision)
		if err != nil {
			return err
		}
		if checked != s || s.manifest.Operation != scanMove || len(s.plans) != len(s.manifest.Items) || len(s.moves) != 0 || s.applyThrough != 0 {
			return errors.New("Select a completed Sorter preview before applying or undoing moves")
		}
		if !s.settings().Cache.KeepRunEvidence {
			return errors.New("Enable Keep searchable sampled evidence in Settings, save the profile and run Sorter again")
		}
		return nil
	})
	if err != nil {
		return err
	}
	go func() {
		a.chat.closeModel()
		deferrals := map[string]int{}
		proposals, count, err := semanticSortCandidatesWithDiagnostics(ctx, s, func(ctx context.Context, docs []semanticDocument) (map[string]semanticVector, int, int, error) {
			return a.embedSemanticDocuments(ctx, opts, s, docs)
		}, deferrals)
		added := 0
		if err == nil {
			a.mu.Lock()
			for _, p := range proposals {
				if err = ctx.Err(); err != nil {
					break
				}
				if r, ok := s.semanticMoveRecord(p); ok {
					if err = s.append(r); err != nil {
						break
					}
					added++
				} else {
					deferrals["proposal no longer admissible"]++
				}
			}
			a.mu.Unlock()
		}
		message := ""
		if err == nil {
			message = fmt.Sprintf("Semantic refinement reviewed %d unresolved files and added %d move suggestions. No files were moved.", count, added)
			if detail := summarizeFolderDeferrals(deferrals); detail != "" {
				message += " Deferred: " + detail + "."
			}
		}
		a.finishSemanticWork(err, message)
	}()
	return nil
}
