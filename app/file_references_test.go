package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelativeMarkdownReferenceScope(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "notes", "index.md")
	text := "[one](../assets/one%20file.md#heading) ![image](../assets/a.png) [repeat](../assets/a.png) [web](https://example.com/x) [outside](../../secret.md) [anchor](#local) [absolute](/tmp/file)"
	got := relativeMarkdownTargets(root, src, text)
	if len(got) != 2 || !samePath(got[0], filepath.Join(root, "assets", "one file.md")) || !samePath(got[1], filepath.Join(root, "assets", "a.png")) {
		t.Fatal(got)
	}
}

func TestReferenceReadHonoursActualRemainingBudget(t *testing.T) {
	for _, remaining := range []int{0, 1, 4096, referenceByteLimit, referenceByteLimit + 1, referenceTotalLimit} {
		reader := bytes.NewReader(make([]byte, referenceByteLimit+4096))
		before := reader.Len()
		got, err := readReferenceBytes(context.Background(), reader, remaining)
		want := min(referenceByteLimit+1, remaining)
		if err != nil || len(got) != want || before-reader.Len() != want {
			t.Fatalf("remaining=%d read=%d actual=%d err=%v", remaining, len(got), before-reader.Len(), err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reader := strings.NewReader("unread")
	if _, err := readReferenceBytes(ctx, reader, 1); !errors.Is(err, context.Canceled) || reader.Len() != 6 {
		t.Fatalf("cancelled read: %v, remaining %d", err, reader.Len())
	}
}

func TestReferenceSnapshotRejectsChangedRun(t *testing.T) {
	root := t.TempDir()
	s := &session{manifest: manifest{Root: root, Items: []entry{
		{Path: filepath.Join(root, "target.md")}, {Path: filepath.Join(root, "source.md")},
		{Path: filepath.Join(root, "skip.md"), Skip: true}, {Path: filepath.Join(root, "other.txt")},
	}}, fileCount: 4, plans: make([]record, 4)}
	a := &application{s: s, v: view{Job: "test"}}
	review, err := a.snapshotReferenceReview(context.Background(), "test", 0)
	if err != nil || review.eligible != 3 || len(review.paths) != 2 {
		t.Fatalf("%+v %v", review, err)
	}
	if !a.referenceReviewCurrent(review) {
		t.Fatal("unchanged run rejected")
	}
	s.undoCount++
	if a.referenceReviewCurrent(review) {
		t.Fatal("undo accepted stale review")
	}
	s.undoCount--
	s.planRevision++
	if a.referenceReviewCurrent(review) {
		t.Fatal("revision accepted stale review")
	}
	s.planRevision--
	a.v.Busy = true
	if a.referenceReviewCurrent(review) {
		t.Fatal("busy run accepted stale review")
	}
	a.v.Busy = false
	a.s = &session{}
	if a.referenceReviewCurrent(review) {
		t.Fatal("replaced session accepted stale review")
	}
}

func TestReferenceReviewReportsInboundAndOutbound(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.md")
	incoming := filepath.Join(root, "incoming.md")
	writeTestFile(t, target, "[other](other.txt)")
	writeTestFile(t, incoming, "[target](target.md)")
	s := &session{manifest: manifest{Root: root, Items: []entry{{Path: target}, {Path: incoming}}}, fileCount: 2, plans: make([]record, 2)}
	a := &application{s: s, v: view{Job: "test"}}
	got, err := a.checkFileReferences(context.Background(), "test", 0)
	if err != nil || len(got.Groups) != 2 || len(got.Groups[0].Files) != 1 || got.Groups[0].Files[0] != "incoming.md" ||
		len(got.Groups[1].Files) != 1 || got.Groups[1].Files[0] != "other.txt" || !strings.Contains(got.Message, "inspected 2 of 2") {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestReferenceReviewIncludesDefinitionsAndHTML(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "notes", "index.md")
	text := "[ref]: ../a.md#anchor \"title\"\n[another]: <../two%20words.md>\n<a href='../b.md#part'>b</a>\n<img src=\"../c.png\">\n[web]: https://example.com/a\n<a href='../../outside.md'>outside</a>"
	got := relativeMarkdownTargets(root, path, text)
	want := []string{"a.md", "two words.md", "b.md", "c.png"}
	if len(got) != len(want) { t.Fatal(got) }
	for i, name := range want {
		if !samePath(got[i], filepath.Join(root, name)) { t.Fatal(got) }
	}
}

func TestReferenceReviewPrioritizesSelectedMarkdownBeyondFileLimit(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.md")
	incoming := filepath.Join(root, "incoming.md")
	writeTestFile(t, target, "[outgoing](other.txt)")
	writeTestFile(t, incoming, "[target](target.md)")
	items := []entry{{Path: incoming}}
	for i := 1; i < referenceFileLimit; i++ {
		items = append(items, entry{Path: filepath.Join(root, fmt.Sprintf("missing-%d.md", i))})
	}
	items = append(items, entry{Path: target})
	s := &session{manifest: manifest{Root: root, Items: items}, fileCount: len(items), plans: make([]record, len(items))}
	a := &application{s: s, v: view{Job: "test"}}
	review, err := a.snapshotReferenceReview(context.Background(), "test", len(items)-1)
	if err != nil || review.eligible != len(items) || len(review.paths) != referenceFileLimit || review.paths[0] != target {
		t.Fatalf("selected file not prioritized within budget: %v, %v", review.eligible, err)
	}
	got, err := a.checkFileReferences(context.Background(), "test", len(items)-1)
	if err != nil || len(got.Groups) != 2 || len(got.Groups[0].Files) != 1 || got.Groups[0].Files[0] != "incoming.md" ||
		len(got.Groups[1].Files) != 1 || got.Groups[1].Files[0] != "other.txt" || !strings.Contains(got.Message, fmt.Sprintf("inspected 2 of %d", len(items))) {
		t.Fatalf("reference coverage: %+v %v", got, err)
	}
}
