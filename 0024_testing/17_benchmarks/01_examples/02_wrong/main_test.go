package wrong

import "testing"

func BenchmarkWrongRecursive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		recursiveFunc(b.N)
	}
}

func recursiveFunc(a int) {

}

func TestWrongComparison(t *testing.T) {
	// t.Parallel() !!!
	res := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			recursiveFunc(i)
		}
	})

	//emulator := testing.Benchmark(func(b *testing.B) {
	//
	//})

	if res.NsPerOp() <= 1000 {
	}
}

func BenchmarkWrongSingleAction(b *testing.B) {
	recursiveFunc(1_000_000)
}
