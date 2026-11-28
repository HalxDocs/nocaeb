package subsystems

import "github.com/HalxDocs/nocaeb/internal/engine"

// Default returns the standard set of modelled subsystems.
func Default() []engine.Subsystem {
	return []engine.Subsystem{
		&EPS{},
		&ADCS{},
		&COMM{},
		&OBC{},
	}
}
