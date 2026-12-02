package main

import (
    "math"
    "strings"
    "strconv"
)

// Evidence arbitration is deliberately conservative. Lexical and embedding
// scores have different meanings; never average their raw numeric values.
// These thresholds are provisional review gates, not correctness probabilities.
type semanticReviewPolicy struct {
    minimum float64
    margin float64
    support int
}

func defaultSemanticReviewPolicy() semanticReviewPolicy {
    return semanticReviewPolicy{semanticSortMinScore,semanticSortMinMargin,semanticSortMinMembers}
}

type folderArbitration struct {
    best semanticFolderScore
    runner float64
    disposition string
}

func (p semanticReviewPolicy) evaluate(query semanticMember,scores []semanticFolderScore,lexical *locationEvidence) folderArbitration {
    d:=folderArbitration{disposition:"insufficient alternatives"}
    if len(scores)<2{return d}
    d.best,d.runner=scores[0],scores[1].Score
    switch {
    case math.IsNaN(d.best.Score)||math.IsNaN(d.runner)||math.IsInf(d.best.Score,0)||math.IsInf(d.runner,0)||d.best.Score<d.runner:
        d.disposition="invalid scores"
    case samePath(d.best.Folder,query.Folder):
        d.disposition="current location preferred"
    case d.best.Members<p.support:
        d.disposition="insufficient distinct witnesses"
    case d.best.Score<p.minimum||d.best.Score-d.runner<p.margin:
        d.disposition="weak or ambiguous semantic evidence"
    default:
        d.disposition="semantic evidence"
        if lexical!=nil {
            // Saved lexical/model-assisted evidence has its own ordinal scoring.
            // A competing folder with meaningful evidence cannot be silently
            // overridden. Matching evidence is explanatory, not authorization.
            candidates:=append([]folderMatch{lexical.Current},lexical.Alternatives...)
            strongest:=0
            supported:=0
            for _,c:=range candidates{
                if c.Path==""{continue}
                if samePath(c.Path,d.best.Folder){supported=max(supported,c.Score)}else{strongest=max(strongest,c.Score)}
            }
            if strongest>=5&&strongest>=supported+2{
                d.disposition="conflicting saved folder evidence"
            } else if supported>=5&&supported>=strongest+2{
                d.disposition="corroborated folder evidence"
            }
        }
    }
    return d
}

func (d folderArbitration) proposed()bool{
    return d.disposition=="semantic evidence"||d.disposition=="corroborated folder evidence"
}

func semanticSortWinner(query semanticMember,scores []semanticFolderScore)(semanticFolderScore,float64,bool){
    d:=defaultSemanticReviewPolicy().evaluate(query,scores,nil)
    return d.best,d.runner,d.proposed()
}

// Summarize in a deterministic order; retain no separate historical report.
func summarizeFolderDeferrals(counts map[string]int)string{
    var out []string
    for _,reason:=range []string{"insufficient alternatives","invalid scores","current location preferred","insufficient distinct witnesses","weak or ambiguous semantic evidence","conflicting saved folder evidence","stale or unavailable evidence","proposal no longer admissible"}{
        if n:=counts[reason];n>0{out=append(out,reason+": "+strconv.Itoa(n))}
    }
    return strings.Join(out,"; ")
}
