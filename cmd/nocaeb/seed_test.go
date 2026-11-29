package main

import "testing"

func TestValidateSeed(t *testing.T) {
	if err := validateSeed(0); err != nil {
		t.Fatalf("seed 0 rejected: %v", err)
	}
	if err := validateSeed(-1); err == nil {
		t.Fatal("negative seed accepted")
	}
	if err := validateSeed(1 << 62); err != nil {
		t.Fatalf("large seed rejected: %v", err)
	}
}
