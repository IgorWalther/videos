package packageA

import (
	"net"
	"os"
	"testing"
	"time"
)

func TestPackageParallelism(t *testing.T) {
	t.Parallel()

	ln, err := net.Listen("tcp", "127.0.0.1:45678")

	if err != nil {
		t.Fatalf("listen failed: %v, pid: %d", err, os.Getpid())
	}

	defer ln.Close()

	time.Sleep(500 * time.Millisecond)
}
