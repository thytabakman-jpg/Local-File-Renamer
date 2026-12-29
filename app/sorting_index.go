package main

import "sort"

// buildLexicalPostings indexes the immutable scan-time folder profiles, not
// live filesystem state. It is rebuilt with the ordinary move-scan index.
func (f *folderIndex) buildLexicalPostings() {
	f.lexicalPostings = make(map[string][]string)
	for _, path := range f.allPaths {
		p := f.folders[path]
		if p == nil {
			continue
		}
		seen := make(map[string]bool)
		for _, word := range p.name {
			seen[word] = true
		}
		for word, count := range p.titles {
			if count >= 2 {
				seen[word] = true
			}
		}
		for word := range seen {
			f.lexicalPostings[word] = append(f.lexicalPostings[word], path)
		}
	}
}

// Every positive alternative score requires a matching name token or a
// qualifying sample token. All omitted alternatives therefore score zero.
// Include the first two eligible paths to preserve zero-score tie outcomes.
// Keep the exhaustive path for small or dense searches and nearby-only mode.
func (f *folderIndex) lexicalCandidates(dir string, words map[string]bool) []string {
	if f.allPaths == nil || f.lexicalPostings == nil || len(f.allPaths) <= 16 {
		return f.candidates(dir)
	}
	limit := len(f.allPaths) / 2
	selected := make(map[string]bool)
	// Include all keys: score counts keys for sample matching.
	for word := range words {
		posting := f.lexicalPostings[word]
		if len(posting) >= limit {
			return f.allPaths
		}
		for _, path := range posting {
			selected[path] = true
			if len(selected) >= limit {
				return f.allPaths
			}
		}
	}
	remaining := 2
	for _, path := range f.allPaths {
		if samePath(path, dir) {
			continue
		}
		selected[path] = true
		remaining--
		if remaining == 0 {
			break
		}
	}
	paths := make([]string, 0, len(selected))
	for path := range selected {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}
