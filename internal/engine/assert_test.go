package engine

import "testing"

func TestConditionMet(t *testing.T) {
	eq := 1.0
	above := 10.0
	below := 5.0

	if !conditionMet(1, &eq, nil, nil) {
		t.Fatal("equality condition failed")
	}
	if conditionMet(2, &eq, nil, nil) {
		t.Fatal("equality condition should fail")
	}
	if !conditionMet(11, nil, &above, nil) {
		t.Fatal("above condition failed")
	}
	if !conditionMet(4, nil, nil, &below) {
		t.Fatal("below condition failed")
	}
}
