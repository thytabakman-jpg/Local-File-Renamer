package semantic

import "testing"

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
