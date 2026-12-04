package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const consolidationSourceLimit = 64 << 10

type consolidationSource struct {
	Index int
	Path, SHA256 string
	Start, End int // UTF-8 byte offsets in the exact working copy.
}

type consolidationDraft struct {
	Job string
	Revision uint64
	Sources []consolidationSource
	SHA256 string
	Text string `json:",omitempty"`
	Relationship duplicateComparison
}

// The transfer is deliberately literal, not a synthesis. No automatic removal
// of paragraphs or even repeated bytes: contextual meaning and references can
// differ. Keep original documents and all evidence until separately reviewed.
func buildConsolidationTransfer(job string, revision uint64, paths [2]string, indices [2]int, contents [2]string) (consolidationDraft, error) {
	draft := consolidationDraft{Job: job, Revision: revision}
	var out strings.Builder
	out.WriteString("CONSOLIDATION WORKING COPY - NOT AN APPROVED REPLACEMENT\n")
	for i, content := range contents {
		if len(content) > consolidationSourceLimit || !utf8.ValidString(content) || strings.ContainsRune(content, 0) || strings.TrimSpace(content) == "" {
			return consolidationDraft{}, errors.New("Only complete nonempty UTF-8 text up to 64 KiB per file is supported")
		}
		// Quoted path avoids injecting fake source delimiters from filenames.
		fmt.Fprintf(&out, "\n--- SOURCE %d: %q ---\n", i+1, paths[i])
		start := out.Len()
		out.WriteString(content)
		sum := sha256.Sum256([]byte(content))
		draft.Sources = append(draft.Sources, consolidationSource{Index: indices[i], Path: paths[i], SHA256: hex.EncodeToString(sum[:]), Start: start, End: out.Len()})
		out.WriteString("\n--- END SOURCE ---\n")
	}
	draft.Text = out.String()
	for i, source := range draft.Sources {
		if draft.Text[source.Start:source.End] != contents[i] {
			return consolidationDraft{}, errors.New("Literal source preservation failed")
		}
	}
	sum := sha256.Sum256([]byte(draft.Text))
	draft.SHA256 = hex.EncodeToString(sum[:])
	draft.Relationship = classifyCompleteTextRelationship(paths[0], paths[1], contents[0], contents[1])
	return draft, nil
}

func readConsolidationSource(ctx context.Context, root *os.Root, rootPath string, plan record) (string, stamp, error) {
	ext := strings.ToLower(extension(plan.Path))
	if ext != ".txt" && ext != ".md" {
		return "", stamp{}, errors.New("Consolidation currently supports complete TXT and Markdown files only")
	}
	// Reject large sources before the full hashing/read pass.
	before, err := fingerprint(plan.Path)
	if err != nil || before.Dir || before.Size > consolidationSourceLimit {
		return "", stamp{}, errors.New("Source is unavailable or exceeds the 64 KiB limit")
	}
	before, err = recheckDuplicate(ctx, root, rootPath, plan)
	if err != nil {
		return "", stamp{}, err
	}
	relative, err := filepath.Rel(rootPath, plan.Path)
	if err != nil {
		return "", stamp{}, err
	}
	f, err := root.Open(relative)
	if err != nil {
		return "", stamp{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(contextReader{ctx, f}, consolidationSourceLimit+1))
	if err != nil {
		return "", stamp{}, err
	}
	sum := sha256.Sum256(data)
	after, err := fingerprint(plan.Path)
	if err != nil || before != after || int64(len(data)) != before.Size || hex.EncodeToString(sum[:]) != plan.Digest {
		return "", stamp{}, errors.New("Source changed; run a fresh duplicate scan")
	}
	return string(data), after, nil
}

func (a *application) previewConsolidation(ctx context.Context, job string, revision uint64, first, second int) (consolidationDraft, error) {
	rootPath, left, right, err := a.duplicatePair(job, first, second)
	if err != nil {
		return consolidationDraft{}, err
	}
	a.mu.Lock()
	session := a.s
	current := session != nil && a.v.Job == job && !a.v.Busy && !a.v.Closing && session.planRevision == revision
	a.mu.Unlock()
	if !current {
		return consolidationDraft{}, errors.New("The selected run changed; read the current revision")
	}
	if left.Digest == right.Digest || left.EquivalentDigest != "" && left.EquivalentDigest == right.EquivalentDigest {
		return consolidationDraft{}, errors.New("Use verified duplicate review for equivalent copies, not consolidation")
	}
	if err := validateRoot(rootPath); err != nil {
		return consolidationDraft{}, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return consolidationDraft{}, err
	}
	defer root.Close()
	var contents [2]string
	var stamps [2]stamp
	var paths [2]string
	plans := [2]record{left, right}
	for i, plan := range plans {
		contents[i], stamps[i], err = readConsolidationSource(ctx, root, rootPath, plan)
		if err != nil {
			return consolidationDraft{}, err
		}
		paths[i], err = filepath.Rel(rootPath, plan.Path)
		if err != nil {
			return consolidationDraft{}, err
		}
	}
	draft, err := buildConsolidationTransfer(job, revision, paths, [2]int{first, second}, contents)
	if err != nil {
		return consolidationDraft{}, err
	}
	for i, plan := range plans {
		after, err := fingerprint(plan.Path)
		if err != nil || after != stamps[i] {
			return consolidationDraft{}, errors.New("Source changed during consolidation preview")
		}
	}
	if err := ctx.Err(); err != nil {
		return consolidationDraft{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.s != session || a.v.Job != job || a.v.Busy || a.v.Closing || session.planRevision != revision || !session.liveDuplicate(first) || !session.liveDuplicate(second) {
		return consolidationDraft{}, errors.New("The selected run changed during consolidation preview")
	}
	return draft, nil
}
