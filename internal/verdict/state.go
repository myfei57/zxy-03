package verdict

import "contentmod/internal/store"

// IsTerminal reports whether a review state can no longer change.
func IsTerminal(status string) bool {
	switch status {
	case store.StatusApproved, store.StatusRejected, store.StatusFinal:
		return true
	}
	return false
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
