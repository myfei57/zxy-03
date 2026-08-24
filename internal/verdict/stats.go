package verdict

import "contentmod/internal/store"

// Stats aggregates final review outcomes.
type Stats struct {
	Approved int            `json:"approved"`
	Rejected int            `json:"rejected"`
	Appealed int            `json:"appealed"`
	ByReason map[string]int `json:"by_reason"`
	ByKind   map[string]int `json:"by_kind"`
}

// BuildStats computes review statistics.
//
// StatusFinal holds an appeal outcome, not the original terminal verdict.
// An appeal that approves resolves with no reason and counts as approved; an
// appeal that rejects keeps its reason in item.Reason and counts as rejected.
// The original terminal verdict is preserved on the item's Original* fields
// and surfaces in the Appealed count so the terminal record is never lost in
// aggregation.
func BuildStats(state *store.State) Stats {
	stats := Stats{
		ByReason: make(map[string]int),
		ByKind:   make(map[string]int),
	}
	for _, item := range state.ListItems() {
		switch {
		case item.Status == store.StatusApproved:
			stats.Approved++
		case item.Status == store.StatusRejected:
			stats.Rejected++
			stats.ByReason[item.Reason]++
		case item.Status == store.StatusFinal:
			// Appeal outcome: it counts toward the current verdict totals and
			// also toward Appealed so the appeal is visible on its own.
			stats.Appealed++
			if item.Reason == "" {
				stats.Approved++
			} else {
				stats.Rejected++
				stats.ByReason[item.Reason]++
			}
		}
		if item.Status == store.StatusApproved || item.Status == store.StatusRejected || item.Status == store.StatusFinal {
			stats.ByKind[item.Kind]++
		}
	}
	return stats
}

// RejectedByReason returns items currently rejected for a reason, including
// appeals that rejected onto StatusFinal.
func RejectedByReason(state *store.State, reason string) []*store.Item {
	out := make([]*store.Item, 0)
	for _, item := range state.ListItems() {
		switch item.Status {
		case store.StatusRejected:
		case store.StatusFinal:
			// Only StatusFinal outcomes with a reason are appeal rejections.
			if item.Reason == "" {
				continue
			}
		default:
			continue
		}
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

// FinalReason returns the current final reason of an item, if set. After an
// appeal this is the appeal outcome's reason (empty for an approved appeal);
// the original terminal verdict's reason is available via OriginalReason.
func FinalReason(state *store.State, itemID string) string {
	item, ok := state.Item(itemID)
	if !ok {
		return ""
	}
	return item.Reason
}

// OriginalVerdict returns the terminal verdict an appeal opened from. It is
// empty for items that have never been appealed, and non-empty otherwise,
// so callers can always recover the original terminal record.
func OriginalVerdict(state *store.State, itemID string) (status, reason, finalAt string, ok bool) {
	item, found := state.Item(itemID)
	if !found {
		return "", "", "", false
	}
	if item.OriginalStatus == "" {
		return "", "", "", false
	}
	return item.OriginalStatus, item.OriginalReason, item.OriginalFinalAt, true
}
