package engine

import "testing"

func TestFaultScheduler(t *testing.T) {
	scheduler := NewFaultScheduler()
	scheduler.Start("blackout", 2, 1)

	first := scheduler.Step()
	if _, ok := first["blackout"]; !ok {
		t.Fatal("fault missing on first tick")
	}
	second := scheduler.Step()
	if _, ok := second["blackout"]; !ok {
		t.Fatal("fault missing on second tick")
	}
	third := scheduler.Step()
	if len(third) != 0 {
		t.Fatal("fault did not expire")
	}
}
