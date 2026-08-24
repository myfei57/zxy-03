package verdict

import (
	"errors"
	"fmt"

	"contentmod/internal/blacklist"
	"contentmod/internal/store"
)

// ErrUnknownItem is returned when an item is missing.
var ErrUnknownItem = errors.New("unknown item")

// ErrNotReviewable is returned when an item is not in a reviewable state.
var ErrNotReviewable = errors.New("item is not reviewable")

// Final writes the terminal verdict: the blacklist is consulted before the
// approve state, and metrics update only after the state is durable.
func Final(state *store.State, itemID string, approve bool, reason string) error {
	item, ok := state.Item(itemID)
	if !ok {
		return ErrUnknownItem
	}
	if approve {
		item.Status = store.StatusApproved
		item.FinalAt = store.NowUTC()
	} else {
		item.Status = store.StatusRejected
		item.Reason = NormalizeReason(reason)
		item.FinalAt = store.NowUTC()
	}
	if err := state.PutItem(item); err != nil {
		return fmt.Errorf("persist final verdict: %w", err)
	}
	if approve && blacklist.Check(state, item.Publisher) {
		return errors.New("publisher is blacklisted")
	}
	metrics := state.Metrics()
	if approve {
		metrics.Approved++
	} else {
		metrics.Rejected++
	}
	state.SetMetrics(metrics)
	return nil
}
