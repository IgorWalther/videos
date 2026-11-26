package main

import (
	"testing"
	"time"
)

func TestPerf(t *testing.T) {
	if testing.Short() {
		// Лучше через build tags
		// Skip, например, если сейчас сломан, но нужно срочно выкатить фичу/фикс
		t.Skip("skip long - running test")
	}

	time.Sleep(10 * time.Second)
}
