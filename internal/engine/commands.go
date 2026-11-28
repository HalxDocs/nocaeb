package engine

// ApplyCommand changes state for a known command.
// It returns false for unknown commands.
func ApplyCommand(name string, state State) bool {
	switch name {
	case "deploy_antenna":
		state.Set("comm.link", 1)
		return true
	case "enter_nominal":
		state.Set("obc.mode", 1)
		return true
	case "heartbeat":
		state.Set("obc.watchdog", 0)
		return true
	default:
		return false
	}
}
