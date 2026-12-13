package main

import (
	"math/big"
	"strings"
	"testing"
)

func TestVersionMathExactOrder(t *testing.T) {
	versions := []string{"?", "0", "1", "1.0.0", "1.2", "1.10", "1.0002", "2", "999999999999999999999999", "1000000000000000000000000", "1.9223372036854775808", "1.9223372036854775809"}
	oracle := func(a, b string) int {
		left, right := strings.Split(a, "."), strings.Split(b, ".")
		for i := 0; i < max(len(left), len(right)); i++ {
			x, y := new(big.Int), new(big.Int)
			if i < len(left) && left[i] != "?" {
				x.SetString(left[i], 10)
			}
			if i < len(right) && right[i] != "?" {
				y.SetString(right[i], 10)
			}
			if c := x.Cmp(y); c != 0 {
				return c
			}
		}
		return 0
	}
	for _, a := range versions {
		for _, b := range versions {
			if got, want := compareVersionNumbers(a, b), oracle(a, b); got != want {
				t.Fatalf("%q vs %q: got %d want %d", a, b, got, want)
			}
			for _, c := range versions {
				if compareVersionNumbers(a, b) <= 0 && compareVersionNumbers(b, c) <= 0 && compareVersionNumbers(a, c) > 0 {
					t.Fatalf("non-transitive: %q %q %q", a, b, c)
				}
			}
		}
	}
}
