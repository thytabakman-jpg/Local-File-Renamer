package relationship

import (
	"strings"
	"testing"
)

func TestDirectionalTextCoverage(t *testing.T) {
	r := CompareTextUnits(strings.Fields("one two three four"), strings.Fields("one two three four five six"))
	if r != (TextRelationship{2, 4, 2}) || r.Containment() != 1 {
		t.Fatal(r)
	}
	if left, right := r.Coverage(); left != 100 || right != 50 {
		t.Fatal(left, right)
	}
	if left, right := (TextRelationship{}).Coverage(); left != 0 || right != 0 {
		t.Fatal(left, right)
	}
}

func TestDocumentStructureExcludesFencedCode(t *testing.T) {
	l := ExtractDocumentStructure("# Heading\n\nShared paragraph.\n\n```go\n# Hidden\n```\n\nLeft only.", true)
	r := ExtractDocumentStructure("# Heading\n\nShared   paragraph.\n\n## Other\n\nRight only.", true)
	if got := CompareStructureUnits(l.Paragraphs, r.Paragraphs); got != (TextRelationship{2, 2, 1}) {
		t.Fatal(got)
	}
	if got := CompareStructureUnits(l.Headings, r.Headings); got != (TextRelationship{1, 2, 1}) {
		t.Fatal(got)
	}
}
