package semantic

import (
	"errors"
	"sort"
)

// CoverageSample selects up to limit admitted candidates by explicit feature
// coverage, not semantic correctness. Lexical IDs break ties. Keep the
// alphabetical baseline whenever greedy coverage does not strictly exceed it.
func CoverageSample(candidates map[string][]string, limit int) ([]string, error) {
	if limit < 0 {
		return nil, errors.New("negative sample limit")
	}
	ids := make([]string, 0, len(candidates))
	sets := make(map[string]map[string]bool, len(candidates))
	postings := map[string][]string{}
	gains := map[string]int{}
	for id, features := range candidates {
		if id == "" {
			return nil, errors.New("empty candidate identity")
		}
		ids = append(ids, id)
		set := map[string]bool{}
		for _, feature := range features {
			if feature == "" {
				return nil, errors.New("empty feature identity")
			}
			if !set[feature] {
				set[feature] = true
				postings[feature] = append(postings[feature], id)
			}
		}
		sets[id] = set
		gains[id] = len(set)
	}
	sort.Strings(ids)
	limit = min(limit, len(ids))
	baseline := append([]string{}, ids[:limit]...)
	if limit == 0 || limit == len(ids) {
		return baseline, nil
	}
	baselineCovered := map[string]bool{}
	for _, id := range baseline {
		for feature := range sets[id] {
			baselineCovered[feature] = true
		}
	}
	chosen := map[string]bool{}
	covered := map[string]bool{}
	result := make([]string, 0, limit)
	for len(result) < limit {
		best := ""
		gain := -1
		for _, id := range ids {
			if !chosen[id] && gains[id] > gain {
				best, gain = id, gains[id]
			}
		}
		chosen[best] = true
		result = append(result, best)
		for feature := range sets[best] {
			if covered[feature] {
				continue
			}
			covered[feature] = true
			for _, id := range postings[feature] {
				gains[id]--
			}
		}
	}
	if len(covered) <= len(baselineCovered) {
		return baseline, nil
	}
	sort.Strings(result)
	return result, nil
}
