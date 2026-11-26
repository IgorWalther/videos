package coverage

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -coverprofile=coverage.out ./...

// -covermode=set      # просто факт выполнения
// -covermode=count    # сколько раз выполнено
// -covermode=atomic   # thread-safe

// go test -coverprofile=coverage.out
// go tool cover -html=coverage.out

// go test -cover

func TestFizzBuzz(t *testing.T) {
	var tests = []struct {
		input int
		want  string
	}{
		{15, "FizzBuzz"},
	}

	for _, test := range tests {
		assert.Equal(t, test.want, fizzbuzz(test.input))
	}
}

func BenchmarkFizzBuzz(b *testing.B) {
	for i := 0; i < b.N; i++ {
		fizzbuzz(i)
	}
}
