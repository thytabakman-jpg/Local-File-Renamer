package semantic

import (
	"math"
	"strings"
	"testing"
)

func TestReviewPolicyDispositions(t *testing.T) {
	policy := ReviewPolicy{Minimum: .65, Margin: .08, Support: 3}
	query := Member{Folder: "Inbox"}
	good := []FolderScore{{Folder: "Alpha", Score: .88, Members: 3}, {Folder: "Beta", Score: .65, Members: 3}}
	for _, c := range []struct {
		name     string
		scores   []FolderScore
		lexical  *LexicalEvidence
		want     string
		proposed bool
	}{
		{"no alternatives", nil, nil, "insufficient alternatives", false},
		{"invalid", []FolderScore{{Score: math.NaN()}, {Score: .5}}, nil, "invalid scores", false},
		{"current", []FolderScore{{Folder: "INBOX", Score: .88, Members: 3}, good[1]}, nil, "current location preferred", false},
		{"support", []FolderScore{{Folder: "Alpha", Score: .88, Members: 2}, good[1]}, nil, "insufficient distinct witnesses", false},
		{"margin", []FolderScore{{Folder: "Alpha", Score: .70, Members: 3}, good[1]}, nil, "weak or ambiguous semantic evidence", false},
		{"semantic", good, nil, "semantic evidence", true},
		{"conflict", good, &LexicalEvidence{Current: LexicalMatch{Path: "Inbox", Score: 8}}, "conflicting saved folder evidence", false},
		{"corroborated", good, &LexicalEvidence{Alternatives: []LexicalMatch{{Path: "ALPHA", Score: 7}}}, "corroborated folder evidence", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := policy.Evaluate(query, c.scores, c.lexical, strings.EqualFold)
			if d.Disposition != c.want || d.Proposed() != c.proposed {
				t.Fatalf("got %+v, want %s / %v", d, c.want, c.proposed)
			}
		})
	}
}

func TestReviewRejectsMalformedFullRanking(t *testing.T) {
	p := ReviewPolicy{Minimum: .65, Margin: .08, Support: 3}
	q := Member{Folder: "Inbox"}
	a := FolderScore{Folder: "A", Score: .9, Members: 3}
	b := FolderScore{Folder: "B", Score: .7, Members: 3}
	for _, scores := range [][]FolderScore{{a, b, {Folder: "C", Score: .95, Members: 3}}, {a, b, {Folder: "C", Score: math.NaN(), Members: 3}}, {a, b, {Folder: "B", Score: .5, Members: 3}}, {a, {Folder: "a", Score: .7, Members: 3}}, {a, {Folder: "B", Score: .7, Members: 0}}} {
		if d := p.Evaluate(q, scores, nil, strings.EqualFold); d.Disposition != "invalid scores" || d.Proposed() {
			t.Fatal(d, scores)
		}
	}
}
