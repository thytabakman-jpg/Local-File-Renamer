package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

// Frozen exhaustive top-two loop from folderIndex.location.
func lexicalTopTwo(f *folderIndex, paths []string, dir string, words map[string]bool) [2]folderMatch {
	var best, second folderMatch
	for _, candidate := range paths {
		if samePath(candidate, dir) {
			continue
		}
		match := folderMatch{candidate, f.folders[candidate].score(words, nil)}
		if best.Path == "" || match.Score > best.Score {
			second, best = best, match
		} else if second.Path == "" || match.Score > second.Score {
			second = match
		}
	}
	return [2]folderMatch{best, second}
}

func lexicalIndexFixture(n int) *folderIndex {
	f := &folderIndex{folders: make(map[string]*folderProfile), allPaths: make([]string, 0, n)}
	for i := 0; i < n; i++ {
		path := fmt.Sprintf("folder-%05d", i)
		f.allPaths = append(f.allPaths, path)
		f.folders[path] = &folderProfile{name: []string{fmt.Sprintf("word-%05d", i)}, titles: map[string]int{"common": 2, fmt.Sprintf("sample-%05d", i): 3}}
	}
	return f
}

func TestLexicalIndexExhaustiveTopTwo(t *testing.T) {
	// 20 folders ensure the index is active; three vary over every profile
	// defined by two name bits and two qualifying sample bits.
	for q := 0; q < 4; q++ {
		words := map[string]bool{}
		for w := 0; w < 2; w++ {
			if q&(1<<w) != 0 {
				words[fmt.Sprint(w)] = true
			}
		}
		for state := 0; state < 4096; state++ {
			f := lexicalIndexFixture(20)
			for i := 0; i < 3; i++ {
				p := &folderProfile{titles: map[string]int{}}
				mask := state >> (4 * i)
				for w := 0; w < 2; w++ {
					if mask&(1<<w) != 0 {
						p.name = append(p.name, fmt.Sprint(w))
					}
					if mask&(1<<(w+2)) != 0 {
						p.titles[fmt.Sprint(w)] = 2
					}
				}
				f.folders[f.allPaths[2+i]] = p
			}
			f.buildLexicalPostings()
			for _, dir := range []string{"other", f.allPaths[0], f.allPaths[2]} {
				got := lexicalTopTwo(f, f.lexicalCandidates(dir, words), dir, words)
				want := lexicalTopTwo(f, f.allPaths, dir, words)
				if got != want {
					t.Fatalf("q=%d state=%d dir=%q: got %v want %v", q, state, dir, got, want)
				}
			}
		}
	}
}

func TestLexicalIndexGeneratedAndFallback(t *testing.T) {
	r := rand.New(rand.NewSource(113))
	for trial := 0; trial < 200; trial++ {
		f := lexicalIndexFixture(20 + r.Intn(100))
		for _, p := range f.folders {
			for w := 0; w < 7; w++ {
				if r.Intn(8) == 0 {
					p.name = append(p.name, fmt.Sprint(w))
				}
				p.titles[fmt.Sprint(w)] = r.Intn(4)
			}
		}
		words := map[string]bool{fmt.Sprint(r.Intn(7)): true, fmt.Sprint(r.Intn(7)): false}
		dir := f.allPaths[r.Intn(len(f.allPaths))]
		f.buildLexicalPostings()
		if got, want := lexicalTopTwo(f, f.lexicalCandidates(dir, words), dir, words), lexicalTopTwo(f, f.allPaths, dir, words); got != want {
			t.Fatalf("trial %d: got %v want %v", trial, got, want)
		}
		if got := f.lexicalCandidates(dir, map[string]bool{"common": true}); !reflect.DeepEqual(got, f.allPaths) {
			t.Fatal("dense query did not fall back")
		}
	}
	f := lexicalIndexFixture(3)
	f.buildLexicalPostings()
	if !reflect.DeepEqual(f.lexicalCandidates("other", nil), f.allPaths) {
		t.Fatal("small folder set did not fall back")
	}
	f = lexicalIndexFixture(30)
	f.buildLexicalPostings()
	got := f.lexicalCandidates("other", map[string]bool{"word-00020": true})
	if len(got) != 3 || !sort.StringsAreSorted(got) {
		t.Fatal(got)
	}
}

func BenchmarkLexicalIndex(b *testing.B) {
	f := lexicalIndexFixture(1000)
	f.buildLexicalPostings()
	for _, q := range []struct {
		name  string
		words map[string]bool
	}{{"sparse", map[string]bool{"word-00500": true, "sample-00501": true, "unmatched": true}}, {"dense", map[string]bool{"common": true, "word-00500": true}}} {
		b.Run(q.name+"/exhaustive", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexicalTopTwo(f, f.allPaths, "other", q.words)
			}
		})
		b.Run(q.name+"/indexed", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexicalTopTwo(f, f.lexicalCandidates("other", q.words), "other", q.words)
			}
		})
	}
	b.Run("build", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			f.buildLexicalPostings()
		}
	})
}
