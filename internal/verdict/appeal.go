package verdict

import (
	"contentmod/internal/audit"
	"contentmod/internal/store"
)

// Appeal re-opens a terminal item without losing the original final reason,
// and resolves onto a new final state that keeps the record.
func Appeal(state *store.State, itemID string, approve bool, reason string) error {
	item, ok := state.Item(itemID)
	if !ok {
		return ErrUnknownItem
	}
	if !IsTerminal(item.Status) {
		return ErrNotReviewable
	}
	original := item.Reason
	item.Status = store.StatusAppealed
	if err := state.PutItem(item); err != nil {
		return err
	}
	if approve {
		item.Status = store.StatusFinal
		item.Reason = original
	} else {
		item.Status = store.StatusFinal
		item.Reason = NormalizeReason(reason)
	}
	if err := state.PutItem(item); err != nil {
		return err
	}
	return audit.Record(state, "appeal_resolved", item.ID+" final_reason="+original)
}
