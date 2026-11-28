package model

// Procedure is an ordered set of steps to run against a satellite.
type Procedure struct {
	Version int    `yaml:"version"`
	Name    string `yaml:"name"`
	Steps   []Step `yaml:"steps"`
}

// Step is one procedure action. Exactly one field should be set.
type Step struct {
	Send   *SendStep   `yaml:"send,omitempty"`
	Wait   *WaitStep   `yaml:"wait,omitempty"`
	Assert *AssertStep `yaml:"assert,omitempty"`
	Inject *InjectStep `yaml:"inject,omitempty"`
	Expect *ExpectStep `yaml:"expect,omitempty"`
}

// SendStep sends a named command to the spacecraft.
type SendStep struct {
	Command string `yaml:"command"`
}

// WaitStep advances virtual time by a number of ticks.
type WaitStep struct {
	Ticks uint64 `yaml:"ticks"`
}

// AssertStep checks a telemetry channel at the current tick.
type AssertStep struct {
	Channel string   `yaml:"channel"`
	Equals  *float64 `yaml:"equals,omitempty"`
	Above   *float64 `yaml:"above,omitempty"`
	Below   *float64 `yaml:"below,omitempty"`
}

// InjectStep starts a fault for a bounded number of ticks.
type InjectStep struct {
	Fault     string  `yaml:"fault"`
	Ticks     uint64  `yaml:"ticks"`
	Magnitude float64 `yaml:"magnitude"`
}

// ExpectStep waits up to a limit for a channel to satisfy a condition.
type ExpectStep struct {
	Channel string   `yaml:"channel"`
	Equals  *float64 `yaml:"equals,omitempty"`
	Above   *float64 `yaml:"above,omitempty"`
	Below   *float64 `yaml:"below,omitempty"`
	Within  uint64   `yaml:"within"`
}
