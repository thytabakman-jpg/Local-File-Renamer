package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type preparedEvidence struct {
	Evidence evidence
	Stamp    stamp
	Cached   assessmentCache
	Reused   bool
	Deepened bool
	ReadMS   int64
}

func prepareEvidence(ctx context.Context, path, name, cacheName string, st stamp, vision bool, opts scanSettings) preparedEvidence {
	if opts.Cache.ReuseEvidence && cacheName != "" {
		legacy := cachePath(filepath.Dir(cacheName), path, vision)
		for _, candidate := range []string{cacheName, legacy} {
			if c, ok := readCache(candidate, st); ok && localEvidenceSettings(c.EvidenceConfig) == localEvidenceSettings(opts.Evidence) && c.DecodeMemory == opts.Resources.DecodeMemoryMiB &&
				(c.OCRModel == "" || opts.Evidence.OCREngine != "tesseract" && c.OCRModel == modelCacheKey(opts.AI.Model) && c.AIConfig == opts.AI) {
				if candidate != cacheName && ctx.Err() == nil {
					// Migration is not a new assessment and must not reset retention.
					if info, err := os.Stat(candidate); err == nil {
						if err := atomicJSON(cacheName, c); err == nil {
							_ = os.Chtimes(cacheName, info.ModTime(), info.ModTime())
						}
					}
				}
				return preparedEvidence{Evidence: c.Evidence, Stamp: st, Cached: c, Reused: true, Deepened: c.Deepened}
			}
			if legacy == cacheName {
				break
			}
		}
	}
	started := time.Now()
	e := readEvidenceWith(path, vision, opts)
	sparse := len(e.Text) < 300
	deepen := opts.Evidence.DeepenOn == "always" || opts.Evidence.DeepenOn == "sparse" && sparse ||
		opts.Evidence.DeepenOn == "sparse_or_ambiguous" && (sparse || len(e.Text) < 1600 && publicationKind(".pdf", e, assessment{}) == "" || !meaningful(baseName(name)))
	pre := preparedEvidence{Evidence: e, Stamp: st}
	if deepen {
		addPDFEvidence(ctx, path, opts, &pre)
	}
	pre.ReadMS = elapsedMS(started)
	return pre
}

// Read another page range only once. Retain the opening text independently
// so a later sample cannot suppress it when the folder candidates are ranked.
func addPDFEvidence(ctx context.Context, path string, opts scanSettings, pre *preparedEvidence) bool {
	if pre.Deepened || !strings.EqualFold(extension(path), ".pdf") || opts.Evidence.ExtraPDFPages == 0 ||
		opts.Evidence.DeepenOn == "never" || ctx.Err() != nil {
		return false
	}
	pre.Deepened = true
	last := opts.Evidence.PDFPages
	extra := pdfSample(path, last+1, last+opts.Evidence.ExtraPDFPages)
	if extra.Text == "" {
		return false
	}
	pre.Evidence.FollowupText = chars(extra.Text, opts.Evidence.TextBytes/2)
	e := &pre.Evidence
	e.Text = chars(strings.TrimSpace(chars(e.Text, opts.Evidence.TextBytes/2)+"\n"+e.FollowupText), opts.Evidence.TextBytes)
	if len(e.Text) >= 35 {
		e.Note = ""
	}
	return true
}

func supplementPDFEvidence(ctx context.Context, s *session, opts scanSettings, item entry, name, override string, e evidence, reused bool, ocrStatus string, transcribe transcribePage) (evidence, string, int64, error) {
	var ocrMS int64
	var ocrErr error
	if !reused && opts.Evidence.UseOCR && strings.EqualFold(extension(item.Path), ".pdf") && transcribe != nil && ctx.Err() == nil &&
		(len(e.Text) < 35 || opts.Evidence.OCRUnresolved && unresolvedPDF(s, opts, item.Path, name, override, e)) {
		ocrStart := time.Now()
		extracted, note, err := scanOCRWithError(ctx, item.Path, transcribe, opts.Evidence.OCRPages)
		ocrMS, ocrStatus, ocrErr = elapsedMS(ocrStart), note, err
		if extracted != "" {
			if len(e.Text) < 35 {
				e.Text = chars(extracted, opts.Evidence.TextBytes)
			} else if !strings.Contains(norm(e.Text), norm(extracted)) {
				e.Text = chars(chars(e.Text, opts.Evidence.TextBytes/2)+"\n"+extracted, opts.Evidence.TextBytes)
			}
			e.Note, ocrStatus = "", "Read sampled pages"
		} else {
			e.Note = joinNote(e.Note, note)
		}
	}
	return e, ocrStatus, ocrMS, ocrErr
}

func unresolvedPDF(s *session, opts scanSettings, path, name, override string, e evidence) bool {
	if s.manifest.Operation == scanMove {
		return !s.sortIndex.proposedLocation(path, e, assessment{}, false).Clear
	}
	d := decideWithRules(name, e, assessment{}, false, opts.Naming, override)
	return d.Unknown || d.Note != "" || d.Name == name && d.Outcome != "Name verified"
}

func prefetchEvidence(ctx context.Context, s *session, start int, opts scanSettings, vision bool) map[int]preparedEvidence {
	end := min(s.fileCount, start+opts.Resources.Workers)
	out := make(map[int]preparedEvidence)
	if start >= end {
		return out
	}
	type indexed struct {
		index int
		data  preparedEvidence
	}
	results := make(chan indexed, end-start)
	for i := start; i < end; i++ {
		go func(index int) {
			item := s.manifest.Items[index]
			result := indexed{index: index}
			defer func() { results <- result }()
			if item.Skip || ctx.Err() != nil || safeParent(s.manifest.Root, item.Path) != nil {
				return
			}
			st, err := fingerprint(item.Path)
			if err != nil || st.Dir {
				return
			}
			result.data = prepareEvidence(ctx, item.Path, filepath.Base(item.Path), stableCachePath(s.cacheDir, item.Path, vision, st), st, vision, opts)
		}(i)
	}
	for i := start; i < end; i++ {
		r := <-results
		if r.data.Stamp.ID != "" {
			out[r.index] = r.data
		}
	}
	return out
}
