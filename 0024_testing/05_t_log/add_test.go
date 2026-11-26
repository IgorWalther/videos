package add

import (
	"fmt"
	"math"
	"testing"
	"time"
)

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
		// tc := tc Go 1.21 -

		t.Run(fmt.Sprintf("Test %d + %d", tc.a, tc.b), func(t *testing.T) {
			t.Parallel()

			if got := Add(tc.a, tc.b); got != tc.want {
				t.Errorf("wrong result: want %d, got %d", tc.want, got)
			}

			time.Sleep(time.Millisecond * 10) // http request
			// fmt.Printf("Test: %d + %d = %d\n", tc.a, tc.b, tc.want) // is thread safe?

			t.Log(fmt.Sprintf("Test: %d + %d = %d\n", tc.a, tc.b, tc.want))

			//	=== RUN   TestAddTDT/Test_-29_+_3
			//	=== PAUSE TestAddTDT/Test_-29_+_3
			//	=== CONT  TestAddTDT/Test_-29_+_3
			//  Test: -23 + 3 = -20
			//  Test: -23 + 7 = -16
			//	--- PASS: TestAddTDT/Test_-29_+_3 (0.01s)
			//	=== RUN   TestAddTDT/Test_-29_+_4
			//	=== PAUSE TestAddTDT/Test_-29_+_4
			//	=== CONT  TestAddTDT/Test_-29_+_4
			//	--- PASS: TestAddTDT/Test_-2
		})
	}
}
