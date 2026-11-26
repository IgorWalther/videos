package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWithDefer(t *testing.T) {
	f, err := os.CreateTemp("", "example")
	require.NoError(t, err)

	defer func() {
		require.NoError(t, os.Remove(f.Name()))
	}()

	t.Run("A", func(t *testing.T) {
		t.Parallel()

		_, err := os.Stat(f.Name())
		require.NoError(t, err)
	})

	t.Run("B", func(t *testing.T) {
		t.Parallel()

		_, err := os.Stat(f.Name())
		require.NoError(t, err)
	})
}

func TestWithCleanup(t *testing.T) {
	f, err := os.CreateTemp("", "example")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		os.Remove(f.Name())
	})

	t.Run("A", func(t *testing.T) {
		t.Parallel()

		_, err := os.Stat(f.Name())
		require.NoError(t, err)
	})

	t.Run("B", func(t *testing.T) {
		t.Parallel()

		_, err := os.Stat(f.Name())
		require.NoError(t, err)
	})
}
