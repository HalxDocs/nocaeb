package model

// Event is the single record type written to a run trace.
// Field order is part of the format, so it is declared here explicitly.
type Event struct {
	Seq     uint64         `json:"seq"`
	Tick    uint64         `json:"tick"`
	Type    EventType      `json:"type"`
	Cause   *uint64        `json:"cause"`
	Payload map[string]any `json:"payload"`
}

// EventType names the kind of thing that happened in a run.
type EventType string

const (
	EventTick      EventType = "tick"
	EventTelemetry EventType = "telemetry"
	EventCommand   EventType = "command"
	EventFault     EventType = "fault"
	EventAlarm     EventType = "alarm"
	EventAssert    EventType = "assert"
	EventRunEnd    EventType = "run_end"
)
