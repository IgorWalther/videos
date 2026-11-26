package golden

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExample(t *testing.T) {
	require.Equal(t, "@igoroutine", importantMethodOrHandler())
}

func importantMethodOrHandler() string {
	return "@igoroutine"
}
