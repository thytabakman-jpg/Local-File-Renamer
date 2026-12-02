package main

import (
	"path/filepath"
	"strings"
)

func (s *session) currentPath(path string, index int) string {
	active := len(s.moves) - s.undoCount
	if im, ok := s.byItem[index]; ok {
		path = im.move.To
		for position := im.position; position >= active; position-- {
			if candidate := s.moves[position]; candidate.To == path {
				path = candidate.From
			}
		}
	}
	for p := filepath.Dir(path); p != s.manifest.Root && p != filepath.Dir(p); p = filepath.Dir(p) {
		if im, ok := s.folderByPath[p]; ok && im.position < active {
			path = im.move.To + strings.TrimPrefix(path, p)
		}
	}
	return path
}
