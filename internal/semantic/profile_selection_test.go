package semantic

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func selectionFixture(seed int64, folders, perFolder, dim int) (Member, []Member) {
	r := rand.New(rand.NewSource(seed))
	vector := func() Vector {
		v := make(Vector, dim)
		var norm float64
		for i := range v {
			v[i] = float32(r.Intn(9) - 4)
			norm += float64(v[i]) * float64(v[i])
		}
		if norm == 0 {
			v[0] = 1
			norm = 1
		}
		for i := range v {
			v[i] /= float32(math.Sqrt(norm))
		}
		return v
	}
	q := Member{FileID: "query", Folder: "Inbox", Vectors: []Vector{vector(), vector()}}
	var ms []Member
	for f := 0; f < folders; f++ {
		for i := 0; i < perFolder; i++ {
			m := Member{FileID: fmt.Sprintf("%d/%d", f, i), Folder: fmt.Sprint(f), Path: fmt.Sprintf("%d/%03d", f, i), Vectors: []Vector{vector()}}
			if i%9 == 0 {
				m.Vectors = append(m.Vectors, vector())
			}
			ms = append(ms, m)
		}
	}
	return q, ms
}
func TestBoundedWitnessSelectionMatchesBaseline(t *testing.T) {
	for seed := int64(0); seed < 200; seed++ {
		q, ms := selectionFixture(seed, 1+int(seed%11), 1+int(seed%40), 1+int(seed%8))
		ms = append(ms, ms[0], Member{FileID: q.FileID, Folder: "self", Vectors: q.Vectors}, Member{FileID: "invalid", Folder: "bad", Vectors: []Vector{{float32(math.NaN())}}}, Member{FileID: "", Folder: "bad", Vectors: q.Vectors})
		rand.New(rand.NewSource(seed+1000)).Shuffle(len(ms), func(i, j int) { ms[i], ms[j] = ms[j], ms[i] })
		if got, want := RankFolders(q, ms), baselineRankFolders(q, ms); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: got %v, want %v", seed, got, want)
		}
	}
}
func TestBoundedWitnessSelectionTies(t *testing.T) {
	q := Member{FileID: "q", Vectors: []Vector{{1, 0}}}
	var ms []Member
	for i := 9; i >= 0; i-- {
		ms = append(ms, Member{FileID: fmt.Sprint(i), Path: fmt.Sprint(i), Folder: "A", Vectors: []Vector{{1, 0}}})
	}
	got := RankFolders(q, ms)
	if len(got) != 1 || got[0].Members != 10 || !reflect.DeepEqual(got[0].Witnesses, []string{"0", "1", "2"}) {
		t.Fatal(got)
	}
}
func BenchmarkWitnessSelection(b *testing.B) {
	for _, dim := range []int{8, 384} {
		q, ms := selectionFixture(42, 40, 40, dim)
		for _, v := range []struct {
			name string
			f    func(Member, []Member) []FolderScore
		}{{"baseline", baselineRankFolders}, {"bounded", RankFolders}} {
			b.Run(fmt.Sprintf("%d/%s", dim, v.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					v.f(q, ms)
				}
			})
		}
	}
}

// Exhaustively compare all sequences of up to six witnesses over three exact
// score levels, including tie breaks, with the frozen full-sort oracle.
func TestBoundedWitnessSelectionExhaustive(t *testing.T) {
	q := Member{FileID: "q", Vectors: []Vector{{1, 0}}}
	vs := []Vector{{-1, 0}, {0, 1}, {1, 0}}
	count := 0
	var walk func([]Member)
	walk = func(ms []Member) {
		count++
		if got, want := RankFolders(q, ms), baselineRankFolders(q, ms); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		if len(ms) == 6 {
			return
		}
		for _, v := range vs {
			p := fmt.Sprint(6 - len(ms))
			walk(append(ms, Member{FileID: p, Path: p, Folder: "A", Vectors: []Vector{v}}))
		}
	}
	walk(nil)
	if count != 1093 {
		t.Fatal(count)
	}
}
