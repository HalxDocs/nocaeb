package engine

import "github.com/HalxDocs/nocaeb/internal/model"

// State holds the current value of every telemetry channel.
type State map[string]float64

// NewState builds initial state from a satellite definition.
func NewState(satellite model.Satellite) State {
	state := make(State)
	for _, subsystem := range satellite.Subsystems {
		for key, value := range subsystem.Initial {
			state[subsystem.Name+"."+key] = value
		}
	}
	return state
}

// Value returns the current value of a channel.
func (s State) Value(channel string) (float64, bool) {
	value, ok := s[channel]
	return value, ok
}

// Set writes a channel value.
func (s State) Set(channel string, value float64) {
	s[channel] = value
}
