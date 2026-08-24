package domain

func CanTransition(from, to CultureState) bool {
	switch from {
	case CultureRegistered:
		return to == CultureAssigned
	case CultureAssigned:
		return to == CultureIncubating || to == CultureReady || to == CultureHeld
	case CultureIncubating:
		return to == CultureIncubating || to == CultureReady || to == CultureHeld
	default:
		return false
	}
}
func IsTerminal(state CultureState) bool { return state == CultureReady || state == CultureHeld }
func DisplayState(state CultureState) string {
	switch state {
	case CultureRegistered:
		return "waiting for chamber"
	case CultureAssigned:
		return "assigned"
	case CultureIncubating:
		return "incubating"
	case CultureReady:
		return "ready for handoff"
	case CultureHeld:
		return "held for review"
	default:
		return "unknown"
	}
}
