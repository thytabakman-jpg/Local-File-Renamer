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

func compareTextUnits(left, right []string) textRelationship {
	sequences := func(words []string) map[[3]string]bool {
		seen := make(map[[3]string]bool)
		for i := 2; i < len(words); i++ {
			seen[[3]string{words[i-2], words[i-1], words[i]}] = true
		}
		return seen
	}
	l, r := sequences(left), sequences(right)
	result := textRelationship{LeftUnits: len(l), RightUnits: len(r)}
	for unit := range l {
		if r[unit] {
			result.SharedUnits++
		}
	}
	return result
}

func (r textRelationship) containment() float64 {
	n := min(r.LeftUnits, r.RightUnits)
	if n == 0 {
		return 0
	}
	return float64(r.SharedUnits) / float64(n)
}

// Directional coverage describes residual wording without conflating
// containment of a small document with equivalence of two documents.
func (r textRelationship) coverage() (float64, float64) {
	var left, right float64
	if r.LeftUnits > 0 {
		left = 100 * float64(r.SharedUnits) / float64(r.LeftUnits)
	}
	if r.RightUnits > 0 {
		right = 100 * float64(r.SharedUnits) / float64(r.RightUnits)
	}
	return left, right
}

// Compare exact normalized text blocks as a separate structural signal.
// Blank lines delimit paragraphs; Markdown heading lines and fenced blocks
// are not counted as body paragraphs. This is advisory, not a Markdown parser.
type documentStructure struct {
	paragraphs, headings map[string]bool
}

func extractDocumentStructure(text string, markdown bool) documentStructure {
	result := documentStructure{map[string]bool{}, map[string]bool{}}
	var paragraph []string
	flush := func() {
		if len(paragraph) > 0 {
			result.paragraphs[strings.Join(paragraph, " ")] = true
		}
		paragraph = nil
	}
	var fence byte
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if markdown && (strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~")) {
			if fence == 0 {
				flush()
				fence = line[0]
				continue
			}
			if fence == line[0] {
				fence = 0
				continue
			}
		}
		if fence != 0 {
			continue
		}
		if line == "" {
			flush()
			continue
		}
		if markdown {
			heading := strings.TrimLeft(line, "#")
			n := len(line) - len(heading)
			if n >= 1 && n <= 6 && strings.HasPrefix(heading, " ") {
				flush()
				name := strings.Join(strings.Fields(strings.TrimRight(strings.TrimSpace(heading), "#")), " ")
				if name != "" {
					result.headings[strings.ToLower(name)] = true
				}
				continue
			}
		}
		paragraph = append(paragraph, strings.ToLower(strings.Join(strings.Fields(line), " ")))
	}
	flush()
	return result
}

func compareStructureUnits(left, right map[string]bool) textRelationship {
	result := textRelationship{LeftUnits: len(left), RightUnits: len(right)}
	for unit := range left {
		if right[unit] {
			result.SharedUnits++
		}
	}
	return result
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
