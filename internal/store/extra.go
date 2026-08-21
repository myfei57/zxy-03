package store

// ItemsByRuleVersion returns items judged under a rule version.
func (s *State) ItemsByRuleVersion(version int64) []*Item {
	out := make([]*Item, 0)
	for _, item := range s.ListItems() {
		if item.RuleVersion == version {
			out = append(out, item)
		}
	}
	return out
}

// TasksByPriority returns tasks sorted by priority descending.
func (s *State) TasksByPriority(minPriority int) []*QueueTask {
	out := make([]*QueueTask, 0)
	for _, task := range s.Tasks() {
		if task.Priority >= minPriority {
			out = append(out, task)
		}
	}
	return out
}

// BlacklistByReason returns blacklist entries for a reason.
func (s *State) BlacklistByReason(reason string) []*BlacklistEntry {
	out := make([]*BlacklistEntry, 0)
	for _, entry := range s.Blacklist() {
		if entry.Reason == reason {
			out = append(out, entry)
		}
	}
	return out
}

// RuleCount returns the number of rules.
func (s *State) RuleCount() int {
	return len(s.Rules())
}

// TaskCount returns the number of queue tasks.
func (s *State) TaskCount() int {
	return len(s.Tasks())
}

// EscalationCount returns the number of escalation records.
func (s *State) EscalationCount() int {
	return len(s.EscalatedTasks())
}

// PendingTaskCount returns pending review tasks.
func (s *State) PendingTaskCount() int {
	return len(s.TasksInState("pending"))
}

// TerminalCount returns items in a terminal review state.
func (s *State) TerminalCount() int {
	count := 0
	for _, item := range s.ListItems() {
		if item.Status == StatusApproved || item.Status == StatusRejected || item.Status == StatusFinal {
			count++
		}
	}
	return count
}

// BlacklistedCount returns the blacklist size.
func (s *State) BlacklistedCount() int {
	return len(s.Blacklist())
}
