package naming

import (
	"regexp"
	"testing"
)

func TestReadableTitlePolicy(t *testing.T) {
	words := regexp.MustCompile(`[\pL\pN][\pL\pM\pN]*(?:['’][\pL\pM\pN]+)*`)
	course := regexp.MustCompile(`^[A-Z]{2,5}(?:[ -]+)?[1-9][0-9]{2,3}[A-Z]?$`)
	initials := map[string]string{"CBT": "CBT", "PDFS": "PDFs"}
	for input, want := range map[string]string{
		"THE ART OF CBT":      "The Art of CBT",
		"PDFS AND V2":         "PDFs and V2",
		"MCC 501":             "MCC 501",
		"Mixed Case":          "Mixed Case",
		"D’ANGELO AND O'NEIL": "D’Angelo and O'Neil",
	} {
		if got := ReadableTitle(input, words, course, initials); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

func TestCourseCodeRejectsNonCourseMarkers(t *testing.T) {
	pattern := regexp.MustCompile(`(?i)\b([A-Z]{2,5})[ _-]*([1-9][0-9]{2,3}[A-Z]?)\b`)
	if got := CourseCode("VOL 123 MCC-501a", pattern); got != "MCC 501A" {
		t.Fatal(got)
	}
	if got := CourseCode("ISBN 123 PAGE 200", pattern); got != "" {
		t.Fatal(got)
	}
}
