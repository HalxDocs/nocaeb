package engine

// FaultScheduler tracks active faults and their remaining ticks.
type FaultScheduler struct {
	active map[string]faultState
}

type faultState struct {
	remaining uint64
	magnitude float64
}

// NewFaultScheduler creates an empty scheduler.
func NewFaultScheduler() *FaultScheduler {
	return &FaultScheduler{active: make(map[string]faultState)}
}

// Start activates a fault for a number of ticks.
func (f *FaultScheduler) Start(name string, ticks uint64, magnitude float64) {
	f.active[name] = faultState{remaining: ticks, magnitude: magnitude}
}

// Step expires finished faults and returns the active ones.
func (f *FaultScheduler) Step() map[string]float64 {
	active := make(map[string]float64)
	for name, state := range f.active {
		if state.remaining == 0 {
			delete(f.active, name)
			continue
		}
		active[name] = state.magnitude
		state.remaining--
		f.active[name] = state
	}
	return active
}
