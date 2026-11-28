package engine

import "testing"

func TestClockAdvance(t *testing.T) {
	clock := NewClock()

	if got := clock.Tick(); got != 0 {
		t.Fatalf("initial tick = %d, want 0", got)
	}
	if got := clock.Advance(); got != 1 {
		t.Fatalf("first advance = %d, want 1", got)
	}
	if got := clock.AdvanceBy(4); got != 5 {
		t.Fatalf("advance by 4 = %d, want 5", got)
	}
	if got := clock.Tick(); got != 5 {
		t.Fatalf("tick after advances = %d, want 5", got)
	}
}
