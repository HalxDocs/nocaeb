package main

import "fmt"

// validateSeed rejects seeds that are unlikely to be useful.
func validateSeed(seed int64) error {
	if seed < 0 {
		return fmt.Errorf("seed must be greater than or equal to 0")
	}
	if seed > 1<<62 {
		return fmt.Errorf("seed must be less than or equal to %d", int64(1<<62))
	}
	return nil
}
