package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

const referenceFileLimit = 500
const referenceByteLimit = 256 << 10
const referenceTotalLimit = 16 << 20

// Advisory discovery of common inline links, reference definitions and
// quoted HTML href/src. This is not a full Markdown or HTML parser.
var inlineRelativeReference = regexp.MustCompile(`\]\((<[^>\r\n]+>|[^\s()<>]+)\)`)
var definitionRelativeReference = regexp.MustCompile(`(?m)^[ \t]{0,3}\[[^\]\r\n]+\]:[ \t]*(<[^>\r\n]+>|[^\s<>]+)`)
var htmlRelativeReference = regexp.MustCompile(`(?i)\b(?:href|src)\s*=\s*(?:"([^"\r\n]+)"|'([^'\r\n]+)')`)

func relativeMarkdownTargets(root, source, text string) []string {
	seen := map[string]bool{}
	var result []string
	for _, pattern := range []*regexp.Regexp{inlineRelativeReference, definitionRelativeReference, htmlRelativeReference} {
		for _, m := range pattern.FindAllStringSubmatch(text, -1) {
			raw := m[1]
			if raw == "" && len(m) > 2 { raw = m[2] }
			raw = strings.Trim(raw, "<>")
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" || strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, "\\") {
			continue
		}
		path := filepath.FromSlash(u.Path)
		if filepath.IsAbs(path) || filepath.VolumeName(path) != "" {
			continue
		}
		target := filepath.Clean(filepath.Join(filepath.Dir(source), path))
		if !within(root, target) || seen[target] {
			continue
		}
		seen[target] = true
			result = append(result, target)
		}
	}
	return result
}

// A reference review uses a frozen journal projection, not a live session
// during filesystem I/O. Only paths within the bounded candidate set are copied.
type referenceReview struct {
	session                        *session
	job, root, target              string
	revision                       uint64
	undoCount, moveCount, eligible int
	paths                          []string
}

func (a *application) snapshotReferenceReview(ctx context.Context, job string, index int) (referenceReview, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.s
	if a.v.Busy || a.v.Closing || job == "" || s == nil || a.v.Job != job {
		return referenceReview{}, errors.New("Select an idle saved run first")
	}
	if index < 0 || index >= s.fileCount || index >= len(s.plans) || index >= len(s.manifest.Items) || s.manifest.Items[index].Skip {
		return referenceReview{}, errors.New("Choose an assessed file from the run")
	}
	review := referenceReview{session: s, job: job, root: s.manifest.Root,
		target: s.currentPath(s.manifest.Items[index].Path, index), revision: s.planRevision,
		undoCount: s.undoCount, moveCount: len(s.moves)}
	// Reserve the first slot for the selected Markdown file so its outgoing
	// references are considered even when the inventory or byte budget is large.
	if strings.EqualFold(extension(s.manifest.Items[index].Path), ".md") {
		review.paths = append(review.paths, review.target)
	}
	for i, item := range s.manifest.Items[:min(s.fileCount, len(s.manifest.Items))] {
		if err := ctx.Err(); err != nil {
			return referenceReview{}, err
		}
		if !strings.EqualFold(extension(item.Path), ".md") {
			continue
		}
		review.eligible++
		if i == index || item.Skip || len(review.paths) >= referenceFileLimit {
			continue
		}
		review.paths = append(review.paths, s.currentPath(item.Path, i))
	}
	return review, nil
}

func (a *application) referenceReviewCurrent(review referenceReview) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.s
	return !a.v.Busy && !a.v.Closing && s != nil && s == review.session &&
		a.v.Job == review.job && s.planRevision == review.revision &&
		s.undoCount == review.undoCount && len(s.moves) == review.moveCount
}

// The aggregate budget limits actual reads, including bytes from rejected
// or concurrently growing files. A caller must also verify the exact size.
func readReferenceBytes(ctx context.Context, reader io.Reader, remaining int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	limit := max(0, min(referenceByteLimit+1, remaining))
	return io.ReadAll(io.LimitReader(contextReader{ctx, reader}, int64(limit)))
}

func (a *application) checkFileReferences(ctx context.Context, job string, index int) (chatReply, error) {
	review, err := a.snapshotReferenceReview(ctx, job, index)
	if err != nil {
		return chatReply{}, err
	}
	if err := validateRoot(review.root); err != nil {
		return chatReply{}, err
	}
	if err := safeParent(review.root, review.target); err != nil {
		return chatReply{}, err
	}
	targetStamp, err := fingerprint(review.target)
	if err != nil || targetStamp.Dir {
		return chatReply{}, errors.New("Selected file is unavailable")
	}
	root, err := os.OpenRoot(review.root)
	if err != nil {
		return chatReply{}, err
	}
	defer root.Close()
	scanned, totalBytes := 0, 0
	var inbound, outbound []string
	relative := func(path string) string {
		rel, err := filepath.Rel(review.root, path)
		if err != nil {
			return filepath.Base(path)
		}
		return rel
	}
	for _, path := range review.paths {
		if err := ctx.Err(); err != nil {
			return chatReply{}, err
		}
		remaining := referenceTotalLimit - totalBytes
		if remaining <= 0 {
			break
		}
		if safeParent(review.root, path) != nil {
			continue
		}
		st, err := fingerprint(path)
		if err != nil || st.Dir || st.Size > referenceByteLimit || st.Size > int64(remaining) {
			continue
		}
		rel, err := filepath.Rel(review.root, path)
		if err != nil {
			continue
		}
		file, err := root.Open(rel)
		if err != nil {
			continue
		}
		// Check the actual open handle against the inventoried path before
		// reading; a replacement or link swapped during open is not evidence.
		opened, openErr := file.Stat()
		current, infoErr := os.Lstat(path)
		if openErr != nil || infoErr != nil || linked(current) || !current.Mode().IsRegular() || !os.SameFile(opened, current) ||
			opened.Size() != st.Size || opened.ModTime().UnixNano() != st.Modified {
			_ = file.Close()
			continue
		}
		data, err := readReferenceBytes(ctx, file, remaining)
		_ = file.Close()
		totalBytes += len(data)
		after, statErr := fingerprint(path)
		if err != nil || statErr != nil || after != st || int64(len(data)) != st.Size || len(data) > referenceByteLimit || !utf8.Valid(data) {
			continue
		}
		scanned++
		for _, dest := range relativeMarkdownTargets(review.root, path, string(data)) {
			if samePath(dest, review.target) && !samePath(path, review.target) {
				inbound = append(inbound, relative(path))
			}
			if samePath(path, review.target) && !samePath(dest, review.target) && len(outbound) < 100 {
				outbound = append(outbound, relative(dest))
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return chatReply{}, err
	}
	after, err := fingerprint(review.target)
	if err != nil || after != targetStamp {
		return chatReply{}, errors.New("Selected file changed during reference discovery")
	}
	if !a.referenceReviewCurrent(review) {
		return chatReply{}, errors.New("The selected run changed during reference discovery; run the review again")
	}
	groups := []chatResultGroup{}
	if len(inbound) > 0 {
		groups = append(groups, chatResultGroup{Label: "Possible incoming references (up to 100 shown)", Files: inbound[:min(100, len(inbound))]})
	}
	if len(outbound) > 0 {
		groups = append(groups, chatResultGroup{Label: "Possible outgoing references (up to 100 shown)", Files: outbound})
	}
	return chatReply{Message: fmt.Sprintf("Reference review for %s: inspected %d of %d inventoried Markdown files; %d skipped; %d possible incoming references. Common inline relative links, reference definitions and quoted HTML href/src are inspected, including possible code examples; dynamic, complex, unsupported or out-of-scope references are not covered. No changes made. An empty result does not establish that moving this file is safe.", relative(review.target), scanned, review.eligible, review.eligible-scanned, len(inbound)), Groups: groups}, nil
}
