package add

import (
	"fmt"
	"math"
	"sync"
	"testing"
	"time"
)

func TestAddParallel(t *testing.T) {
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
		for b := 1; b <= 1000; b++ {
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

	wg := new(sync.WaitGroup)
	for _, tc := range tests {
		// Pool?

		wg.Go(func() {
			if got := Add(tc.a, tc.b); got != tc.want {
				t.Errorf("wrong result: want %d, got %d", tc.want, got)
			}

			time.Sleep(time.Millisecond * 10) // http request
			fmt.Printf("Test: %d + %d = %d\n", tc.a, tc.b, tc.want)
		})
	}

	wg.Wait()
}
