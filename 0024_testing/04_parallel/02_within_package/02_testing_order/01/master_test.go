package testing_order

import (
	"testing"
)

// for each test:
//     run test in goroutine
//     if test calls t.Parallel():
//         block it
//         put into parallel queue
//
// after starting all top-level tests:
//     release parallel queue

// Почему такая схема?

// A parallel test never runs concurrently with a sequential test and its execution is suspended until its calling
// test function, that of the parent test, has returned.

// go test -count=1 ./...

func TestMaster(t *testing.T) {
	t.Run("A", func(t *testing.T) {
		t.Parallel()
	})

	t.Run("B", func(t *testing.T) {
		t.Parallel()
	})

	t.Run("C", func(t *testing.T) {})
}
