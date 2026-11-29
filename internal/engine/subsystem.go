package engine

// Subsystem is one modelled part of the spacecraft.
type Subsystem interface {
	Name() string
	Step(ctx *StepContext) error
}

// StepContext gives a subsystem everything it needs for one tick.
// Faults maps active fault names to their magnitude.
type StepContext struct {
	Tick     uint64
	State    State
	RNG      *RNG
	Recorder *Recorder
	Faults   map[string]float64
}

// FaultActive reports whether a fault is active this tick.
func (c *StepContext) FaultActive(name string) bool {
	_, ok := c.Faults[name]
	return ok
}

// FaultMagnitude returns the magnitude of an active fault.
func (c *StepContext) FaultMagnitude(name string) float64 {
	return c.Faults[name]
}
