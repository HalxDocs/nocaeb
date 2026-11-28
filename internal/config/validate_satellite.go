package config

import (
	"fmt"

	"github.com/HalxDocs/nocaeb/internal/model"
)

// ValidateSatellite checks a satellite definition before the engine uses it.
func ValidateSatellite(satellite model.Satellite) error {
	if satellite.Version != 1 {
		return fmt.Errorf("satellite version = %d, want 1", satellite.Version)
	}
	if satellite.Name == "" {
		return fmt.Errorf("satellite name is required")
	}
	if len(satellite.Subsystems) == 0 {
		return fmt.Errorf("satellite %q has no subsystems", satellite.Name)
	}

	names := make(map[string]bool)
	for _, subsystem := range satellite.Subsystems {
		if subsystem.Name == "" {
			return fmt.Errorf("satellite %q has an unnamed subsystem", satellite.Name)
		}
		if names[subsystem.Name] {
			return fmt.Errorf("duplicate subsystem %q", subsystem.Name)
		}
		names[subsystem.Name] = true
	}

	channels := make(map[string]bool)
	for _, channel := range satellite.Telemetry {
		if channel.Name == "" {
			return fmt.Errorf("satellite %q has an unnamed telemetry channel", satellite.Name)
		}
		if channels[channel.Name] {
			return fmt.Errorf("duplicate telemetry channel %q", channel.Name)
		}
		channels[channel.Name] = true
		if channel.Min > channel.Max {
			return fmt.Errorf("telemetry %q has min greater than max", channel.Name)
		}
	}

	commands := make(map[string]bool)
	for _, command := range satellite.Commands {
		if command.Name == "" {
			return fmt.Errorf("satellite %q has an unnamed command", satellite.Name)
		}
		if commands[command.Name] {
			return fmt.Errorf("duplicate command %q", command.Name)
		}
		commands[command.Name] = true
	}

	return nil
}
