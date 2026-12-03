package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
)

func (s *session) draftCleanupProposals(ctx context.Context, startIndex int) []proposalRow {
	rules := s.namingRules()
	var cleanups []proposalRow
	for i := startIndex; s.manifest.Operation != scanMove && i < s.fileCount && ctx.Err() == nil; i++ {
		item := s.manifest.Items[i]
		name := filepath.Base(item.Path)
		if s.manifest.Auto && strings.EqualFold(extension(name), ".pdf") {
			continue
		}
		cleaned := rules.cleanName(name, false)
		if !item.Skip && cleaned != name && windowsNameLength(cleaned) <= rules.MaxLength && validProposedName(cleaned, name, false) {
			cleanups = append(cleanups, proposalRow{Index: i, From: item.Path,
				To: filepath.Join(filepath.Dir(item.Path), cleaned), Draft: true,
				Decision: "Cleanup proposed", Reason: "Formatting checked. File inspection and conflict checks are pending."})
		}
	}
	return cleanups
}

func (a *application) run(ctx context.Context, s *session, partial bool) {
	a.runWithModel(ctx, s, partial, &a.chat, nil)
}

// runWithModel allows a caller to share model access and observe model closure
// without introducing experiment-specific state into the production scanner.
func (a *application) runWithModel(ctx context.Context, s *session, partial bool, owner *chatSession, onModelClose func(*localModel)) {
	if s.manifest.Operation == scanDuplicates {
		a.runDuplicates(ctx, s)
		return
	}
	if ctx.Err() != nil {
		a.finish(nil)
		return
	}
	if err := validateRoot(s.manifest.Root); err != nil {
		a.finish(err)
		return
	}
	a.mu.Lock()
	var failure error
	if s.pending != nil {
		failure = s.finishPending()
	}
	if failure == nil && len(s.plans) > 0 {
		failure = s.autoApply(s.plans[len(s.plans)-1])
	}
	startIndex := len(s.plans)
	a.mu.Unlock()
	if failure != nil {
		a.finish(failure)
		return
	}
	cleanups := s.draftCleanupProposals(ctx, startIndex)
	a.mu.Lock()
	a.cleanup, a.cleanupThrough = cleanups, 0
	a.mu.Unlock()
	opts := s.settings()
	engine := scanModel{app: a, session: s, settings: opts, owner: owner, onModelClose: onModelClose}
	assess, transcribe := engine.handlers(partial)
	var prefetched map[int]preparedEvidence
	failures := 0
	for index := startIndex; index < len(s.manifest.Items) && ctx.Err() == nil; index++ {
		item := s.manifest.Items[index]
		a.mu.Lock()
		if item.Folder {
			a.v.Phase = "folders"
		} else {
			a.v.Phase = "files"
		}
		a.v.Current = item.Path
		a.mu.Unlock()

		if opts.Resources.Workers > 1 && (index-startIndex)%opts.Resources.Workers == 0 {
			prefetched = prefetchEvidence(ctx, s, index, opts, assess != nil)
		}
		var pre *preparedEvidence
		if p, ok := prefetched[index]; ok {
			pre = &p
		}
		d, st, err := inspectPrepared(ctx, s, assess, transcribe, index, "", false, opts, pre)
		engine.timings(&d.Inspection, partial, index)
		a.mu.Lock()
		if err == nil {
			failure = recordSuggestion(s, index, d, st)
			if failure == nil {
				failure = s.autoApply(s.plans[index])
			}
			if a.cleanupThrough < len(a.cleanup) && a.cleanup[a.cleanupThrough].Index == index {
				a.cleanupThrough++
			}
			a.syncSession(false)
		} else {
			failure = s.append(record{Type: "scan-interrupted", Index: index, Path: item.Path,
				Status: "Interrupted", Note: "Inspection paused before completion", Inspection: d.Inspection})
			if failure == nil && !errors.Is(err, context.Canceled) {
				failure = err
			}
		}
		a.mu.Unlock()
		if err != nil || failure != nil {
			break
		}
		if d.Outcome == "Analysis failed" {
			failures++
			if opts.Recovery.PauseAfter > 0 && failures >= opts.Recovery.PauseAfter && index+1 < len(s.manifest.Items) {
				failure = errors.New("Scan paused after consecutive local AI failures. Completed work was saved.")
				break
			}
		} else {
			failures = 0
		}
	}
	engine.end()
	a.finish(failure)
}
