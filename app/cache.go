package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"reflect"
)

// Evidence format version is independent of the application release.
const evidenceVersion = "3.6.0"
const assessmentVersion = "2.8.0-llama-b12588"

type assessmentCache struct {
	Deepened                           bool   `json:",omitempty"`
	MediaSampled                       bool   `json:",omitempty"`
	MediaTools                         string `json:",omitempty"`
	Stamp                              stamp
	EvidenceVersion, AssessmentVersion string
	Evidence                           evidence
	OCR                                string
	Model                              *assessment
	Kind                               string
	Rules                              namingRules
	EvidenceConfig                     evidenceSettings
	AIConfig                           aiSettings
	DecodeMemory                       int
	OCRModel                           string
	Move                               *cachedMoveTopic `json:",omitempty"`
}

type cachedMoveTopic struct {
	Version, ModelKey string
	AI                aiSettings
	Assessment        assessment
}

const moveTopicVersion = "2"

func localEvidenceSettings(config evidenceSettings) evidenceSettings {
	config.OnlineDates = ""
	return config
}

// Cache admission is shared; sampled media additionally requires matching tools.
func (c assessmentCache) matchesEvidence(opts scanSettings) bool {
	return localEvidenceSettings(c.EvidenceConfig) == localEvidenceSettings(opts.Evidence) && c.DecodeMemory == opts.Resources.DecodeMemoryMiB &&
		(c.OCRModel == "" || opts.Evidence.OCREngine != "tesseract" && c.OCRModel == modelCacheKey(opts.AI.Model) && c.AIConfig == opts.AI)
}

func (c assessmentCache) matchesModel(opts scanSettings) bool {
	return opts.Cache.ReuseAssessment && c.Model != nil && c.AIConfig == opts.AI && c.AssessmentVersion == assessmentVersion && c.Kind == modelCacheKey(opts.AI.Model)
}

func (c assessmentCache) matchesNamingModel(opts scanSettings) bool {
	return c.matchesModel(opts) && reflect.DeepEqual(c.Rules, opts.Naming)
}

func (c *assessmentCache) storeModel(a assessment, opts scanSettings) {
	c.Model, c.AssessmentVersion, c.Kind, c.AIConfig = &a, assessmentVersion, modelCacheKey(opts.AI.Model), opts.AI
}

func evidenceCache(pre preparedEvidence, e evidence, ocr string, opts scanSettings) assessmentCache {
	if pre.Reused {
		return pre.Cached
	}
	cached := assessmentCache{Deepened: pre.Deepened, Stamp: pre.Stamp, EvidenceVersion: evidenceVersion, Evidence: e, OCR: ocr,
		EvidenceConfig: opts.Evidence, DecodeMemory: opts.Resources.DecodeMemoryMiB, AIConfig: opts.AI}
	if ocr == "Read sampled pages" {
		cached.OCRModel = modelCacheKey(opts.AI.Model)
	}
	return cached
}

func cachePath(dir, path string, vision bool) string {
	if dir == "" {
		return ""
	}
	mode := "text:"
	if vision {
		mode = "vision:"
	}
	key := sha256.Sum256([]byte(mode + path))
	return filepath.Join(dir, hex.EncodeToString(key[:])+".json")
}

func readCache(path string, st stamp) (assessmentCache, bool) {
	data, err := readBoundedLocalFile(path, 2<<20)
	if err != nil {
		return assessmentCache{}, false
	}
	var c assessmentCache
	if json.Unmarshal(data, &c) != nil || c.Stamp != st || c.EvidenceVersion != evidenceVersion {
		return assessmentCache{}, false
	}
	return c, true
}

// Keep filename-dependent assessments separate after renames, but allow a
// move with the same basename and filesystem identity to reuse them.
// The complete stamp and evidence/model settings are still checked on read.
func stableCachePath(dir, path string, vision bool, st stamp) string {
	if st.ID == "" {
		return cachePath(dir, path, vision)
	}
	return cachePath(dir, "stable-v1:"+st.ID+"\x00"+filepath.Base(path), vision)
}

func modelCacheKey(selection string) string {
	label, _, resources := modelProfileFor(selection)
	for _, resource := range resources {
		label += ":" + resource.sum
	}
	return label
}
