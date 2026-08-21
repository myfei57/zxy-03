package store

import "time"

// ItemsByKind returns items of one content kind.
func (s *State) ItemsByKind(kind string) []*Item {
	out := make([]*Item, 0)
	for _, item := range s.ListItems() {
		if item.Kind == kind {
			out = append(out, item)
		}
	}
	return out
}

// BlacklistByPublisherPrefix returns entries whose publisher starts with a
// prefix.
func (s *State) BlacklistByPublisherPrefix(prefix string) []*BlacklistEntry {
	out := make([]*BlacklistEntry, 0)
	for _, entry := range s.Blacklist() {
		if len(prefix) == 0 || len(entry.Publisher) >= len(prefix) && entry.Publisher[:len(prefix)] == prefix {
			out = append(out, entry)
		}
	}
	return out
}

// RuleByID returns a rule by id.
func (s *State) RuleByID(id string) (*Rule, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rule, ok := s.rules[id]
	return rule, ok
}

// TaskForItem returns the task of an item.
func (s *State) TaskForItem(itemID string) (*QueueTask, bool) {
	return s.Task(itemID)
}

// ItemsSince returns items created within the last hours.
func (s *State) ItemsSince(hours int) []*Item {
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)
	out := make([]*Item, 0)
	for _, item := range s.ListItems() {
		created, err := time.Parse(time.RFC3339, item.CreatedAt)
		if err != nil {
			continue
		}
		if created.After(cutoff) {
			out = append(out, item)
		}
	}
	return out
}

// StatusCounts returns item counts grouped by status.
func (s *State) StatusCounts() map[string]int {
	out := make(map[string]int)
	for _, item := range s.ListItems() {
		out[item.Status]++
	}
	return out
}
