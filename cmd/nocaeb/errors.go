package main

import "fmt"

// commandError adds the failing command name to an error.
func commandError(name string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", name, err)
}
