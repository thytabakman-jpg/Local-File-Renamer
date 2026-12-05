// Package update authenticates and stages installer candidates. It cannot execute
// an installer, change the active application, or access user documents.
package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const InstallerName = "LocalFileRenamer-Setup.exe"
const MaxInstallerBytes int64 = 2 << 30

// Manifest is the signed release contract. Sign the exact JSON bytes, not a
// parsed and re-encoded representation. The trusted public key is independent
// of the download and must be provisioned before enabling automatic updates.
type Manifest struct {
	Version string `json:"version"`
	SourceCommit string `json:"source_commit"`
	Installer string `json:"installer"`
	SHA256 string `json:"sha256"`
	Size int64 `json:"size"`
}

type Candidate struct { manifest Manifest }
func (c Candidate) Manifest() Manifest { return c.manifest }

func parts(s string) ([3]uint64, error) {
	var result [3]uint64
	p := strings.Split(s, ".")
	if len(p) < 2 || len(p) > 3 { return result, errors.New("invalid release version") }
	for i, v := range p {
		if v == "" || (len(v) > 1 && v[0] == '0') { return result, errors.New("invalid version component") }
		for _, ch := range v { if ch < '0' || ch > '9' { return result, errors.New("invalid version component") } }
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil { return result, err }
		result[i] = n
	}
	return result, nil
}

func newer(target, current string) (bool, error) {
	a, err := parts(target); if err != nil { return false, err }
	b, err := parts(current); if err != nil { return false, err }
	for i := range a { if a[i] != b[i] { return a[i] > b[i], nil } }
	return false, nil
}

func hexOfSize(s string, n int) bool {
	if len(s) != n*2 || strings.ToLower(s) != s { return false }
	_, err := hex.DecodeString(s)
	return err == nil
}

func VerifyManifest(raw, signature []byte, key ed25519.PublicKey, current string) (Candidate, error) {
	if len(raw) == 0 || len(raw) > 4096 || len(key) != ed25519.PublicKeySize || len(signature) != ed25519.SignatureSize ||
		!ed25519.Verify(key, raw, signature) { return Candidate{}, errors.New("release signature verification failed") }
	var m Manifest
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil { return Candidate{}, err }
	if err := d.Decode(new(any)); err != io.EOF { return Candidate{}, errors.New("unexpected trailing manifest data") }
	ok, err := newer(m.Version, current)
	if err != nil || !ok { return Candidate{}, errors.New("release is not a valid newer version") }
	if m.Installer != InstallerName || !hexOfSize(m.SourceCommit, 20) || !hexOfSize(m.SHA256, 32) ||
		m.Size <= 0 || m.Size > MaxInstallerBytes { return Candidate{}, errors.New("invalid installer metadata") }
	return Candidate{manifest:m}, nil
}

// Stage copies exactly the signed number of bytes to a new file in a
// caller-owned private staging directory. It returns a path only on success;
// failures remove only the temporary file created by this invocation.
func Stage(dir string, c Candidate, src io.Reader) (path string, err error) {
	m := c.manifest
	if m.Size <= 0 || m.Size > MaxInstallerBytes || !hexOfSize(m.SHA256, 32) {
		return "", errors.New("candidate was not verified")
	}
	f, err := os.CreateTemp(dir, "renamer-update-*.exe")
	if err != nil { return "", err }
	name := f.Name()
	keep := false
	defer func(){ _ = f.Close(); if !keep { _ = os.Remove(name) } }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f,h), io.LimitReader(src,m.Size+1))
	if err != nil { return "", err }
	if n != m.Size || hex.EncodeToString(h.Sum(nil)) != m.SHA256 { return "", fmt.Errorf("installer size or SHA-256 mismatch") }
	if err := f.Sync(); err != nil { return "", err }
	if err := f.Close(); err != nil { return "", err }
	keep = true
	return name, nil
}
