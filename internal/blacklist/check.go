// Package blacklist blocks publishers and synchronizes the list across
// regions.
package blacklist

import (
	"contentmod/internal/store"
)

// Check reports whether a publisher is blacklisted.
func Check(state *store.State, publisher string) bool {
	return state.Blacklisted(publisher)
}

// Add inserts a publisher into the blacklist.
func Add(state *store.State, publisher, reason string) {
	state.PutBlacklist(&store.BlacklistEntry{
		Publisher: publisher,
		Reason:    reason,
		AddedAt:   store.NowUTC(),
	})
}

// Size returns the number of blacklist entries.
func Size(state *store.State) int {
	return len(state.Blacklist())
}
