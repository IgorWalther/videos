package testing_order

import (
	"net"
	"testing"
	"time"
)

func TestAB(t *testing.T) {
	// t.Parallel()
	bindPort(t)

	t.Run("A", func(t *testing.T) {
		t.Parallel()
		time.Sleep(time.Millisecond * 500)
	})

	t.Run("B", func(t *testing.T) {
		t.Parallel()
		time.Sleep(time.Millisecond * 500)
	})

	time.Sleep(time.Millisecond * 500)
}

func TestCD(t *testing.T) {
	// t.Parallel()
	bindPort(t)

	t.Run("C", func(t *testing.T) {
		t.Parallel()
		time.Sleep(time.Millisecond * 500)
	})

	t.Run("D", func(t *testing.T) {
		t.Parallel()
		time.Sleep(time.Millisecond * 500)
	})

	time.Sleep(time.Millisecond * 500)
}

func TestE(t *testing.T) {
	bindPort(t)
	time.Sleep(time.Millisecond * 500)
}

func bindPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:45678")

	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}

	t.Cleanup(func() {
		ln.Close()
	})

	time.Sleep(300 * time.Millisecond)
}
