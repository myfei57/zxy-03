package auto

import "contentmod/internal/store"

// VersionBook resolves the rule version used by evaluations. It always
// reflects the currently effective rule, so content is judged against the
// rule in force at evaluation time rather than a snapshot taken at process
// start. This keeps newly published rules (with new thresholds) applied to
// new content immediately.
type VersionBook struct{}

// Read returns the effective rule version.
func (VersionBook) Read(state *store.State) int64 {
	return CurrentVersion(state)
}

