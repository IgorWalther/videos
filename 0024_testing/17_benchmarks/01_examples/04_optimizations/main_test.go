package optimizations

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

type TestData struct {
	a [10224323]int64
	b int64
	c int64
}

func BenchmarkLoopAllocation(b *testing.B) {
	b.Run("loop allocation", func(b *testing.B) {
		b.ReportAllocs()

		b.StopTimer()
		sd, err := json.Marshal(TestData{
			b: 123,
			c: 123124,
		})
		require.NoError(b, err)
		b.StartTimer()

		for i := 0; i < b.N; i++ {
			d := TestData{}

			err = json.Unmarshal(sd, &d)
			require.NoError(b, err)
		}
	})

	b.Run("outer loop allocation", func(b *testing.B) {
		b.ReportAllocs()

		b.StopTimer()
		sd, err := json.Marshal(TestData{
			b: 123,
			c: 123124,
		})
		require.NoError(b, err)
		b.StartTimer()

		d := TestData{} // use carefully

		for i := 0; i < b.N; i++ {
			err = json.Unmarshal(sd, &d)
			require.NoError(b, err)
		}
	})
}
