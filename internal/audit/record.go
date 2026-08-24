// Package audit records sanitized moderation events.
package audit

import (
	"github.com/google/uuid"

	"contentmod/internal/store"
)

// Record appends one audit entry.
func Record(state *store.State, event, detail string) error {
	state.AppendAudit(store.AuditEntry{
		ID:     uuid.NewString(),
		Event:  event,
		Detail: detail,
		At:     store.NowUTC(),
	})
	return nil
}

// Summary returns per-event counts.
func Summary(state *store.State) map[string]int {
	counts := make(map[string]int)
	for _, entry := range state.Audit() {
		counts[entry.Event]++
	}
	return counts
}

// LastN returns the newest n audit entries.
func LastN(state *store.State, n int) []store.AuditEntry {
	all := state.Audit()
	if n <= 0 || len(all) <= n {
		return all
	}
	return all[len(all)-n:]
}
