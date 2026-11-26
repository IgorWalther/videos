package main

import (
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"testing"
)

func inspectMallocs(t *testing.T, f func()) int {
	debug.SetGCPercent(-1)
	t.Cleanup(func() {
		debug.SetGCPercent(100)
	})

	var result int

	for range 100 {
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		before := stats.Mallocs

		f()

		runtime.ReadMemStats(&stats)
		after := stats.Mallocs

		result = max(result, int(after-before))
	}

	return result
}

func inspectNumGoroutines(t *testing.T, f func()) int64 {
	t.Helper()

	wg := new(sync.WaitGroup)

	before := atomic.Int64{}
	before.Store(int64(runtime.NumGoroutine()))

	after := atomic.Int64{}
	after.Store(before.Load())

	done := atomic.Bool{}
	wg.Go(func() {
		f()
		done.Store(true)
	})

	wg.Go(func() {
		for !done.Load() {
			after.Store(max(after.Load(), int64(runtime.NumGoroutine())))
		}
	})

	wg.Wait()
	return after.Load() - before.Load() - 1
}
