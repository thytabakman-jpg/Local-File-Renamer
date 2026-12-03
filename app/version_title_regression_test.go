package main

import (
	"strings"
	"testing"
)

func TestVersionBearingExtractedTitlePreservesExistingVersion(t *testing.T) {
	for _, name := range []string{"Research Framework v1.2.pdf", "Research_Framework_v1.2.pdf"} {
		e := evidence{Title: "RESEARCH FRAMEWORK V1.2 5 SEPTEMBER 2026", Text: "RESEARCH FRAMEWORK V1.2 5 SEPTEMBER 2026\nAdditional document text."}
		d := decideGeneral(name, e, assessment{}, false, defaultRules)
		if d.Name != name || strings.Count(strings.ToLower(d.Name), "v1.2") != 1 {
			t.Fatalf("versioned name was changed: %+v", d)
		}
	}
	for _, s := range []string{" v1.2", " (V1.2)", " [Version 1.2]", "V1.2 5 SEPTEMBER 2026"} {
		if explicitTitleVersion(s) != "1.2" {
			t.Fatalf("version not recognized: %q", s)
		}
	}
}
