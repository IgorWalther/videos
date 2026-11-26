package main

import (
	"testing"
)

func TestWithBenchmarks(t *testing.T) {
	// t.Parallel()
	res := testing.Benchmark(func(b *testing.B) {

	})

	res.NsPerOp()
	res.AllocsPerOp()

	// testing.AllocsPerRun()
	// testing.RunBenchmarks()
}
