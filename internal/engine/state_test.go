package engine

import (
	"testing"

	"github.com/HalxDocs/nocaeb/internal/model"
)

func TestNewState(t *testing.T) {
	satellite := model.Satellite{
		Subsystems: []model.Subsystem{
			{Name: "eps", Initial: map[string]float64{"battery": 85}},
		},
	}

	state := NewState(satellite)
	value, ok := state.Value("eps.battery")
	if !ok {
		t.Fatal("eps.battery is missing")
	}
	if value != 85 {
		t.Fatalf("eps.battery = %v, want 85", value)
	}
}
