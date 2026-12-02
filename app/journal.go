package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"
)

func createSession(ctx context.Context, home, root string, m manifest) (*session, error) {
	return createNamedSession(ctx, home, root, m, "")
}

func createNamedSession(ctx context.Context, home, root string, m manifest, id string) (*session, error) {
	scope := defaultSettings().Scope
	if m.Settings != nil {
		scope = m.Settings.Scope
	}
	items, counts, err := scanInventory(ctx, root, scope)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(home, 0700); err != nil {
		return nil, err
	}
	var dir string
	if id == "" {
		dir, err = os.MkdirTemp(home, time.Now().UTC().Format("20060102T150405.000000000")+"-")
	} else {
		dir = filepath.Join(home, id)
		err = os.Mkdir(dir, 0700)
	}
	if err != nil {
		return nil, err
	}
	if m.Operation == scanDuplicates {
		items = slices.DeleteFunc(items, func(item entry) bool { return item.Folder })
	}
	m.Root, m.Items, m.Created, m.Inventory = root, items, time.Now(), &counts
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if err = os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0600); err != nil {
		return nil, err
	}
	return openSession(dir)
}

func openSession(dir string) (*session, error) {
	return readSession(dir, false)
}

func openSessionReadOnly(dir string) (*session, error) {
	return readSession(dir, true)
}

func readSession(dir string, readOnly bool) (*session, error) {
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	s := &session{dir: dir, outcomes: make(map[int]record), byItem: make(map[int]indexedMove), automaticMoves: make(map[int]indexedMove), folderByPath: make(map[string]indexedMove), proposedNames: make(map[string]string), proposedTargets: make(map[string]bool), autoCompleted: make(map[int]bool), autoHeld: make(map[int]bool),
		excluded: make(map[int]bool), plansByParent: make(map[string][]record), moveIndexByTarget: make(map[string]int), restoredStamps: make(map[int]stamp), relocationParents: make(map[string]bool)}
	if err = json.Unmarshal(b, &s.manifest); err != nil {
		return nil, err
	}
	s.partial = s.manifest.Partial
	s.versionGroups = groupVersionCopies(s.manifest.Items)
	s.imageVersions, s.uncertainImageVersions = imageVersionGroups(s.manifest.Items)
	s.fileCount = len(s.manifest.Items)
	for i, item := range s.manifest.Items {
		if item.Folder {
			s.fileCount = i
			break
		}
	}
	if s.manifest.SortFolders {
		s.sortIndex = indexFolders(s.manifest.Root, s.manifest.Items)
		if s.manifest.Operation == scanMove {
			s.sortIndex.enableMoveScan(s.manifest.Items)
		}
	}
	mode := os.O_CREATE | os.O_RDWR
	if readOnly {
		mode = os.O_RDONLY
	}
	f, err := os.OpenFile(filepath.Join(dir, "journal.jsonl"), mode, 0600)
	if err != nil {
		return nil, err
	}
	s.log = f
	reader := bufio.NewReader(f)
	var offset int64
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			// An interrupted append may leave a partial trailing record.
			if len(line) > 0 && !readOnly {
				if err := f.Truncate(offset); err != nil {
					s.close()
					return nil, err
				}
			}
			break
		}
		if err != nil {
			s.close()
			return nil, err
		}
		var r record
		if err = json.Unmarshal(line, &r); err != nil {
			s.close()
			return nil, fmt.Errorf("journal is unreadable at byte %d: %w", offset, err)
		}
		if err := s.validateRecord(r); err != nil {
			s.close()
			return nil, fmt.Errorf("invalid journal at byte %d: %w", offset, err)
		}
		s.accept(r)
		offset += int64(len(line))
	}
	_, err = f.Seek(0, 2)
	if err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

func (s *session) close() {
	if s != nil {
		_ = s.log.Close()
	}
}
func (s *session) append(r record) error {
	r.At = time.Now()

	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if _, err = s.log.Write(append(b, '\n')); err != nil {
		return err
	}
	if err = s.log.Sync(); err != nil {
		return err
	}
	s.accept(r)
	return nil
}
