package auto

import "contentmod/internal/store"

// VersionBook reads the effective rule version per evaluation, never caching
// across calls.
type VersionBook struct{}

// Read returns the current effective rule version.
func (VersionBook) Read(state *store.State) int64 {
	return CurrentVersion(state)
}
