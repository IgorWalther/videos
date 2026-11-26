package strconv

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func BenchmarkStrconv(b *testing.B) {
	b.Run("sprinf", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			fmt.Sprintf("%d", 42)
		}
	})

	b.Run("strconv", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			strconv.FormatInt(42, 10)
		}
	})
}

func BenchmarkStringBuilder(b *testing.B) {
	b.Run("stringBuilder", func(b *testing.B) {
		b.ReportAllocs()

		sb := &strings.Builder{}

		for i := 0; i < b.N; i++ {
			sb.WriteByte(byte(i))
		}

		result := sb.String()
		_ = result
	})

	b.Run("simple addition", func(b *testing.B) {
		b.ReportAllocs()

		var result string

		for i := 0; i < b.N; i++ {
			result += string(byte(i))
		}
	})
}
