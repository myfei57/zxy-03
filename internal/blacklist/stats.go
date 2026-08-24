package blacklist

import "contentmod/internal/store"

// Stats aggregates blacklist entries.
type Stats struct {
	Version  int64          `json:"version"`
	Total    int            `json:"total"`
	ByReason map[string]int `json:"by_reason"`
}

// BuildStats computes blacklist statistics.
func BuildStats(state *store.State) Stats {
	stats := Stats{
		Version:  state.BlackState().Version,
		Total:    len(state.Blacklist()),
		ByReason: make(map[string]int),
	}
	for _, entry := range state.Blacklist() {
		stats.ByReason[entry.Reason]++
	}
	return stats
}
