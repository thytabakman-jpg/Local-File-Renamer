package main

import (
	"context"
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
		}
		if err = s.saveRunEvidence(i, st, evidence{Text: string(body)}, decision{Name: filepath.Base(item.Path), Outcome: outcome}); err != nil {
			t.Fatal(err)
		}
		if err = s.append(record{Type: "plan", Index: i, Path: item.Path, Stamp: st, Decision: outcome}); err != nil {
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
