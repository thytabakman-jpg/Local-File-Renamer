package main

import (
	"os"
	"time"
)

type entry struct {
	Path         string
	Folder, Skip bool
	Note         string
	Hash         string `json:",omitempty"`
	Modified     int64  `json:",omitempty"`
}
type manifest struct {
	Inventory                         *inventoryCounts `json:",omitempty"`
	Operation                         scanOperation    `json:",omitempty"`
	Root                              string
	Items                             []entry
	Created                           time.Time
	Preview, RenameFolders            bool
	Auto, RepairMetadata, SortFolders bool
	Partial                           bool
	Rules                             *namingRules  `json:",omitempty"`
	Settings                          *scanSettings `json:",omitempty"`
}
type stamp struct {
	Dir            bool
	Size, Modified int64
	ID             string
}
type move struct {
	From, To                   string
	Stamp                      stamp
	SourceParent, TargetParent string `json:",omitempty"`
	NewFolder                  bool   `json:",omitempty"`
	TargetAncestor             string `json:",omitempty"`
}
type renameMode uint8

const (
	batchRename renameMode = iota
	automaticRename
	singleRename
)

type record struct {
	Type                                         string
	At                                           time.Time `json:",omitzero"`
	Clock                                        scanClock `json:",omitzero"`
	RenameMS                                     int64     `json:",omitempty"`
	Index                                        int
	Status, Note, Path                           string
	Kind, Decision, Reason, OverrideKind         string                    `json:",omitempty"`
	Move                                         *move                     `json:",omitempty"`
	Inspection                                   inspection                `json:",omitempty"`
	Digest, TextDigest, EquivalentDigest         string                    `json:",omitempty"`
	Stamp                                        stamp                     `json:",omitempty"`
	Unknown, Auto, Partial, AutoValidated, Rough bool                      `json:",omitempty"`
	Metadata                                     *metadataEdit             `json:",omitempty"`
	Transaction                                  *metadataTransaction      `json:",omitempty"`
	Selection                                    []int                     `json:",omitempty"`
	Excluded                                     []int                     `json:",omitempty"`
	MoveOverrides                                []approvedMoveDestination `json:",omitempty"`
	BatchID                                      string                    `json:",omitempty"`
	ExactBatch                                   *exactRecycleBatch        `json:",omitempty"`
}
type indexedMove struct {
	move     move
	position int
	reason   string
}
type session struct {
	filesAssessed, filesSkipped, filesVerified, filesNotAssessed, filesKept int
	dir, cacheDir                                                           string
	online                                                                  *onlineLookup
	planRevision                                                            uint64
	planVersions                                                            []uint64
	selection                                                               []int
	operationError                                                          string
	undoFailures                                                            int
	clock                                                                   scanClock
	clockLast                                                               time.Time
	outcomes                                                                map[int]record
	manifest                                                                manifest
	log                                                                     *os.File
	index, renamed, kept, skipped, recycled, moved                          int
	flags                                                                   []record
	moves                                                                   []move
	pending                                                                 *record
	undoCount                                                               int
	byItem, automaticMoves                                                  map[int]indexedMove
	folderByPath                                                            map[string]indexedMove
	versionGroups                                                           map[string][]int
	imageVersions                                                           map[int]string
	uncertainImageVersions                                                  map[int]bool
	plans                                                                   []record
	planFlags                                                               []record
	proposedNames                                                           map[string]string
	proposedTargets                                                         map[string]bool
	partial                                                                 bool
	applyThrough, fileCount                                                 int
	resolvedPlanFlags                                                       int
	sortIndex                                                               *folderIndex
	relocationParents                                                       map[string]bool
	autoCompleted                                                           map[int]bool
	autoHeld                                                                map[int]bool
	plansByParent                                                           map[string][]record
	moveIndexByTarget                                                       map[string]int
	excluded                                                                map[int]bool
	metadataIndex, metadataUndone                                           int
	metadataPlans, repaired                                                 []record
	restoredStamps                                                          map[int]stamp
	exactBatches                                                            map[string]*exactRecycleBatch
	batchRecycled                                                           map[string]map[int]bool
	recycleErrors                                                           map[int]bool
}
