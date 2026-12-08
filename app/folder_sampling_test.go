package main

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestFolderProfileDoesNotSubtractUnsampledQuery(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Physics")
	items := []entry{{Path: dir, Folder: true}}
	for i := 0; i < maxFolderSamples; i++ {
		items = append(items, entry{Path: filepath.Join(dir, fmt.Sprintf("Quantum Mechanics Lecture %d.pdf", i+1))})
	}
	query := filepath.Join(dir, "Quantum Mechanics Unread.pdf")
	items = append(items, entry{Path: query})
	index := indexFolders(root, items)
	p := index.folders[dir]
	if p.samples != maxFolderSamples || p.sampledPaths[query] || !p.sampledPaths[items[1].Path] {
		t.Fatalf("sample membership incorrect: %+v", p)
	}
	// Simulate a capped profile containing exactly two independent witnesses.
	p.titles = map[string]int{"quantum": 2, "mechanics": 2}
	index.enableMoveScan(items)
	choice := index.location(query, evidence{Title: "Quantum Mechanics Physics"}, assessment{}, false)
	if choice.Evidence == nil || choice.Evidence.Current.Score != 9 {
		t.Fatalf("unsampled query reduced independent evidence: %+v", choice)
	}
}
