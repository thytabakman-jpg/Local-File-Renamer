package main

import (
	"path/filepath"
	"strings"
)

func recordSuggestion(s *session, i int, d decision, st stamp) error {
	if st.ID != "" && photoExtension(s.manifest.Items[i].Path) {
		d = s.versionImage(i, d)
	}
	return s.append(buildSuggestion(s, i, d, st, false))
}

func buildSuggestion(s *session, i int, d decision, st stamp, revision bool) record {
	item := s.manifest.Items[i]
	if s.manifest.Operation == scanMove {
		return s.buildMoveSuggestion(i, d, st, revision)
	}
	parent := filepath.Dir(item.Path)
	name := d.Name
	if name == "" || name == "." || name == ".." || name != filepath.Base(name) {
		name = filepath.Base(item.Path)
	}
	if d.Name != "" && !revision && item.Folder {
		name = s.namingRules().cleanName(name, true)
	}
	if name != filepath.Base(item.Path) && !validProposedName(name, filepath.Base(item.Path), item.Folder) {
		name = filepath.Base(item.Path)
		d.Note = joinNote(d.Note, "The proposed filename is invalid or too long")
	}
	available := func(from, to string) error {
		if revision && s.plans[i].Move != nil && strings.EqualFold(s.plans[i].Move.To, to) {
			return nameAvailable(from, to)
		}
		return s.availableForPlan(from, to)
	}
	var mv *move
	if !item.Folder && d.Folder != "" && d.Folder != parent {
		proposed := move{From: item.Path, To: filepath.Join(d.Folder, name), Stamp: st}
		if err := s.validateMoveParents(proposed); err != nil {
			d.Note = joinNote(d.Note, err.Error())
		} else if err := available(proposed.From, proposed.To); err != nil {
			d.Note = joinNote(d.Note, err.Error())
		} else {
			source, sourceErr := fingerprint(parent)
			target, targetErr := fingerprint(d.Folder)
			if sourceErr != nil || targetErr != nil || !source.Dir || !target.Dir {
				d.Note = joinNote(d.Note, "Could not confirm both folders for this move")
			} else {
				proposed.SourceParent, proposed.TargetParent = source.ID, target.ID
				mv = &proposed
			}
		}
	}
	if mv == nil && name != filepath.Base(item.Path) {
		to := filepath.Join(parent, name)
		if err := available(item.Path, to); err != nil {
			d.Note = joinNote(d.Note, err.Error())
		} else {
			mv = &move{From: item.Path, To: to, Stamp: st}
		}
	}
	auto := mv != nil && d.Folder == "" && d.Strict && d.AutoEvidence && !d.Unknown && d.Note == "" &&
		!placeholder.MatchString(name) && (d.ReplaceDownloadID || len(removedDetails(filepath.Base(item.Path), name)) == 0)
	if d.Outcome == "" {
		switch {
		case st.ID == "":
			d.Outcome = "Skipped"
		case mv != nil:
			d.Outcome = "Rename proposed"
		default:
			d.Outcome = "Insufficient evidence"
		}
	}
	if mv == nil && (d.Outcome == "Cleanup proposed" || d.Outcome == "Rename proposed") {
		d.Outcome = "Needs review"
	}
	recordType := "plan"
	if revision {
		recordType, auto = "plan-revision", false
	}
	return record{Type: recordType, Index: i, Path: item.Path, Note: d.Note, Move: mv, Kind: d.Kind, Decision: d.Outcome, Reason: d.Reason,
		Inspection: d.Inspection, Unknown: d.Unknown, Metadata: d.Metadata, Stamp: st, Auto: auto, AutoValidated: auto,
		Rough: auto && photoExtension(item.Path) && imageSubject(baseName(filepath.Base(item.Path))) == ""}
}
