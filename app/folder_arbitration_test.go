package main

import "testing"

func TestFolderArbitrationSeparatesEvidenceAndAbstains(t *testing.T) {
	q := semanticMember{Folder: "Inbox"}
	scores := []semanticFolderScore{{Folder: "Alpha", Score: .88, Members: 3}, {Folder: "Beta", Score: .65, Members: 3}}
	p := defaultSemanticReviewPolicy()
	for _, c := range []struct {
		e        *locationEvidence
		want     string
		proposed bool
	}{
		{nil, "semantic evidence", true},
		{&locationEvidence{Current: folderMatch{Path: "Inbox", Score: 8}, Alternatives: []folderMatch{{Path: "Alpha", Score: 4}}}, "conflicting saved folder evidence", false},
		{&locationEvidence{Alternatives: []folderMatch{{Path: "Beta", Score: 7}, {Path: "Alpha", Score: 2}}}, "conflicting saved folder evidence", false},
		{&locationEvidence{Alternatives: []folderMatch{{Path: "Alpha", Score: 7}, {Path: "Beta", Score: 3}}}, "corroborated folder evidence", true},
		{&locationEvidence{Alternatives: []folderMatch{{Path: "Beta", Score: 3}}}, "semantic evidence", true},
	} {
		got := p.evaluate(q, scores, c.e)
		if got.disposition != c.want || got.proposed() != c.proposed {
			t.Fatal(got, c)
		}
	}
}
