package verdict

import "contentmod/internal/store"

// Stats aggregates final review outcomes.
type Stats struct {
	Approved int            `json:"approved"`
	Rejected int            `json:"rejected"`
	ByReason map[string]int `json:"by_reason"`
	ByKind   map[string]int `json:"by_kind"`
}

// BuildStats computes review statistics.
func BuildStats(state *store.State) Stats {
	stats := Stats{
		ByReason: make(map[string]int),
		ByKind:   make(map[string]int),
	}
	for _, item := range state.ListItems() {
		switch item.Status {
		case store.StatusApproved, store.StatusFinal:
			stats.Approved++
		case store.StatusRejected:
			stats.Rejected++
			stats.ByReason[item.Reason]++
		}
		if item.Status == store.StatusApproved || item.Status == store.StatusRejected || item.Status == store.StatusFinal {
			stats.ByKind[item.Kind]++
		}
	}
	return stats
}

// RejectedByReason returns rejected items for a reason.
func RejectedByReason(state *store.State, reason string) []*store.Item {
	out := make([]*store.Item, 0)
	for _, item := range state.ItemsByStatus(store.StatusRejected) {
		if item.Reason == reason {
			out = append(out, item)
		}
	}
	return out
}

// FinalizedByKind returns final items of a kind.
func FinalizedByKind(state *store.State, kind string) []*store.Item {
	out := make([]*store.Item, 0)
	for _, item := range state.ListItems() {
		if item.Kind == kind && (item.Status == store.StatusApproved || item.Status == store.StatusRejected || item.Status == store.StatusFinal) {
			out = append(out, item)
		}
	}
	return out
}

// FinalReason returns the final reason of an item, if set.
func FinalReason(state *store.State, itemID string) string {
	item, ok := state.Item(itemID)
	if !ok {
		return ""
	}
	return item.Reason
}
