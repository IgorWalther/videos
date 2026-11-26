package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// -skip regexp
// go test -v -skip ^Test5$ ./...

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
