package semantic

import (
	"math"
	"testing"
)

func TestRankFoldersDistinctEvidenceAndStableOrder(t *testing.T) {
	query := Member{FileID: "query", Vectors: []Vector{{1, 0}}}
	members := []Member{
		{FileID: "query", Folder: "self", Vectors: []Vector{{1, 0}}},
		{FileID: "a", Folder: "A", Path: "a", Vectors: []Vector{{1, 0}}},
		{FileID: "a", Folder: "A", Path: "copy", Vectors: []Vector{{1, 0}}},
		{FileID: "b", Folder: "B", Path: "b", Vectors: []Vector{{0, 1}}},
	}
	scores := RankFolders(query, members)
	if len(scores) != 2 || scores[0].Folder != "A" || scores[0].Members != 1 || scores[0].Score != 1 || scores[1].Folder != "B" {
		t.Fatalf("unexpected ranking: %+v", scores)
	}
}

func TestRankFoldersRejectsMalformedVectors(t *testing.T) {
	valid := Member{FileID: "q", Vectors: []Vector{{1, 0}}}
	bad := [][]Vector{nil, {{}}, {{1}}, {{1, 0, 0}}, {{0, 0}}, {{float32(math.NaN()), 1}}, {{1, float32(math.Inf(1))}}, {{1, 0}, {1}}}
	for _, vectors := range bad {
		invalid := Member{FileID: "invalid", Folder: "bad", Vectors: vectors}
		if vectors != nil && len(vectors) == 1 && len(vectors[0]) == 1 {
			// A single finite one-dimensional vector is a valid query in isolation,
			// but incompatible with the two-dimensional member.
			if got := RankFolders(invalid, []Member{valid}); len(got) != 0 {
				t.Fatalf("accepted incompatible member: %+v", got)
			}
		} else if got := RankFolders(invalid, []Member{valid}); len(got) != 0 {
			t.Fatalf("invalid/incompatible query produced ranking: %+v", got)
		}
		good := Member{FileID: "invalid", Folder: "bad", Path: "valid", Vectors: []Vector{{1, 0}}}
		got := RankFolders(valid, []Member{invalid, good})
		if len(got) != 1 || got[0].Members != 1 || got[0].Witnesses[0] != "valid" {
			t.Fatalf("malformed witness contaminated or suppressed valid evidence: %+v", got)
		}
	}
}

func TestRankFoldersRejectsNonUnitVectors(t *testing.T) {
	q := Member{FileID: "q", Vectors: []Vector{{1, 0}}}
	for _, v := range []Vector{{2, 0}, {.5, 0}, {1, 1}, {math.MaxFloat32, 0}} {
		m := Member{FileID: "m", Folder: "A", Vectors: []Vector{v}}
		if got := RankFolders(q, []Member{m}); len(got) != 0 {
			t.Fatalf("accepted nonunit member: %+v", got)
		}
		if got := RankFolders(m, []Member{q}); len(got) != 0 {
			t.Fatalf("accepted nonunit query: %+v", got)
		}
	}
	m := Member{FileID: "m", Folder: "A", Vectors: []Vector{{.70710677, .70710677}}}
	q.Vectors = m.Vectors
	got := RankFolders(q, []Member{m})
	if len(got) != 1 || got[0].Score > 1 || got[0].Score < .99999 {
		t.Fatalf("rejected valid rounded unit vector: %+v", got)
	}
}
