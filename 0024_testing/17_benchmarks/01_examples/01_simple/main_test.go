package simple

import "testing"

// go test -bench=. -benchmem ./...
func BenchmarkSimple(b *testing.B) {
	b.ReportAllocs()

	// Loop resets the benchmark timer the first time it is called in a benchmark,
	// for i := 0; i < b.N; i++ {}

	for b.Loop() {
		foo()
	}
}

func foo() string {
	return "@igoroutine"
}
