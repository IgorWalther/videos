package _5_other

import (
	"testing"
	"unsafe"
)

// go test -bench=. -benchmem -benchtime=100x
func BenchmarkWithTimer(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		b.StopTimer()
		var a int
		s := make([]int64, 1000)
		b.StartTimer()
		// or ResetTimer

		a += len(s)
	}
}

// go test -bench=. -benchmem -cpu=x
func BenchmarkParallel(b *testing.B) {
	b.SetParallelism(2)
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		// no timer settings here

		for pb.Next() {
			// action
		}
	})
}

func BenchmarkZeroCopyConverter(b *testing.B) {
	b.StopTimer()
	s := make([]byte, 10_000_000)
	b.StartTimer()

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		zeroCopyConverter(s)
	}
}

func zeroCopyConverter(bigSlice []byte) []byte {
	str := unsafe.String(unsafe.SliceData(bigSlice), len(bigSlice))
	s := unsafe.Slice(unsafe.StringData(str), len(str))

	return s
}
