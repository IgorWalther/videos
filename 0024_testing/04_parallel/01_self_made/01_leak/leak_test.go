package leak_test

import (
	"sync"
	"testing"
)

func TestGoLeak(t *testing.T) {
	go func() {
		t.Error("oops, test failed")
	}()

	go func() {
		t.Fatal("oops, fatal")
	}()
}

func TestGo(t *testing.T) {
	var wg sync.WaitGroup

	wg.Go(func() {
		// This is OK
		t.Error("1 != 2")
	})

	wg.Go(func() {
		// This is INVALID
		t.Fatal("1 != 2") // Calling FailNow does not stop those other goroutines.
	})

	wg.Wait()
}
