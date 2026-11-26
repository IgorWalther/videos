package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// -json
// Convert test output to JSON suitable for automated processing.

// go test -v -json ./... > test_results.json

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
