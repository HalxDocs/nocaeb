package model

// Invariants are conditions that must hold for every tick of a run.
type Invariants struct {
	Version int    `yaml:"version"`
	Name    string `yaml:"name"`
	Rules   []Rule `yaml:"rules"`
}

// Rule constrains one telemetry channel to a range.
type Rule struct {
	Name    string   `yaml:"name"`
	Channel string   `yaml:"channel"`
	Min     *float64 `yaml:"min,omitempty"`
	Max     *float64 `yaml:"max,omitempty"`
}
