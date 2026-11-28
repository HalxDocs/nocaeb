package engine

import "testing"

func TestApplyCommand(t *testing.T) {
	state := State{"comm.link": 0, "obc.mode": 0, "obc.watchdog": 12}

	if !ApplyCommand("deploy_antenna", state) {
		t.Fatal("deploy_antenna was not applied")
	}
	if !ApplyCommand("enter_nominal", state) {
		t.Fatal("enter_nominal was not applied")
	}
	if !ApplyCommand("heartbeat", state) {
		t.Fatal("heartbeat was not applied")
	}
	if ApplyCommand("unknown", state) {
		t.Fatal("unknown command was accepted")
	}

	for _, check := range []struct {
		channel string
		want    float64
	}{
		{"comm.link", 1},
		{"obc.mode", 1},
		{"obc.watchdog", 0},
	} {
		if got := state[check.channel]; got != check.want {
			t.Fatalf("%s = %v, want %v", check.channel, got, check.want)
		}
	}
}
