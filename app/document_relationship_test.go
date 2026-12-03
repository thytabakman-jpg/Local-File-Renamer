package main

import (
	"strings"
	"testing"
)

func TestCompileInspiredTextRelationshipPreservesResiduals(t *testing.T) {
	a := "one two three four five six seven eight"
	b := "one two three four five six nine ten"
	r := compareTextUnits(strings.Fields(a), strings.Fields(b))
	if r.SharedUnits != 4 || r.LeftUnits != 6 || r.RightUnits != 6 {
		t.Fatalf("incorrect unit counts: %+v", r)
	}
	v := classifyCompleteTextRelationship("Study v1.txt", "Study v2.txt", a, b)
	if v.Recommendation != "Keep both as versions" || !strings.Contains(v.Detail, "2 unique to the first") {
		t.Fatal(v)
	}
	p := classifyCompleteTextRelationship("Study v1.txt", "Unrelated v2.txt", a, b)
	if p.Recommendation != "Keep both for review" {
		t.Fatal(p)
	}
}

func TestDocumentStructureAndDirectionalCoverage(t *testing.T) {
	first := "# Introduction\n\nShared paragraph with words.\n\nFirst only.\n\n```go\n# Not a heading\n```"
	second := "# Introduction\n\nShared   paragraph with words.\n\nSecond only.\n\n## New heading\n\nMore distinct material."
	l, r := extractDocumentStructure(first, true), extractDocumentStructure(second, true)
	p, h := compareStructureUnits(l.paragraphs, r.paragraphs), compareStructureUnits(l.headings, r.headings)
	if p != (textRelationship{2, 3, 1}) || h != (textRelationship{1, 2, 1}) {
		t.Fatal(p, h)
	}
	result := classifyCompleteTextRelationship("first.md", "second.md", first, second)
	if !strings.Contains(result.Detail, "Exact normalized paragraphs: 1 shared, 1 unique to the first, 2 unique to the second") || !strings.Contains(result.Detail, "Markdown headings: 1 shared, 0 unique to the first, 1 unique to the second") {
		t.Fatal(result)
	}
	left, right := (textRelationship{2, 4, 2}).coverage()
	if left != 100 || right != 50 {
		t.Fatal(left, right)
	}
	left, right = (textRelationship{}).coverage()
	if left != 0 || right != 0 {
		t.Fatal(left, right)
	}
}
