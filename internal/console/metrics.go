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

// ApprovedCount returns approved items.
func ApprovedCount(state *store.State) int {
	return len(state.ItemsByStatus(store.StatusApproved)) + len(state.ItemsByStatus(store.StatusFinal))
}

// RejectedCount returns rejected items.
func RejectedCount(state *store.State) int {
	return len(state.ItemsByStatus(store.StatusRejected))
}

// EscalatedCount returns escalated review tasks.
func EscalatedCount(state *store.State) int {
	return len(state.EscalatedTasks())
}

// BlacklistCount returns blacklist size.
func BlacklistCount(state *store.State) int {
	return len(state.Blacklist())
}
