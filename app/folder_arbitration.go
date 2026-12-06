package main

import (
	"localrenamer/internal/semantic"
	"strconv"
	"strings"
)

// Evidence arbitration is deliberately conservative. Lexical and embedding
// scores have different meanings; never average their raw numeric values.
// These thresholds are provisional review gates, not correctness probabilities.
type semanticReviewPolicy struct {
	minimum float64
	margin  float64
	support int
}

func defaultSemanticReviewPolicy() semanticReviewPolicy {
	return semanticReviewPolicy{semanticSortMinScore, semanticSortMinMargin, semanticSortMinMembers}
}

type folderArbitration struct {
	best        semanticFolderScore
	runner      float64
	disposition string
}

func (p semanticReviewPolicy) evaluate(query semanticMember, scores []semanticFolderScore, lexical *locationEvidence) folderArbitration {
	var admitted *semantic.LexicalEvidence
	if lexical != nil {
		admitted = &semantic.LexicalEvidence{
			Current: semantic.LexicalMatch{Path: lexical.Current.Path, Score: lexical.Current.Score},
		}
		for _, c := range lexical.Alternatives {
			admitted.Alternatives = append(admitted.Alternatives, semantic.LexicalMatch{Path: c.Path, Score: c.Score})
		}
	}
	policy := semantic.ReviewPolicy{Minimum: p.minimum, Margin: p.margin, Support: p.support}
	d := policy.Evaluate(query, scores, admitted, samePath)
	return folderArbitration{best: d.Best, runner: d.Runner, disposition: d.Disposition}
}

func (d folderArbitration) proposed() bool {
	return (semantic.ReviewDecision{Disposition: d.disposition}).Proposed()
}

func semanticSortWinner(query semanticMember, scores []semanticFolderScore) (semanticFolderScore, float64, bool) {
	d := defaultSemanticReviewPolicy().evaluate(query, scores, nil)
	return d.best, d.runner, d.proposed()
}

// Summarize in a deterministic order; retain no separate historical report.
func summarizeFolderDeferrals(counts map[string]int) string {
	var out []string
	for _, reason := range []string{"insufficient positively supported reference folders", "insufficient alternatives", "invalid scores", "current location preferred", "insufficient distinct witnesses", "weak or ambiguous semantic evidence", "conflicting saved folder evidence", "conflicting reference placement", "reference audit budget exhausted", "stale or unavailable evidence", "proposal no longer admissible"} {
		if n := counts[reason]; n > 0 {
			out = append(out, reason+": "+strconv.Itoa(n))
		}
	}
	return strings.Join(out, "; ")
}
