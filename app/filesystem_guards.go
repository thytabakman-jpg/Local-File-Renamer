package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func fingerprint(path string) (stamp, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return stamp{}, err
	}
	if linked(info) || !(info.IsDir() || info.Mode().IsRegular()) {
		return stamp{}, errors.New("path is a link or special file")
	}
	id, err := identity(path, info)
	if err != nil {
		return stamp{}, err
	}
	st := stamp{Dir: info.IsDir(), ID: id}
	if !st.Dir {
		st.Size = info.Size()
		st.Modified = info.ModTime().UnixNano()
	}
	return st, nil
}
func safeParent(root, path string) error {
	if !within(root, path) || filepath.Clean(path) == root {
		return errors.New("path is outside the selected folder")
	}
	for parent := filepath.Dir(path); ; parent = filepath.Dir(parent) {
		info, err := os.Lstat(parent)
		if err != nil {
			return err
		}
		if linked(info) || !info.IsDir() {
			return fmt.Errorf("parent is a link or unavailable: %s", parent)
		}
		if parent == root {
			return nil
		}
		if parent == filepath.Dir(parent) {
			return errors.New("path is outside the selected folder")
		}
	}
}
func validateRoot(root string) error {
	for p := root; ; p = filepath.Dir(p) {
		f, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if linked(f) || !f.IsDir() {
			return fmt.Errorf("folder is unavailable or a link: %s", p)
		}
		if p == filepath.Dir(p) {
			break
		}
	}
	if root == filepath.Dir(root) {
		return errors.New("Choose a folder inside the drive")
	}
	return nil
}

func nameAvailable(from, to string) error {
	if info, err := os.Lstat(to); err == nil {
		old, _ := os.Lstat(from)
		if !strings.EqualFold(from, to) || old == nil || !os.SameFile(info, old) {
			return fmt.Errorf("Name conflict: %s", filepath.Base(to))
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func actualSpelling(path string) bool {
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.Name() == filepath.Base(path) {
			return true
		}
	}
	return false
}

func within(parent, path string) bool {
	r, err := filepath.Rel(parent, path)
	return err == nil && (r == "." || (r != ".." && !strings.HasPrefix(r, ".."+string(os.PathSeparator))))
}

// Read only a regular, unchanged local data file, with a hard byte limit.
// The extra byte detects growth and prevents accepting a truncated prefix.
func readBoundedLocalFile(path string, limit int64) ([]byte, error) {
	if path == "" || limit < 0 {
		return nil, errors.New("invalid local file read")
	}
	dir := filepath.Dir(path)
	if err := checkLocalDataDirectory(dir, false); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := filepath.Base(path)
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if linked(before) || !before.Mode().IsRegular() || before.Size() > limit {
		return nil, errors.New("unsafe or oversized local data file")
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(before, opened) || opened.Size() != before.Size() || !opened.ModTime().Equal(before.ModTime()) {
		return nil, errors.New("local data file changed before read")
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	after, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if linked(after) || !after.Mode().IsRegular() || !os.SameFile(opened, after) || after.Size() != before.Size() ||
		!after.ModTime().Equal(before.ModTime()) || int64(len(data)) != before.Size() || int64(len(data)) > limit {
		return nil, errors.New("local data file changed during read")
	}
	return data, nil
}
