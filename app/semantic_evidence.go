package main

import (
	"context"
	"localrenamer/internal/semantic"
	"path/filepath"
	"sort"
	"strings"
)

// Shared evidence admission and sampling. Both semantic consumers use the
// same fingerprint, text identity and representative-member rules.
type semanticDocument struct {
	member   semanticMember
	index    int
	stamp    stamp
	segments []string
}

func (s *session) semanticDocumentAt(index int) (semanticDocument, string) {
	rec, path, state := s.currentRunEvidence(index)
	if state != "" {
		return semanticDocument{}, state
	}
	segments := semanticSegments(rec.Evidence)
	if len(segments) == 0 {
		return semanticDocument{}, "empty"
	}
	return semanticDocument{member: semanticMember{FileID: rec.FileID, Path: path, Folder: filepath.Dir(path)}, index: index, stamp: rec.Stamp, segments: segments}, ""
}

func semanticDocumentCurrent(s *session, d semanticDocument) bool {
	current, state := s.semanticDocumentAt(d.index)
	return state == "" && samePath(current.member.Path, d.member.Path) && current.stamp == d.stamp &&
		current.member.FileID == d.member.FileID && strings.Join(current.segments, "\x00") == strings.Join(d.segments, "\x00")
}

func representativeSemanticDocuments(documents []semanticDocument) ([]semanticDocument, int) {
	sorted := append([]semanticDocument(nil), documents...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].member.Path < sorted[j].member.Path })
	seen, samples := map[string]bool{}, map[string]bool{}
	groups := map[string][]semanticDocument{}
	for _, d := range sorted {
		identity := d.member.Folder + "\x00" + d.member.FileID
		signature := d.member.Folder + "\x00" + semanticInputKey(strings.Join(d.segments, "\x00"))
		if seen[identity] || samples[signature] {
			continue
		}
		seen[identity], samples[signature] = true, true
		groups[d.member.Folder] = append(groups[d.member.Folder], d)
	}
	var profiles []semanticDocument
	for _, group := range groups {
		if len(group) <= maxFolderSamples {
			profiles = append(profiles, group...)
			continue
		}
		features := map[string][]string{}
		for _, d := range group {
			features[d.member.Path] = topicWords(strings.Join(d.segments, " "))
		}
		selected, err := semantic.CoverageSample(features, maxFolderSamples)
		if err != nil { // Invalid feature identity cannot license a new policy.
			profiles = append(profiles, group[:maxFolderSamples]...)
			continue
		}
		keep := map[string]bool{}
		for _, id := range selected {
			keep[id] = true
		}
		for _, d := range group {
			if keep[d.member.Path] {
				profiles = append(profiles, d)
			}
		}
	}
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].member.Path < profiles[j].member.Path })
	return profiles, len(sorted) - len(profiles)
}

func admitSemanticVectors(s *session, d semanticDocument, vectors map[string]semanticVector) (semanticDocument, bool) {
	if !semanticDocumentCurrent(s, d) {
		return d, false
	}
	d.member.Vectors = nil
	for _, input := range d.segments {
		v, ok := vectors[semanticInputKey(input)]
		if !ok || len(v) != embeddingDimension {
			return d, false
		}
		d.member.Vectors = append(d.member.Vectors, v)
	}
	return d, true
}

// Shared run-scoped embedding cache and pinned-model inference.
func (a *application) embedSemanticDocuments(ctx context.Context, opts scanSettings, s *session, docs []semanticDocument) (map[string]semanticVector, int, int, error) {
	modelPath, err := verifyEmbeddingModel(ctx, a.modelDir)
	if err != nil {
		return nil, 0, 0, err
	}
	dir, err := requireSemanticVectorDir(s.dir)
	if err != nil {
		return nil, 0, 0, err
	}
	vectors := map[string]semanticVector{}
	var pending []string
	seen := map[string]bool{}
	for _, d := range docs {
		for _, input := range d.segments {
			if err := ctx.Err(); err != nil {
				return nil, 0, 0, err
			}
			key := semanticInputKey(input)
			if seen[key] {
				continue
			}
			seen[key] = true
			if v, ok := readSemanticVector(dir, input); ok {
				vectors[key] = v
			} else {
				pending = append(pending, input)
			}
		}
	}
	cached := len(vectors)
	if len(pending) > 0 {
		m, err := startEmbeddingModel(ctx, a.backend, modelPath, filepath.Join(s.dir, "embedding-model.log"), opts)
		if err != nil {
			return nil, 0, 0, err
		}
		defer m.Close()
		for i := 0; i < len(pending); i += embeddingBatchSize {
			if err := ctx.Err(); err != nil {
				return nil, 0, 0, err
			}
			inputs := pending[i:min(i+embeddingBatchSize, len(pending))]
			batch, err := m.embedSemanticBatch(ctx, inputs)
			if err != nil {
				return nil, 0, 0, err
			}
			for j, input := range inputs {
				if err = saveSemanticVector(dir, input, batch[j]); err != nil {
					return nil, 0, 0, err
				}
				vectors[semanticInputKey(input)] = batch[j]
			}
		}
	}
	return vectors, cached, len(pending), nil
}
