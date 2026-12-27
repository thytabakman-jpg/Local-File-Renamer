package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSemanticSortWinnerRequiresSupportAndMargin(t *testing.T) {
	q := semanticMember{Folder: "Inbox"}
	cases := []struct {
		scores []semanticFolderScore
		want   bool
	}{
		{[]semanticFolderScore{{Folder: "A", Score: .85, Members: 3}, {Folder: "B", Score: .6, Members: 3}}, true},
		{[]semanticFolderScore{{Folder: "A", Score: .85, Members: 2}, {Folder: "B", Score: .6, Members: 3}}, false},
		{[]semanticFolderScore{{Folder: "A", Score: .85, Members: 3}, {Folder: "B", Score: .82, Members: 3}}, false},
		{[]semanticFolderScore{{Folder: "Inbox", Score: .85, Members: 3}, {Folder: "B", Score: .6, Members: 3}}, false},
		{[]semanticFolderScore{{Folder: "A", Score: .85, Members: 3}}, false},
	}
	for _, c := range cases {
		_, _, got := semanticSortWinner(q, c.scores)
		if got != c.want {
			t.Fatal(c, got)
		}
	}
}

func TestSemanticSorterAddsOnlyReviewableMoves(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(fmt.Sprintf("priorModelFailed=%v", failed), func(t *testing.T) {
			testSemanticSorterAddsOnlyReviewableMoves(t, failed)
		})
	}
}

func testSemanticSorterAddsOnlyReviewableMoves(t *testing.T, failed bool) {
	root, home := t.TempDir(), t.TempDir()
	for _, folder := range []string{"Inbox", "Alpha", "Beta"} {
		if err := os.Mkdir(filepath.Join(root, folder), 0700); err != nil {
			t.Fatal(err)
		}
	}
	query := filepath.Join(root, "Inbox", "Unclassified.txt")
	writeTestFile(t, query, "Query content")
	for _, row := range []struct{ folder, name, text string }{
		{"Alpha", "One.txt", "Alpha content one"}, {"Alpha", "Two.txt", "Alpha content two"}, {"Alpha", "Three.txt", "Alpha content three"},
		{"Beta", "Four.txt", "Beta content four"}, {"Beta", "Five.txt", "Beta content five"}, {"Beta", "Six.txt", "Beta content six"},
	} {
		writeTestFile(t, filepath.Join(root, row.folder, row.name), row.text)
	}
	opts := defaultSettings()
	opts.Cache.KeepRunEvidence = true
	s, err := createSession(context.Background(), home, root, manifest{Preview: true, Partial: true, Settings: &opts, Operation: scanMove})
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	index := -1
	for i, item := range s.manifest.Items {
		if item.Folder {
			if err = s.append(record{Type: "plan", Index: i, Path: item.Path, Decision: "Folder indexed"}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		st, err := fingerprint(item.Path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := os.ReadFile(item.Path)
		if err != nil {
			t.Fatal(err)
		}
		outcome := "Location kept"
		if samePath(item.Path, query) {
			index = i
			outcome = "Needs review"
			if failed {
				outcome = "Analysis failed"
			}
		}
		if err = s.saveRunEvidence(i, st, evidence{Text: string(body)}, decision{Name: filepath.Base(item.Path), Outcome: outcome}); err != nil {
			t.Fatal(err)
		}
		check := inspection{LocationConfirmed: outcome == "Location kept", Text: true}
		if outcome == "Analysis failed" {
			check.AIContribution = "Localized failure message"
			check.LocationModelFailed = true
		}
		if err = s.append(record{Type: "plan", Index: i, Path: item.Path, Stamp: st, Decision: outcome, Inspection: check}); err != nil {
			t.Fatal(err)
		}
	}
	embed := func(_ context.Context, docs []semanticDocument) (map[string]semanticVector, int, int, error) {
		vectors := map[string]semanticVector{}
		for _, d := range docs {
			for _, input := range d.segments {
				n := 0
				if strings.HasPrefix(input, "Beta") {
					n = 1
				}
				vectors[semanticInputKey(input)] = semanticTestVector(n)
			}
		}
		return vectors, 0, len(vectors), nil
	}
	if failed {
		prior := s.plans[index]
		s.plans[index].Inspection.Text = false
		if semanticSortEligible(s, index) {
			t.Fatal("failure without readable text admitted")
		}
		s.plans[index] = prior
		s.plans[index].Inspection.AIContribution = "Analysis failed"
		s.plans[index].Inspection.LocationModelFailed = false
		if semanticSortEligible(s, index) {
			t.Fatal("untyped source or identity failure admitted")
		}
		s.plans[index] = prior
		if semanticAnchorEligible(s, index) {
			t.Fatal("failed assessment admitted as positive anchor")
		}
	}
	p, n, err := semanticSortCandidates(context.Background(), s, embed)
	if err != nil || n != 1 || len(p) != 1 || p[0].query.index != index || !samePath(p[0].target.Folder, filepath.Join(root, "Alpha")) {
		t.Fatalf("unexpected proposal: %+v, %d, %v", p, n, err)
	}
	r, ok := s.semanticMoveRecord(p[0])
	if !ok || r.Move == nil || !samePath(r.Move.To, filepath.Join(root, "Alpha", "Unclassified.txt")) {
		t.Fatal(r, ok)
	}
	if err = s.append(r); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(query); err != nil {
		t.Fatal("semantic preview modified the source", err)
	}
	if _, err = os.Stat(r.Move.To); !os.IsNotExist(err) {
		t.Fatal("semantic preview created the destination", err)
	}
	if _, ok = s.semanticMoveRecord(p[0]); ok {
		t.Fatal("existing proposal was overwritten")
	}
}

func TestSemanticAnchorRequiresPositivePlacementEvidence(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	path := filepath.Join(root, "Reference.txt")
	writeTestFile(t, path, "Reference evidence")
	opts := defaultSettings()
	s, err := createSession(context.Background(), home, root, manifest{Preview: true, Partial: true, Settings: &opts, Operation: scanMove})
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	i := -1
	for j, item := range s.manifest.Items {
		if samePath(item.Path, path) {
			i = j
			break
		}
	}
	if i < 0 || i >= s.fileCount {
		t.Fatal("missing file")
	}
	st, err := fingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	s.plans = make([]record, len(s.manifest.Items))
	base := record{Type: "plan", Index: i, Path: path, Stamp: st, Decision: "Location kept", Inspection: inspection{LocationConfirmed: true}}
	cases := []struct {
		name   string
		change func(*record)
		want   bool
	}{
		{"confirmed", func(*record) {}, true},
		{"legacy or fallback", func(p *record) { p.Inspection.LocationConfirmed = false }, false},
		{"blocked move", func(p *record) { p.Decision = "Move blocked"; p.Note = "Destination unavailable" }, false},
		{"legacy blocked move", func(p *record) { p.Note = "Destination unavailable" }, false},
		{"proposed move", func(p *record) { p.Move = &move{} }, false},
		{"unresolved", func(p *record) { p.Decision = "Needs review" }, false},
		{"stampless", func(p *record) { p.Stamp = stamp{} }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := base
			c.change(&p)
			s.plans[i] = p
			if got := semanticAnchorEligible(s, i); got != c.want {
				t.Fatalf("got %v want %v", got, c.want)
			}
		})
	}
	s.plans[i] = base
	s.excluded[i] = true
	if semanticAnchorEligible(s, i) {
		t.Fatal("excluded anchor")
	}
	delete(s.excluded, i)
	s.outcomes[i] = record{Type: "single-error"}
	if semanticAnchorEligible(s, i) {
		t.Fatal("failed anchor")
	}
}

func TestSemanticReferenceChallenge(t *testing.T) {
	makeDoc := func(id, folder, text string, dim int) semanticDocument {
		return semanticDocument{member: semanticMember{FileID: id, Path: id, Folder: folder, Vectors: []semanticVector{semanticTestVector(dim)}}, segments: []string{text}}
	}
	q := makeDoc("misplaced", "A", "wrong topic", 1)
	docs := []semanticDocument{q, makeDoc("a1", "A", "alpha one", 0), makeDoc("a2", "A", "alpha two", 0), makeDoc("b1", "B", "beta one", 1), makeDoc("b2", "B", "beta two", 1), makeDoc("b3", "B", "beta three", 1)}
	if !semanticReferenceConflict(q, docs) {
		t.Fatal("missed alternative with independent lexical/embedding modality")
	}
	if semanticReferenceConflict(docs[1], docs) {
		t.Fatal("challenged consistent placement")
	}
	// An exact text copy cannot fill the missing third supporting member.
	docs[5].segments = q.segments
	if semanticReferenceConflict(q, docs) {
		t.Fatal("duplicate evidence counted as independent support")
	}
}

func TestRepresentativeSemanticDocumentsPreservesCapAndCoverage(t *testing.T) {
	var docs []semanticDocument
	for i := 0; i < 40; i++ {
		id := fmt.Sprintf("%02d", i)
		docs = append(docs, semanticDocument{member: semanticMember{Path: id, FileID: id, Folder: "A"}, segments: []string{"common topic " + id}})
	}
	docs = append(docs, semanticDocument{member: semanticMember{Path: "zz", FileID: "zz", Folder: "A"}, segments: []string{"unique research mathematics"}}, semanticDocument{member: semanticMember{Path: "zzz", FileID: "zzz", Folder: "A"}, segments: []string{"unique research mathematics"}})
	selected, skipped := representativeSemanticDocuments(docs)
	if len(selected) != 40 || skipped != 2 || selected[39].member.Path != "zz" {
		t.Fatalf("unexpected selection: %d %d %+v", len(selected), skipped, selected)
	}
}

func TestBlockedMoveIsNotConfirmedLocation(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	path := filepath.Join(root, "Reference.txt")
	writeTestFile(t, path, "Reference evidence")
	opts := defaultSettings()
	s, err := createSession(context.Background(), home, root, manifest{Preview: true, Partial: true, Settings: &opts, Operation: scanMove})
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	i := -1
	for j, item := range s.manifest.Items {
		if samePath(item.Path, path) {
			i = j
			break
		}
	}
	if i < 0 {
		t.Fatal("missing file")
	}
	st, err := fingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	d := decision{Folder: t.TempDir(), Inspection: inspection{LocationConfirmed: true}}
	r := s.buildMoveSuggestion(i, d, st, false)
	if r.Decision != "Move blocked" || r.Inspection.LocationConfirmed || r.Move != nil || s.moveFailure(r) == "" {
		t.Fatalf("blocked move lost its distinct status: %+v", r)
	}
	legacy := r
	legacy.Decision = "Location kept"
	if s.moveFailure(legacy) == "" {
		t.Fatal("legacy failure receipt lost")
	}
}
