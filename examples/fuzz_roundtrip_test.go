package main

import (
	"math"
	"strconv"
	"testing"
)

func FuzzParseIntRoundTrip(f *testing.F) {
	for _, seed := range []int64{0, -42, math.MinInt64, math.MaxInt64} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, want int64) {
		text := strconv.FormatInt(want, 10)
		got, err := strconv.ParseInt(text, 10, 64)
		if err != nil || got != want {
			t.Fatalf("round trip(%d): got %d, err %v", want, got, err)
		}
	})
}
