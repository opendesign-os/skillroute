package domain

import "testing"

func TestPriorShifts(t *testing.T) {
	prior := Prior{Samples: 10, Cap: 0.05}
	shifts := prior.Shifts([]Usage{{URI: "a", Recommended: 100, Loaded: 90}, {URI: "b", Recommended: 100, Loaded: 30}, {URI: "c", Recommended: 5, Loaded: 0}})
	if shifts["a"] != 0.05 || shifts["b"] != -0.05 || len(shifts) != 2 {
		t.Fatalf("shifts = %v", shifts)
	}
	if Shift(0.98, 0.05) != 1 || Shift(0.02, -0.05) != 0 {
		t.Fatal("shifted probabilities must stay within [0, 1]")
	}
	if off := (Prior{Samples: 10}).Shifts([]Usage{{URI: "a", Recommended: 100, Loaded: 90}}); len(off) != 0 {
		t.Fatalf("cap 0 should disable shifts, got %v", off)
	}
}
