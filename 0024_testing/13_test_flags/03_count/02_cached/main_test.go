package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// To disable test caching, use any test flag
// or argument other than the cacheable flags. The idiomatic way to disable
// test caching explicitly is to use -count=1.

// go test -v -count 1 ./...
// go test -v -count=1 ./...

func TestCached1(t *testing.T) {
	require.Equal(t, 2, 2)
}

func TestCached2(t *testing.T) {
	require.Equal(t, 2, 2)
}

func TestCached3(t *testing.T) {
	require.Equal(t, 2, 2)
}

func TestCached4(t *testing.T) {
	require.Equal(t, 2, 2)
}

func TestCached5(t *testing.T) {
	require.Equal(t, 2, 2)
}
