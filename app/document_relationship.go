package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Compile-inspired structural comparison: compare distinct information units
// in both directions. Units are word trigrams, not propositions or semantic
// equivalence proofs. This pure advisory layer never approves recycling.
type textRelationship struct {
	LeftUnits, RightUnits, SharedUnits int
}

func compareTextUnits(left,right []string) textRelationship {
	sequences:=func(words []string)map[[3]string]bool{
		seen:=make(map[[3]string]bool)
		for i:=2;i<len(words);i++{seen[[3]string{words[i-2],words[i-1],words[i]}]=true}
		return seen
	}
	l,r:=sequences(left),sequences(right)
	result:=textRelationship{LeftUnits:len(l),RightUnits:len(r)}
	for unit:=range l{if r[unit]{result.SharedUnits++}}
	return result
}

func (r textRelationship) containment() float64 {
	n:=min(r.LeftUnits,r.RightUnits)
	if n==0{return 0}
	return float64(r.SharedUnits)/float64(n)
}

func duplicateTextOverlap(left,right []string)float64{return compareTextUnits(left,right).containment()}

func classifyCompleteTextRelationship(leftPath,rightPath,left,right string)duplicateComparison{
	leftWords,rightWords:=strings.Fields(strings.ToLower(left)),strings.Fields(strings.ToLower(right))
	r:=compareTextUnits(leftWords,rightWords)
	ln,lv,_:=duplicateFilenameParts(baseName(filepath.Base(leftPath)))
	rn,rv,_:=duplicateFilenameParts(baseName(filepath.Base(rightPath)))
	detail:=fmt.Sprintf("%d shared distinct word sequences; %d unique to the first text and %d unique to the second. Wording overlap is not semantic equivalence.",r.SharedUnits,r.LeftUnits-r.SharedUnits,r.RightUnits-r.SharedUnits)
	switch{
	case lv!=""&&rv!=""&&norm(ln)==norm(rn)&&compareVersionNumbers(lv,rv)!=0&&r.containment()>=.35:
		return duplicateComparison{"Different complete text","Possible revision relationship: matching base titles and different version labels. "+detail,"Keep both as versions"}
	case r.containment()>=.35&&r.SharedUnits>0:
		return duplicateComparison{"Different complete text","Partial wording overlap. "+detail,"Keep both for review"}
	case r.containment()<.10&&min(len(leftWords),len(rightWords))>=5:
		return duplicateComparison{"Different complete text","Little shared wording; a common subject or paraphrase is still possible. "+detail,"Keep both as distinct files"}
	default:
		return duplicateComparison{"Different complete text","Relationship unresolved. "+detail,"Needs your judgment"}
	}
}
