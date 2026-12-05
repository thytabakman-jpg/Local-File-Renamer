// Package relationship compares admitted text without filesystem or application access.
package relationship

import "strings"

// Compile-inspired structural comparison: compare distinct information units
// in both directions. Units are word trigrams, not propositions or semantic
// equivalence proofs. This pure advisory layer never approves recycling.
type TextRelationship struct {
	LeftUnits, RightUnits, SharedUnits int
}

func CompareTextUnits(left, right []string) TextRelationship {
	sequences := func(words []string) map[[3]string]bool {
		seen := make(map[[3]string]bool)
		for i := 2; i < len(words); i++ {
			seen[[3]string{words[i-2], words[i-1], words[i]}] = true
		}
		return seen
	}
	l, r := sequences(left), sequences(right)
	result := TextRelationship{LeftUnits: len(l), RightUnits: len(r)}
	for unit := range l {
		if r[unit] {
			result.SharedUnits++
		}
	}
	return result
}

func (r TextRelationship) Containment() float64 {
	n := min(r.LeftUnits, r.RightUnits)
	if n == 0 {
		return 0
	}
	return float64(r.SharedUnits) / float64(n)
}

// Directional coverage describes residual wording without conflating
// containment of a small document with equivalence of two documents.
func (r TextRelationship) Coverage() (float64, float64) {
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
type DocumentStructure struct {
	Paragraphs, Headings map[string]bool
}

func ExtractDocumentStructure(text string, markdown bool) DocumentStructure {
	result := DocumentStructure{map[string]bool{}, map[string]bool{}}
	var paragraph []string
	flush := func() {
		if len(paragraph) > 0 {
			result.Paragraphs[strings.Join(paragraph, " ")] = true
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
					result.Headings[strings.ToLower(name)] = true
				}
				continue
			}
		}
		paragraph = append(paragraph, strings.ToLower(strings.Join(strings.Fields(line), " ")))
	}
	flush()
	return result
}

func CompareStructureUnits(left, right map[string]bool) TextRelationship {
	result := TextRelationship{LeftUnits: len(left), RightUnits: len(right)}
	for unit := range left {
		if right[unit] {
			result.SharedUnits++
		}
	}
	return result
}
