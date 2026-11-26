package testing_order

import "testing"

func TestAB(t *testing.T) {
	t.Run("A", func(t *testing.T) {
		t.Parallel()
	})

	t.Run("B", func(t *testing.T) {
		t.Parallel()
	})
}

func TestCD(t *testing.T) {
	t.Run("C", func(t *testing.T) {
		t.Parallel()
	})

	t.Run("D", func(t *testing.T) {
		t.Parallel()
	})
}

func TestE(t *testing.T) {}
