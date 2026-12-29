package main

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestLexicalSelfExclusionRequiresSampleMembership(t *testing.T) {
	root := t.TempDir()
	items := []entry{
		{Path: filepath.Join(root, "quantum optics Alpha.txt")},
		{Path: filepath.Join(root, "quantum optics Beta.txt")},
	}
	for i := 0; i < 38; i++ {
		items = append(items, entry{Path: filepath.Join(root, fmt.Sprintf("history chronology %d.txt", i))})
	}
	outside := filepath.Join(root, "quantum optics Gamma.txt")
	items = append(items, entry{Path: outside})
	p := indexFolders(root, items).folders[root]
	words := map[string]bool{"quantum": true, "optics": true}
	if p.samples != 40 || len(p.sampledPaths) != 40 {
		t.Fatalf("wrong sample count: %d / %d", p.samples, len(p.sampledPaths))
	}
	base := p.score(words, nil)
	if got := p.score(words, p.ownSampleWords(outside)); got != base || base < 4 {
		t.Fatalf("unsampled query lost independent evidence: got %d base %d", got, base)
	}
	if got := p.score(words, p.ownSampleWords(items[0].Path)); got != base-4 {
		t.Fatalf("sampled query was not excluded: got %d base %d", got, base)
	}
}
