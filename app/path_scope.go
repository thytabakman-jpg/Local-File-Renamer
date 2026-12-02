package main

import (
	"os"
	"path/filepath"
	"strings"
)

func within(parent, path string) bool {
	r, err := filepath.Rel(parent, path)
	return err == nil && (r == "." || (r != ".." && !strings.HasPrefix(r, ".."+string(os.PathSeparator))))
}
