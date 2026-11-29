package verify

import "github.com/HalxDocs/nocaeb/internal/model"

// AssertionFailure is one failed assert or expect event.
type AssertionFailure struct {
	Seq     uint64
	Tick    uint64
	Channel string
	Value   float64
	Seed    int64
}

// FailedAssertions collects failed assertion events from a trace.
func FailedAssertions(events []model.Event) []AssertionFailure {
	failures := make([]AssertionFailure, 0)
	for _, event := range events {
		if event.Type != model.EventAssert {
			continue
		}
		ok, _ := event.Payload["ok"].(bool)
		if ok {
			continue
		}
		channel, _ := event.Payload["channel"].(string)
		value, _ := event.Payload["value"].(float64)
		failures = append(failures, AssertionFailure{
			Seq:     event.Seq,
			Tick:    event.Tick,
			Channel: channel,
			Value:   value,
		})
	}
	return failures
}
