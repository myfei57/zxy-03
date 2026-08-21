// Package console exposes the moderation dashboard: JSON APIs, embedded
// pages and status metrics.
package console

import "contentmod/internal/store"

// ItemCount returns the total number of items.
func ItemCount(state *store.State) int {
	return len(state.ListItems())
}

// PendingCount returns items still in the review pipeline.
func PendingCount(state *store.State) int {
	return len(state.ItemsByStatus(store.StatusHumanReview))
}

// ApprovedCount returns approved items. An appeal that approves resolves onto
// StatusFinal with no reason and counts as approved; an appeal that rejects
// (StatusFinal with a reason) does not.
func ApprovedCount(state *store.State) int {
	count := len(state.ItemsByStatus(store.StatusApproved))
	for _, item := range state.ItemsByStatus(store.StatusFinal) {
		if item.Reason == "" {
			count++
		}
	}
	return count
}

// RejectedCount returns rejected items, including appeals that rejected.
func RejectedCount(state *store.State) int {
	count := len(state.ItemsByStatus(store.StatusRejected))
	for _, item := range state.ItemsByStatus(store.StatusFinal) {
		if item.Reason != "" {
			count++
		}
	}
	return count
}

// AppealedCount returns items whose verdict is an appeal outcome.
func AppealedCount(state *store.State) int {
	return len(state.ItemsByStatus(store.StatusFinal))
}

// EscalatedCount returns escalated review tasks.
func EscalatedCount(state *store.State) int {
	return len(state.EscalatedTasks())
}

// BlacklistCount returns blacklist size.
func BlacklistCount(state *store.State) int {
	return len(state.Blacklist())
}
