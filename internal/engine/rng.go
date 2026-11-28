package engine

import "math/rand"

// RNG owns run randomness so the same seed produces the same stream.
// It is not safe for concurrent use; the engine loop is single-threaded.
type RNG struct {
	source *rand.Rand
}

// NewRNG creates a generator from an explicit seed.
func NewRNG(seed int64) *RNG {
	return &RNG{source: rand.New(rand.NewSource(seed))}
}

// Float64 returns the next value in [0.0, 1.0).
func (r *RNG) Float64() float64 {
	return r.source.Float64()
}

// Intn returns the next value in [0, n).
func (r *RNG) Intn(n int) int {
	return r.source.Intn(n)
}
