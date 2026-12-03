package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"localrenamer/internal/mcplaunch"
	"localrenamer/internal/version"
)

const appExe = "LocalFileRenamer.exe"
const installVersion = version.Current

// Each install gets its own program directory. Windows can keep an earlier
// executable or engine DLL open without blocking an upgrade.
func installFiles(parent string, unpack func(string) error) (string, error) {
	if err := os.MkdirAll(parent, 0700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(parent, "Local File Renamer "+installVersion+"-")
	if err != nil {
		return "", err
	}
	if err := unpack(dir); err != nil {
		return "", discardIncompleteInstall(dir, err)
	}
	if err := validateInstallation(dir); err != nil {
		return "", discardIncompleteInstall(dir, err)
	}
	return filepath.Join(dir, appExe), nil
}

// Only the directory created by this installation is removed.
func discardIncompleteInstall(dir string, cause error) error {
	if err := os.RemoveAll(dir); err != nil {
		return errors.Join(cause, fmt.Errorf("could not remove incomplete installation %s: %w", dir, err))
	}
	return cause
}

var requiredEngineDLLs = []string{
	"llama-server-impl.dll", "llama-common.dll", "llama.dll", "mtmd.dll",
	"ggml.dll", "ggml-base.dll", "libomp.dll",
}

func validateInstallation(dir string) error {
	for _, name := range []string{appExe, mcplaunch.Executable, "engine/llama-server.exe"} {
		if err := mcplaunch.ValidateExecutable(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			return fmt.Errorf("installation executable %s: %w", name, err)
		}
	}
	for _, name := range requiredEngineDLLs {
		if err := mcplaunch.ValidateDLL(filepath.Join(dir, "engine", name)); err != nil {
			return fmt.Errorf("installation dependency %s: %w", name, err)
		}
	}
	entries, err := os.ReadDir(filepath.Join(dir, "engine"))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "ggml-cpu-") && strings.HasSuffix(entry.Name(), ".dll") {
			if err := mcplaunch.ValidateDLL(filepath.Join(dir, "engine", entry.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func unpackArchive(dir string, payload []byte) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	z, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return err
	}
	for _, f := range z.File {
		if strings.ContainsAny(f.Name, "\\:") || !filepath.IsLocal(filepath.FromSlash(f.Name)) || f.FileInfo().IsDir() || !f.Mode().IsRegular() {
			return fmt.Errorf("unexpected installer entry: %s", f.Name)
		}
		path := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err = extract(f, path); err != nil {
			return err
		}
	}
	return nil
}
func extract(f *zip.File, path string) error {
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dest, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dest, src)
	return errors.Join(copyErr, dest.Close())
}

// A repeat installation of the exact same complete payload can reuse its
// existing directory. Older versions, changed files, unknown files and links
// are not treated as installer-owned merely because of the directory name.
type payloadIdentity struct {
	size uint64
	hash [32]byte
}

func payloadInventory(payload []byte) (map[string]payloadIdentity, error) {
	archive, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return nil, err
	}
	files := map[string]payloadIdentity{}
	for _, entry := range archive.File {
		name := filepath.FromSlash(entry.Name)
		if strings.ContainsAny(entry.Name, "\\:") || !filepath.IsLocal(name) || filepath.Clean(name) != name ||
			entry.FileInfo().IsDir() || !entry.Mode().IsRegular() {
			return nil, errors.New("unexpected payload entry")
		}
		if _, ok := files[name]; ok {
			return nil, errors.New("duplicate payload entry")
		}
		src, err := entry.Open()
		if err != nil {
			return nil, err
		}
		hash := sha256.New()
		n, err := io.Copy(hash, src)
		err = errors.Join(err, src.Close())
		if err != nil {
			return nil, err
		}
		if uint64(n) != entry.UncompressedSize64 {
			return nil, errors.New("payload size mismatch")
		}
		var digest [32]byte
		copy(digest[:], hash.Sum(nil))
		files[name] = payloadIdentity{uint64(n), digest}
	}
	return files, nil
}

func installationMatchesPayload(dir string, files map[string]payloadIdentity) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return false
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer root.Close()
	expectedDirs := map[string]bool{".": true}
	for name := range files {
		for p := filepath.Dir(name); p != "."; p = filepath.Dir(p) {
			expectedDirs[p] = true
		}
	}
	seen := 0
	err = filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if entry.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return errors.New("linked installation entry")
		}
		if entry.IsDir() {
			if !expectedDirs[rel] {
				return errors.New("unknown installation directory")
			}
			return nil
		}
		want, ok := files[rel]
		if !ok || !entry.Type().IsRegular() {
			return errors.New("unknown installation file")
		}
		before, err := root.Lstat(rel)
		if err != nil {
			return err
		}
		if !before.Mode().IsRegular() || uint64(before.Size()) != want.size {
			return errors.New("changed installation file")
		}
		file, err := root.Open(rel)
		if err != nil {
			return err
		}
		opened, err := file.Stat()
		if err != nil || !os.SameFile(before, opened) {
			file.Close()
			return errors.New("changed installation file")
		}
		hash := sha256.New()
		n, err := io.Copy(hash, io.LimitReader(file, int64(want.size)+1))
		err = errors.Join(err, file.Close())
		if err != nil {
			return err
		}
		after, err := root.Lstat(rel)
		if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) ||
			uint64(n) != want.size || !bytes.Equal(hash.Sum(nil), want.hash[:]) {
			return errors.New("changed installation contents")
		}
		seen++
		return nil
	})
	return err == nil && seen == len(files) && validateInstallation(dir) == nil
}

func reusableInstallation(parent string, payload []byte) (string, error) {
	entries, err := os.ReadDir(parent)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	prefix := "Local File Renamer " + installVersion + "-"
	var files map[string]payloadIdentity
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) || entry.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			continue
		}
		if files == nil {
			files, err = payloadInventory(payload)
			if err != nil {
				return "", err
			}
		}
		dir := filepath.Join(parent, entry.Name())
		if installationMatchesPayload(dir, files) {
			return filepath.Join(dir, appExe), nil
		}
	}
	return "", nil
}
