package audit

import "contentmod/internal/store"

// Trim keeps only the newest max entries in the audit trail.
func Trim(state *store.State, max int) int {
	all := state.Audit()
	if len(all) <= max {
		return 0
	}
	removed := len(all) - max
	state.ReplaceAudit(all[len(all)-max:])
	return removed
}
