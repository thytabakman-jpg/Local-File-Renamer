package semantic

import "math"

// ReviewPolicy compares admitted evidence without authorizing filesystem changes.
// The caller owns path identity, evidence admission, and proposal approval.
type ReviewPolicy struct {
	Minimum float64
	Margin  float64
	Support int
}

type LexicalMatch struct {
	Path  string
	Score int
}

type LexicalEvidence struct {
	Current      LexicalMatch
	Alternatives []LexicalMatch
}

type ReviewDecision struct {
	Best        FolderScore
	Runner      float64
	Disposition string
}

func (p ReviewPolicy) Evaluate(query Member, scores []FolderScore, lexical *LexicalEvidence, samePath func(string, string) bool) ReviewDecision {
	d := ReviewDecision{Disposition: "insufficient alternatives"}
	if samePath == nil || math.IsNaN(p.Minimum) || math.IsInf(p.Minimum, 0) || p.Minimum < -1 || p.Minimum > 1 ||
		math.IsNaN(p.Margin) || math.IsInf(p.Margin, 0) || p.Margin <= 0 || p.Margin > 2 || p.Support < 1 {
		d.Disposition = "invalid scores"
		return d
	}
	if len(scores) < 2 {
		return d
	}
	d.Best, d.Runner = scores[0], scores[1].Score
	for i, score := range scores {
		if score.Folder == "" || score.Members < 1 || math.IsNaN(score.Score) || math.IsInf(score.Score, 0) || score.Score < -1 || score.Score > 1 || (i > 0 && scores[i-1].Score < score.Score) {
			d.Disposition = "invalid scores"
			return d
		}
		for _, prior := range scores[:i] {
			if samePath(prior.Folder, score.Folder) {
				d.Disposition = "invalid scores"
				return d
			}
		}
	}
	switch {
	case samePath(d.Best.Folder, scores[1].Folder):
		d.Disposition = "invalid scores"
	case samePath(d.Best.Folder, query.Folder):
		d.Disposition = "current location preferred"
	case d.Best.Members < p.Support:
		d.Disposition = "insufficient distinct witnesses"
	case d.Best.Score < p.Minimum || d.Best.Score-d.Runner < p.Margin:
		d.Disposition = "weak or ambiguous semantic evidence"
	default:
		d.Disposition = "semantic evidence"
		if lexical != nil {
			// Saved lexical/model-assisted evidence has its own ordinal scoring.
			// A competing folder with meaningful evidence cannot be silently
			// overridden. Matching evidence is explanatory, not authorization.
			candidates := append([]LexicalMatch{lexical.Current}, lexical.Alternatives...)
			strongest := 0
			supported := 0
			for _, c := range candidates {
				if c.Path == "" {
					continue
				}
				if samePath(c.Path, d.Best.Folder) {
					supported = max(supported, c.Score)
				} else {
					strongest = max(strongest, c.Score)
				}
			}
			if strongest >= 5 && strongest >= supported+2 {
				d.Disposition = "conflicting saved folder evidence"
			} else if supported >= 5 && supported >= strongest+2 {
				d.Disposition = "corroborated folder evidence"
			}
		}
	}
	return d
}

func (d ReviewDecision) Proposed() bool {
	return d.Disposition == "semantic evidence" || d.Disposition == "corroborated folder evidence"
}
