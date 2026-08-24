package verdict

import "contentmod/internal/store"

// IsTerminal reports whether a review state can no longer change. It delegates
// to the single store-level definition so the queue, recovery and verdict
// layers can never disagree about which statuses are terminal.
func IsTerminal(status string) bool {
	return store.IsTerminal(status)
}

// CanTransition is the review state machine table.
func CanTransition(from, to string) bool {
	switch from {
	case store.StatusPending:
		return to == store.StatusIngested || to == store.StatusRejected
	case store.StatusIngested:
		return to == store.StatusAutoPass || to == store.StatusAutoReject || to == store.StatusHumanReview
	case store.StatusAutoPass, store.StatusAutoReject, store.StatusHumanReview:
		return to == store.StatusApproved || to == store.StatusRejected || to == store.StatusHumanReview
	case store.StatusApproved, store.StatusRejected:
		return to == store.StatusAppealed
	case store.StatusAppealed:
		return to == store.StatusFinal
	}
	return false
}
