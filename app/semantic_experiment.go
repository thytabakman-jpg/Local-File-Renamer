package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Synchronous comparison/download adapter. Request cancellation reaches the
// shared application task without cancelling a later unrelated operation.
func (a *application) semanticTask(request context.Context, job string, work func(context.Context, scanSettings, *session) (chatReply, error)) (result chatReply, err error) {
	ctx, s, opts, err := a.beginSemanticWork("semantic-experiment", job, nil)
	if err != nil {
		return result, err
	}
	a.mu.Lock()
	cancel := a.cancel
	a.mu.Unlock()
	stop := context.AfterFunc(request, cancel)
	defer func() { stop(); cancel(); a.finishSemanticWork(err, "") }()
	a.chat.closeModel()
	return work(ctx, opts, s)
}

func (a *application) downloadEmbedding(ctx context.Context) (chatReply, error) {
	return a.semanticTask(ctx, "", func(ctx context.Context, _ scanSettings, _ *session) (chatReply, error) {
		if _, err := verifyEmbeddingModel(ctx, a.modelDir); err == nil {
			return chatReply{Message: "The pinned BGE embedding model is installed and verified."}, nil
		}
		if err := ctx.Err(); err != nil {
			return chatReply{}, err
		}
		if err := os.MkdirAll(a.modelDir, 0700); err != nil {
			return chatReply{}, err
		}
		if err := fetchModel(ctx, a.modelDir, embeddingBase, embeddingResource, 0, func(int64) {}); err != nil {
			return chatReply{}, err
		}
		if _, err := verifyEmbeddingModel(ctx, a.modelDir); err != nil {
			return chatReply{}, err
		}
		return chatReply{Message: "The 67.3 MB BGE embedding model was downloaded and verified. Use it for local Sorter refinement or folder comparison."}, nil
	})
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

func (a *application) compareSemanticFolders(ctx context.Context, job string, index int) (chatReply, error) {
	if job == "" {
		return chatReply{}, errors.New("Select a saved run first")
	}
	return a.semanticTask(ctx, job, func(ctx context.Context, opts scanSettings, s *session) (chatReply, error) {
		if err := checkLocalDataDirectory(s.evidenceDir(), false); err != nil {
			return chatReply{}, errors.New("This run has no accessible searchable evidence; enable saved evidence and scan first")
		}
		query, state := s.semanticDocumentAt(index)
		if state != "" {
			return chatReply{}, fmt.Errorf("Selected file evidence is %s", state)
		}
		missing, stale, unreadable, empty, excluded := 0, 0, 0, 0, 0
		var candidates []semanticDocument
		for i := 0; i < s.fileCount; i++ {
			if err := ctx.Err(); err != nil {
				return chatReply{}, err
			}
			d, state := s.semanticDocumentAt(i)
			switch state {
			case "missing":
				missing++
				continue
			case "stale":
				stale++
				continue
			case "unreadable":
				unreadable++
				continue
			case "empty":
				empty++
				continue
			}
			if d.member.FileID == query.member.FileID {
				excluded++
				continue
			}
			candidates = append(candidates, d)
		}
		profiles, unsampled := representativeSemanticDocuments(candidates)
		docs := append([]semanticDocument{query}, profiles...)
		if len(docs) < 2 {
			return chatReply{}, errors.New("No distinct folder member has usable current evidence")
		}
		vectors, cached, generated, err := a.embedSemanticDocuments(ctx, opts, s, docs)
		if err != nil {
			return chatReply{}, err
		}
		// Re-admit sources after inference; external changes cannot silently
		// enter the resulting frozen comparison. No live sorter state is modified.
		members := make([]semanticMember, 0, len(docs)-1)
		for i, d := range docs {
			if err := ctx.Err(); err != nil {
				return chatReply{}, err
			}
			current, ok := admitSemanticVectors(s, d, vectors)
			if !ok {
				if i == 0 {
					return chatReply{}, errors.New("Selected file changed during semantic comparison")
				}
				stale++
				continue
			}
			if i == 0 {
				query.member = current.member
			} else {
				members = append(members, current.member)
			}
		}
		scores := rankSemanticFolders(query.member, members)
		if len(scores) == 0 {
			return chatReply{}, errors.New("No current folder profiles remain")
		}
		rel := func(path string) string {
			p, err := filepath.Rel(s.manifest.Root, path)
			if err != nil {
				return filepath.Base(path)
			}
			return p
		}
		groups := make([]chatResultGroup, 0, min(10, len(scores)))
		for _, score := range scores[:min(10, len(scores))] {
			label := fmt.Sprintf("%s: %.3f similarity (%d distinct members)", rel(score.Folder), score.Score, score.Members)
			if samePath(score.Folder, query.member.Folder) {
				label += " [current folder]"
			}
			group := chatResultGroup{Label: label}
			for _, w := range score.Witnesses {
				group.Files = append(group.Files, rel(w))
			}
			groups = append(groups, group)
		}
		return chatReply{Message: fmt.Sprintf("Semantic comparison for %s (file %d): %d folders; %d admitted representative members; %d reused and %d newly embedded text segments. Excluded: %d missing, %d stale, %d unreadable, %d without text, %d self/identity matches, %d duplicate or unsampled members. Showing up to 10 folders. No move was proposed or made. Similarity is not destination correctness.", rel(query.member.Path), index, len(scores), len(members), cached, generated, missing, stale, unreadable, empty, excluded, unsampled), Groups: groups}, nil
	})
}
