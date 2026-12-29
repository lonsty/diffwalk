package ui

import (
	"fmt"
	"math"
	"testing"
)

func TestItoaMatchesFmtSprint(t *testing.T) {
	for _, n := range []int{math.MinInt, -1000000, -42, -1, 0, 1, 7, 42, 1000, 123456789, math.MaxInt} {
		if got, want := itoa(n), fmt.Sprint(n); got != want {
			t.Fatalf("itoa(%d) = %q, want %q", n, got, want)
		}
	}
}
