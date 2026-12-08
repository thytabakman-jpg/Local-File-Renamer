// Package semantic ranks already-admitted semantic evidence without access to application state or files.
package semantic

import (
	"math"
	"sort"
)

// Vector is a normalized embedding supplied by the caller.
type Vector []float32

type Member struct {
	FileID, Path, Folder string
	Vectors              []Vector
}

type FolderScore struct {
	Folder    string
	Score     float64
	Members   int
	Witnesses []string
}

// validVectors rejects malformed evidence at the package boundary. Dimension
// is derived from the query so the package remains independent of any model.
func validVectors(vectors []Vector, dimension int) bool {
	if len(vectors) == 0 || dimension <= 0 {
		return false
	}
	for _, vector := range vectors {
		if len(vector) != dimension {
			return false
		}
		var normSquared float64
		for _, value := range vector {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return false
			}
			v := float64(value)
			normSquared += v * v
		}
		// Float32 normalization introduces rounding error, not arbitrary scale.
		if math.Abs(normSquared-1) > 1e-5 {
			return false
		}
	}
	return true
}

// One file contributes at most one score. Multiple segments preserve distinct
// topics; a single anomalously similar segment cannot represent the whole query.
func memberScore(query, member []Vector) float64 {
	if len(query) == 0 || len(member) == 0 {
		return -1
	}
	var total float64
	for _, q := range query {
		best := -1.0
		for _, v := range member {
			var score float64
			for i, x := range q {
				score += float64(x) * float64(v[i])
			}
			score = max(-1, min(1, score))
			if score > best {
				best = score
			}
		}
		total += best
	}
	return total / float64(len(query))
}

// Pure computation: callers admit current evidence, normalize vectors and freeze
// representative members. Never generates or authorizes a destination.
func RankFolders(query Member, members []Member) []FolderScore {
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
