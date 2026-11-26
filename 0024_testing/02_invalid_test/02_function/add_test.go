package add

import (
	"testing"
)

func TestingAddSimple(t *testing.T) {
	if Add(-30, 1) != -29 {
		t.Error("wrong result: expected -29 because -30 + 1 must equal -29, but got something else")
	}

	if Add(-30, 2) != -28 {
		t.Error("wrong result: expected -28 because -30 + 2 must equal -28, but got something else")
	}

	if Add(-30, 3) != -27 {
		t.Error("wrong result: expected -27 because -30 + 3 must equal -27, but got something else")
	}
}

// func TestAddSimple() {} - INVALID
