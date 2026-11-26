package packageB

import (
	utils "demo"
	"log"
	"os"
	"testing"
	"time"
)

func TestPackageParallelism(t *testing.T) {
	t.Parallel()

	const value = 2
	utils.GlobalVariable.Store(value)
	log.Println(os.Getpid())

	for range 1000 {
		if v := utils.GlobalVariable.Load(); v != value {
			t.Errorf("expected %d, got %d", value, v)
		}

		time.Sleep(time.Millisecond)
	}
}
