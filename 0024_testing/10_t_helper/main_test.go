package helper

import (
	"testing"
)

func isLess(t *testing.T, a, b int) bool {
	t.Helper()

	if a >= b {
		t.Errorf("%d geq than %d", a, b)
	}

	return true
}

func TestLess(t *testing.T) {
	isLess(t, 1, 3)
	isLess(t, 5, 3)
}
