package performancecomparison

import "testing"

const iterations = 50_000_000

func run(iterations int) uint64 {
	var acc uint64 = 1469598103934665603
	for i := 0; i < iterations; i++ {
		acc ^= uint64(i) + 0x9e3779b97f4a7c15
		acc *= 1099511628211
		acc ^= acc >> 32
	}
	return acc
}

// Keep the result observable even when run is inlined (including Go 1.22).
var benchmarkResult uint64

func BenchmarkRun(b *testing.B) {
	for i := 0; i < b.N; i++ {
		benchmarkResult = run(iterations)
	}
}

func TestRunIsStable(t *testing.T) {
	got := run(1024)
	if want := uint64(4464862396632844587); got != want {
		t.Fatalf("run(1024) = %d, want %d", got, want)
	}
}
