package main

import (
	"fmt"
	"localrenamer/internal/relationship"
	"path/filepath"
	"strings"
)

// Compatibility adapters keep existing callers and tests independent of the package move.
type textRelationship relationship.TextRelationship

func compareTextUnits(left, right []string) textRelationship {
	return textRelationship(relationship.CompareTextUnits(left, right))
}

func (r textRelationship) containment() float64 {
	return relationship.TextRelationship(r).Containment()
}

func (r textRelationship) coverage() (float64, float64) {
	return relationship.TextRelationship(r).Coverage()
}

type documentStructure struct {
	paragraphs, headings map[string]bool
}

func extractDocumentStructure(text string, markdown bool) documentStructure {
	r := relationship.ExtractDocumentStructure(text, markdown)
	return documentStructure{r.Paragraphs, r.Headings}
}

func compareStructureUnits(left, right map[string]bool) textRelationship {
	return textRelationship(relationship.CompareStructureUnits(left, right))
}

func structuralRelationshipDetail(leftPath, rightPath, left, right string) string {
	l := extractDocumentStructure(left, strings.EqualFold(extension(leftPath), ".md"))
	r := extractDocumentStructure(right, strings.EqualFold(extension(rightPath), ".md"))
	p := compareStructureUnits(l.paragraphs, r.paragraphs)
	h := compareStructureUnits(l.headings, r.headings)
	detail := fmt.Sprintf(" Exact normalized paragraphs: %d shared, %d unique to the first, %d unique to the second.", p.SharedUnits, p.LeftUnits-p.SharedUnits, p.RightUnits-p.SharedUnits)
	if h.LeftUnits+h.RightUnits > 0 {
		detail += fmt.Sprintf(" Markdown headings: %d shared, %d unique to the first, %d unique to the second.", h.SharedUnits, h.LeftUnits-h.SharedUnits, h.RightUnits-h.SharedUnits)
	}
	return detail
}

func classifyCompleteTextRelationship(leftPath, rightPath, left, right string) duplicateComparison {
	leftWords, rightWords := strings.Fields(strings.ToLower(left)), strings.Fields(strings.ToLower(right))
	r := compareTextUnits(leftWords, rightWords)
	ln, lv, _ := duplicateFilenameParts(baseName(filepath.Base(leftPath)))
	rn, rv, _ := duplicateFilenameParts(baseName(filepath.Base(rightPath)))
	leftCoverage, rightCoverage := r.coverage()
	detail := fmt.Sprintf("%d shared distinct word sequences; %d unique to the first text and %d unique to the second. Directional wording coverage: %.0f%% of the first, %.0f%% of the second. Wording overlap is not semantic equivalence.", r.SharedUnits, r.LeftUnits-r.SharedUnits, r.RightUnits-r.SharedUnits, leftCoverage, rightCoverage)
	detail += structuralRelationshipDetail(leftPath, rightPath, left, right)
	switch {
	case lv != "" && rv != "" && norm(ln) == norm(rn) && compareVersionNumbers(lv, rv) != 0 && r.containment() >= .35:
		return duplicateComparison{"Different complete text", "Possible revision relationship: matching base titles and different version labels. " + detail, "Keep both as versions"}
	case r.containment() >= .35 && r.SharedUnits > 0:
		return duplicateComparison{"Different complete text", "Partial wording overlap. " + detail, "Keep both for review"}
	case r.containment() < .10 && min(len(leftWords), len(rightWords)) >= 5:
		return duplicateComparison{"Different complete text", "Little shared wording; a common subject or paraphrase is still possible. " + detail, "Keep both as distinct files"}
	default:
		return duplicateComparison{"Different complete text", "Relationship unresolved. " + detail, "Needs your judgment"}
	}
}
