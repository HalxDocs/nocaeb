package model

// Satellite is the top-level spacecraft definition.
type Satellite struct {
	Version    int         `yaml:"version"`
	Name       string      `yaml:"name"`
	Subsystems []Subsystem `yaml:"subsystems"`
	Telemetry  []Channel   `yaml:"telemetry"`
	Commands   []Command   `yaml:"commands"`
}

// Subsystem is one modelled part of the spacecraft.
type Subsystem struct {
	Name    string             `yaml:"name"`
	Initial map[string]float64 `yaml:"initial"`
}

// Channel is one telemetry value the engine reports.
type Channel struct {
	Name string  `yaml:"name"`
	Type string  `yaml:"type"`
	Unit string  `yaml:"unit"`
	Min  float64 `yaml:"min"`
	Max  float64 `yaml:"max"`
}

// Command is one action the procedure can send to the spacecraft.
type Command struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}
