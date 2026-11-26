package add

import (
	"testing"
)

// go test -run ^TestAddSimple$
// go test ./...

func TestAddSimple(t *testing.T) {
	if Add(-30, 1) != -29 {
		t.Error("wrong result: expected -29 because -30 + 1 must equal -29, but got something else")
	}

	if Add(-30, 2) != -28 {
		t.Error("wrong result: expected -28 because -30 + 2 must equal -28, but got something else")
	}

	if Add(-30, 3) != -27 {
		t.Error("wrong result: expected -27 because -30 + 3 must equal -27, but got something else")
	}

	if Add(-30, 4) != -26 {
		t.Error("wrong result: expected -26 because -30 + 4 must equal -26, but got something else")
	}

	if Add(-30, 5) != -25 {
		t.Error("wrong result: expected -25 because -30 + 5 must equal -25, but got something else")
	}

	if Add(-30, 6) != -24 {
		t.Error("wrong result: expected -24 because -30 + 6 must equal -24, but got something else")
	}

	if Add(-30, 7) != -23 {
		t.Error("wrong result: expected -23 because -30 + 7 must equal -23, but got something else")
	}

	if Add(-30, 8) != -22 {
		t.Error("wrong result: expected -22 because -30 + 8 must equal -22, but got something else")
	}

	if Add(-30, 9) != -21 {
		t.Error("wrong result: expected -21 because -30 + 9 must equal -21, but got something else")
	}

	if Add(-30, 10) != -20 {
		t.Error("wrong result: expected -20 because -30 + 10 must equal -20, but got something else")
	}

	if Add(-29, 1) != -28 {
		t.Error("wrong result: expected -28 because -29 + 1 must equal -28, but got something else")
	}

	if Add(-29, 2) != -27 {
		t.Error("wrong result: expected -27 because -29 + 2 must equal -27, but got something else")
	}

	if Add(-29, 3) != -26 {
		t.Error("wrong result: expected -26 because -29 + 3 must equal -26, but got something else")
	}

	if Add(-29, 4) != -25 {
		t.Error("wrong result: expected -25 because -29 + 4 must equal -25, but got something else")
	}

	if Add(-29, 5) != -24 {
		t.Error("wrong result: expected -24 because -29 + 5 must equal -24, but got something else")
	}

	if Add(-29, 6) != -23 {
		t.Error("wrong result: expected -23 because -29 + 6 must equal -23, but got something else")
	}

	if Add(-29, 7) != -22 {
		t.Error("wrong result: expected -22 because -29 + 7 must equal -22, but got something else")
	}

	if Add(-29, 8) != -21 {
		t.Error("wrong result: expected -21 because -29 + 8 must equal -21, but got something else")
	}

	if Add(-29, 9) != -20 {
		t.Error("wrong result: expected -20 because -29 + 9 must equal -20, but got something else")
	}

	if Add(-29, 10) != -19 {
		t.Error("wrong result: expected -19 because -29 + 10 must equal -19, but got something else")
	}

	if Add(-28, 1) != -27 {
		t.Error("wrong result: expected -27 because -28 + 1 must equal -27, but got something else")
	}

	if Add(-28, 2) != -26 {
		t.Error("wrong result: expected -26 because -28 + 2 must equal -26, but got something else")
	}

	if Add(-28, 3) != -25 {
		t.Error("wrong result: expected -25 because -28 + 3 must equal -25, but got something else")
	}

	if Add(-28, 4) != -24 {
		t.Error("wrong result: expected -24 because -28 + 4 must equal -24, but got something else")
	}

	if Add(-28, 5) != -23 {
		t.Error("wrong result: expected -23 because -28 + 5 must equal -23, but got something else")
	}

	if Add(-28, 6) != -22 {
		t.Error("wrong result: expected -22 because -28 + 6 must equal -22, but got something else")
	}

	if Add(-28, 7) != -21 {
		t.Error("wrong result: expected -21 because -28 + 7 must equal -21, but got something else")
	}

	if Add(-28, 8) != -20 {
		t.Error("wrong result: expected -20 because -28 + 8 must equal -20, but got something else")
	}

	if Add(-28, 9) != -19 {
		t.Error("wrong result: expected -19 because -28 + 9 must equal -19, but got something else")
	}

	if Add(-28, 10) != -18 {
		t.Error("wrong result: expected -18 because -28 + 10 must equal -18, but got something else")
	}

	if Add(-27, 1) != -26 {
		t.Error("wrong result: expected -26 because -27 + 1 must equal -26, but got something else")
	}

	if Add(-27, 2) != -25 {
		t.Error("wrong result: expected -25 because -27 + 2 must equal -25, but got something else")
	}

	if Add(-27, 3) != -24 {
		t.Error("wrong result: expected -24 because -27 + 3 must equal -24, but got something else")
	}

	if Add(-27, 4) != -23 {
		t.Error("wrong result: expected -23 because -27 + 4 must equal -23, but got something else")
	}

	if Add(-27, 5) != -22 {
		t.Error("wrong result: expected -22 because -27 + 5 must equal -22, but got something else")
	}

	if Add(-27, 6) != -21 {
		t.Error("wrong result: expected -21 because -27 + 6 must equal -21, but got something else")
	}

	if Add(-27, 7) != -20 {
		t.Error("wrong result: expected -20 because -27 + 7 must equal -20, but got something else")
	}

	if Add(-27, 8) != -19 {
		t.Error("wrong result: expected -19 because -27 + 8 must equal -19, but got something else")
	}

	if Add(-27, 9) != -18 {
		t.Error("wrong result: expected -18 because -27 + 9 must equal -18, but got something else")
	}

	if Add(-27, 10) != -17 {
		t.Error("wrong result: expected -17 because -27 + 10 must equal -17, but got something else")
	}

	if Add(-26, 1) != -25 {
		t.Error("wrong result: expected -25 because -26 + 1 must equal -25, but got something else")
	}

	if Add(-26, 2) != -24 {
		t.Error("wrong result: expected -24 because -26 + 2 must equal -24, but got something else")
	}

	if Add(-26, 3) != -23 {
		t.Error("wrong result: expected -23 because -26 + 3 must equal -23, but got something else")
	}

	if Add(-26, 4) != -22 {
		t.Error("wrong result: expected -22 because -26 + 4 must equal -22, but got something else")
	}

	if Add(-26, 5) != -21 {
		t.Error("wrong result: expected -21 because -26 + 5 must equal -21, but got something else")
	}

	if Add(-26, 6) != -20 {
		t.Error("wrong result: expected -20 because -26 + 6 must equal -20, but got something else")
	}

	if Add(-26, 7) != -19 {
		t.Error("wrong result: expected -19 because -26 + 7 must equal -19, but got something else")
	}

	if Add(-26, 8) != -18 {
		t.Error("wrong result: expected -18 because -26 + 8 must equal -18, but got something else")
	}

	if Add(-26, 9) != -17 {
		t.Error("wrong result: expected -17 because -26 + 9 must equal -17, but got something else")
	}

	if Add(-26, 10) != -16 {
		t.Error("wrong result: expected -16 because -26 + 10 must equal -16, but got something else")
	}

	if Add(-25, 1) != -24 {
		t.Error("wrong result: expected -24 because -25 + 1 must equal -24, but got something else")
	}

	if Add(-25, 2) != -23 {
		t.Error("wrong result: expected -23 because -25 + 2 must equal -23, but got something else")
	}

	if Add(-25, 3) != -22 {
		t.Error("wrong result: expected -22 because -25 + 3 must equal -22, but got something else")
	}

	if Add(-25, 4) != -21 {
		t.Error("wrong result: expected -21 because -25 + 4 must equal -21, but got something else")
	}

	if Add(-25, 5) != -20 {
		t.Error("wrong result: expected -20 because -25 + 5 must equal -20, but got something else")
	}

	if Add(-25, 6) != -19 {
		t.Error("wrong result: expected -19 because -25 + 6 must equal -19, but got something else")
	}

	if Add(-25, 7) != -18 {
		t.Error("wrong result: expected -18 because -25 + 7 must equal -18, but got something else")
	}

	if Add(-25, 8) != -17 {
		t.Error("wrong result: expected -17 because -25 + 8 must equal -17, but got something else")
	}

	if Add(-25, 9) != -16 {
		t.Error("wrong result: expected -16 because -25 + 9 must equal -16, but got something else")
	}

	if Add(-25, 10) != -15 {
		t.Error("wrong result: expected -15 because -25 + 10 must equal -15, but got something else")
	}

	if Add(-24, 1) != -23 {
		t.Error("wrong result: expected -23 because -24 + 1 must equal -23, but got something else")
	}

	if Add(-24, 2) != -22 {
		t.Error("wrong result: expected -22 because -24 + 2 must equal -22, but got something else")
	}

	if Add(-24, 3) != -21 {
		t.Error("wrong result: expected -21 because -24 + 3 must equal -21, but got something else")
	}

	if Add(-24, 4) != -20 {
		t.Error("wrong result: expected -20 because -24 + 4 must equal -20, but got something else")
	}

	if Add(-24, 5) != -19 {
		t.Error("wrong result: expected -19 because -24 + 5 must equal -19, but got something else")
	}

	if Add(-24, 6) != -18 {
		t.Error("wrong result: expected -18 because -24 + 6 must equal -18, but got something else")
	}

	if Add(-24, 7) != -17 {
		t.Error("wrong result: expected -17 because -24 + 7 must equal -17, but got something else")
	}

	if Add(-24, 8) != -16 {
		t.Error("wrong result: expected -16 because -24 + 8 must equal -16, but got something else")
	}

	if Add(-24, 9) != -15 {
		t.Error("wrong result: expected -15 because -24 + 9 must equal -15, but got something else")
	}

	if Add(-24, 10) != -14 {
		t.Error("wrong result: expected -14 because -24 + 10 must equal -14, but got something else")
	}

	if Add(-23, 1) != -22 {
		t.Error("wrong result: expected -22 because -23 + 1 must equal -22, but got something else")
	}

	if Add(-23, 2) != -21 {
		t.Error("wrong result: expected -21 because -23 + 2 must equal -21, but got something else")
	}

	if Add(-23, 3) != -20 {
		t.Error("wrong result: expected -20 because -23 + 3 must equal -20, but got something else")
	}

	if Add(-23, 4) != -19 {
		t.Error("wrong result: expected -19 because -23 + 4 must equal -19, but got something else")
	}

	if Add(-23, 5) != -18 {
		t.Error("wrong result: expected -18 because -23 + 5 must equal -18, but got something else")
	}

	if Add(-23, 6) != -17 {
		t.Error("wrong result: expected -17 because -23 + 6 must equal -17, but got something else")
	}

	if Add(-23, 7) != -16 {
		t.Error("wrong result: expected -16 because -23 + 7 must equal -16, but got something else")
	}

	if Add(-23, 8) != -15 {
		t.Error("wrong result: expected -15 because -23 + 8 must equal -15, but got something else")
	}

	if Add(-23, 9) != -14 {
		t.Error("wrong result: expected -14 because -23 + 9 must equal -14, but got something else")
	}
}
