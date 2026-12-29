package semantic

import "sort"

func baselineRankFolders(query Member, members []Member) []FolderScore {
	if len(query.Vectors) == 0 || !validVectors(query.Vectors, len(query.Vectors[0])) {
		return nil
	}
	dimension := len(query.Vectors[0])
	type hit struct {
		path  string
		score float64
	}
	groups := map[string][]hit{}
	seen := map[string]bool{}
	for _, member := range members {
		if member.Folder == "" || member.FileID == "" || member.FileID == query.FileID || !validVectors(member.Vectors, dimension) {
			continue
		}
		key := member.Folder + "\x00" + member.FileID
		if seen[key] {
			continue
		}
		seen[key] = true
		groups[member.Folder] = append(groups[member.Folder], hit{member.Path, memberScore(query.Vectors, member.Vectors)})
	}
	out := make([]FolderScore, 0, len(groups))
	for folder, hits := range groups {
		sort.Slice(hits, func(i, j int) bool {
			if hits[i].score != hits[j].score {
				return hits[i].score > hits[j].score
			}
			return hits[i].path < hits[j].path
		})
		s := FolderScore{Folder: folder, Members: len(hits)}
		n := min(3, len(hits))
		for _, h := range hits[:n] {
			s.Score += h.score
			s.Witnesses = append(s.Witnesses, h.path)
		}
		s.Score /= float64(n)
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Folder < out[j].Folder
	})
	return out
}
