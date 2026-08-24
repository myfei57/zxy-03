package store

// ItemsByStatus returns items filtered by status.
func (s *State) ItemsByStatus(status string) []*Item {
	out := make([]*Item, 0)
	for _, item := range s.ListItems() {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}

// ItemsByPublisher returns items for one publisher.
func (s *State) ItemsByPublisher(publisher string) []*Item {
	out := make([]*Item, 0)
	for _, item := range s.ListItems() {
		if item.Publisher == publisher {
			out = append(out, item)
		}
	}
	return out
}

// TasksInState returns queue tasks in a given state.
func (s *State) TasksInState(state string) []*QueueTask {
	out := make([]*QueueTask, 0)
	for _, task := range s.Tasks() {
		if task.State == state {
			out = append(out, task)
		}
	}
	return out
}

// EscalatedTasks returns all escalated queue tasks.
func (s *State) EscalatedTasks() []*QueueTask {
	out := make([]*QueueTask, 0)
	for _, task := range s.Tasks() {
		if task.Escalated {
			out = append(out, task)
		}
	}
	return out
}

// AuditByEvent returns audit entries for one event.
func (s *State) AuditByEvent(event string) []AuditEntry {
	out := make([]AuditEntry, 0)
	for _, entry := range s.Audit() {
		if entry.Event == event {
			out = append(out, entry)
		}
	}
	return out
}

// AuditCount returns the number of audit entries.
func (s *State) AuditCount() int {
	return len(s.Audit())
}
