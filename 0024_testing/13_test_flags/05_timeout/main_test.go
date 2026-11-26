package main

import (
	"testing"
	"time"
)

// -timeout d
// If a test binary runs longer than duration d, panic.
// If d is 0, the timeout is disabled.
// The default is 10 minutes (10m).

// go test -v -run=^TestPerf -timeout=1s ./...

func TestPerf(t *testing.T) {
	time.Sleep(10 * time.Second)
}
