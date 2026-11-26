package add

// package add_test

import (
	"fmt"
	"math"
	"testing"
)

import (
	"github.com/stretchr/testify/require"
)

// Test files that declare a package with the suffix "_test" will be compiled as a
// separate package, and then linked and run with the main test binary.

func TestAddTDT(t *testing.T) {
	var tests = []struct {
		a    int
		b    int
		want int
	}{
		{
			a:    1,
			b:    2,
			want: 3,
		},
		{
			a:    2,
			b:    3,
			want: 5,
		},
		{
			a:    0,
			b:    0,
			want: 0,
		},
		{
			a:    math.MinInt,
			b:    math.MaxInt,
			want: -1,
		},
	}

	for a := -30; a <= -1; a++ {
		for b := 1; b <= 10; b++ {
			tests = append(tests, struct {
				a, b int
				want int
			}{
				a:    a,
				b:    b,
				want: a + b,
			})
		}
	}

	for _, tc := range tests {

		t.Run(fmt.Sprintf("Test %d + %d", tc.a, tc.b), func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, add(tc.a, tc.b), "wrong result")
		})
	}
}
