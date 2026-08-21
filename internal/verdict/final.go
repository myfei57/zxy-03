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

// Final writes the terminal verdict. The blacklist is consulted before the
// approve state is written: a blacklisted publisher is rejected outright so the
// blocked content never reaches the approved state, and metrics update only
// after the state is durable.
func Final(state *store.State, itemID string, approve bool, reason string) error {
	item, ok := state.Item(itemID)
	if !ok {
		return ErrUnknownItem
	}
	// Blacklist gate must run before any approved state is durable, otherwise a
	// blocked publisher's content is already approved when the hit is detected.
	if approve && blacklist.Check(state, item.Publisher) {
		approve = false
		reason = "blacklisted"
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
	metrics := state.Metrics()
	if approve {
		metrics.Approved++
	} else {
		metrics.Rejected++
	}
	state.SetMetrics(metrics)
	return nil
}
