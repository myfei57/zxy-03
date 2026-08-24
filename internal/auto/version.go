package auto

import "contentmod/internal/store"

var effectiveVersion int64

// VersionBook reads the rule version used by evaluations.
type VersionBook struct{}

// Read returns the effective rule version.
func (VersionBook) Read(state *store.State) int64 {
	if effectiveVersion == 0 {
		effectiveVersion = CurrentVersion(state)
	}
	return effectiveVersion
}
