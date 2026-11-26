package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -v ./...

// -v
// Verbose output: log all tests as they are run. Also print all
// text from Log and Logf calls even if the test succeeds.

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
