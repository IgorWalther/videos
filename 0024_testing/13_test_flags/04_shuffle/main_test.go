package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// -shuffle off,on,N
// Randomize the execution order of tests and benchmarks.
// It is off by default. If -shuffle is set to on, then it will seed
// the randomizer using the system clock. If -shuffle is set to an
// integer N, then N will be used as the seed value. In both cases,
// the seed will be reported for reproducibility.

// go test -shuffle=27 -v ./... for debug
// go test -shuffle=on -v ./...

func Test1(t *testing.T) {
	require.Equal(t, 2, 2)
}

func Test2(t *testing.T) {
	require.Equal(t, 2, 2)
}

func Test3(t *testing.T) {
	require.Equal(t, 2, 2)
}

func Test4(t *testing.T) {
	require.Equal(t, 2, 2)
}

func Test5(t *testing.T) {
	require.Equal(t, 2, 2)
}
