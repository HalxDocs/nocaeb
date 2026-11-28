package engine

// Clock is virtual time. It never reads the wall clock.
type Clock struct {
	tick uint64
}

// NewClock creates a clock at tick zero.
func NewClock() *Clock {
	return &Clock{}
}

// Tick returns the current virtual tick.
func (c *Clock) Tick() uint64 {
	return c.tick
}

// Advance moves the clock forward one tick and returns the new value.
func (c *Clock) Advance() uint64 {
	c.tick++
	return c.tick
}

// AdvanceBy moves the clock forward n ticks and returns the new value.
func (c *Clock) AdvanceBy(n uint64) uint64 {
	c.tick += n
	return c.tick
}
