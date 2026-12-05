package main

import "testing"

func TestSharedScanPauseContract(t *testing.T) {
	for _, c := range []struct {
		phase  string
		active bool
		want   bool
	}{
		{"ready", false, false},
		{"applying", false, false},
		{"indexing", false, true},
		{"semantic-sort", false, true},
		{"semantic-experiment", false, true},
		{"scanning", true, true},
	} {
		a := &application{}
		a.v.Phase, a.v.Busy, a.scanActive = c.phase, true, c.active
		err := a.pauseScan()
		if (err == nil) != c.want || a.pause != c.want || a.v.Pausing != c.want {
			t.Fatalf("phase %s, active %v: got error %v, pause %v", c.phase, c.active, err, a.pause)
		}
	}
}
