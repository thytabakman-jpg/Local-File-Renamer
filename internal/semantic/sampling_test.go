package semantic

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Exact shared fixture also exercised by Personal-Tools Tests/test_observe.py.
const coverageVectors = `[{"id":"diversity","candidates":{"a":["one"],"b":["one"],"c":["two","three"]},"limit":2,"expected":["a","c"]},{"id":"baseline_tie","candidates":{"a":["one"],"b":["one","two"],"c":["two"]},"limit":2,"expected":["a","b"]},{"id":"duplicates","candidates":{"a":["x","x"],"b":["x"],"c":["y"]},"limit":2,"expected":["a","c"]},{"id":"empty_features","candidates":{"b":[],"a":[]},"limit":1,"expected":["a"]},{"id":"zero","candidates":{"a":["x"]},"limit":0,"expected":[]},{"id":"large_limit","candidates":{"b":["x"],"a":["y"]},"limit":4,"expected":["a","b"]},{"id":"empty","candidates":{},"limit":2,"expected":[]},{"id":"unicode","candidates":{"z":["same"],"é":["same"],"α":["extra"]},"limit":2,"expected":["z","α"]}]`

func TestCoverageSampleSharedVectors(t *testing.T) {
	var rows []struct {
		ID         string
		Candidates map[string][]string
		Limit      int
		Expected   []string
	}
	if err := json.Unmarshal([]byte(coverageVectors), &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.ID, func(t *testing.T) {
			got, err := CoverageSample(r.Candidates, r.Limit)
			if err != nil || !reflect.DeepEqual(got, r.Expected) {
				t.Fatalf("%v %v expected %v", got, err, r.Expected)
			}
		})
	}
}
func TestCoverageSampleExhaustive(t *testing.T) {
	// Four candidates, three binary features: all 4096 finite ledgers.
	for mask := 0; mask < 4096; mask++ {
		c := map[string][]string{}
		ids := []string{"a", "b", "c", "d"}
		for i, id := range ids {
			c[id] = nil
			for j, x := range []string{"x", "y", "z"} {
				if mask&(1<<(i*3+j)) != 0 {
					c[id] = append(c[id], x)
				}
			}
		}
		for k := 0; k <= 4; k++ {
			got, err := CoverageSample(c, k)
			if err != nil || len(got) != k {
				t.Fatal(mask, k, got, err)
			}
			coverage := func(selected []string) int {
				s := map[string]bool{}
				for _, id := range selected {
					for _, x := range c[id] {
						s[x] = true
					}
				}
				return len(s)
			}
			if coverage(got) < coverage(ids[:k]) {
				t.Fatal("baseline regression", mask, k, got)
			}
			again, _ := CoverageSample(c, k)
			if !reflect.DeepEqual(got, again) {
				t.Fatal("unstable")
			}
		}
	}
}
func TestCoverageSampleInvalid(t *testing.T) {
	for _, c := range []map[string][]string{{"": {}}, {"a": {""}}} {
		if _, err := CoverageSample(c, 1); err == nil {
			t.Fatal("invalid input")
		}
	}
	if _, err := CoverageSample(nil, -1); err == nil {
		t.Fatal("negative limit")
	}
}
