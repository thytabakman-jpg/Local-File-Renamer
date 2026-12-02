package main

import (
	"errors"
	"fmt"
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
