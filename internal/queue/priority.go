package queue

// BasePriority is the default review priority.
const BasePriority = 10

// EscalationBump is how much an escalation raises priority.
const EscalationBump = 90

// PriorityFor computes the effective priority of a task.
func PriorityFor(base int, escalated bool) int {
	if escalated {
		return base + EscalationBump
	}
	return base
}
