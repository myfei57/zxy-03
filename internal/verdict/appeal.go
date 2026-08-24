package verdict

import (
	"contentmod/internal/audit"
	"contentmod/internal/store"
)

// ErrAlreadyAppealed is returned when an item has already been through an
// appeal and its verdict is the appeal outcome, not the original terminal
// verdict.
var ErrAlreadyAppealed = newAppealError("item verdict is already an appeal outcome; cannot appeal again")

// appealError carries a stable message for appeal preconditions.
type appealError struct{ msg string }

func (e *appealError) Error() string { return e.msg }

func newAppealError(msg string) error { return &appealError{msg: msg} }

// IsOriginalTerminal reports whether a status is a real terminal verdict
// that an appeal can open from. StatusFinal is excluded: it is the outcome of
// an appeal, so an item there has already had its appeal and must not be
// re-appealed.
func IsOriginalTerminal(status string) bool {
	switch status {
	case store.StatusApproved, store.StatusRejected:
		return true
	}
	return false
}

// Appeal opens a new review flow on top of an item's original terminal
// verdict. The original final outcome (status, reason, finalized-at) is
// snapshotted onto the item the first time so it is never lost, and the appeal
// resolves into a new StatusFinal outcome rather than overwriting the
// terminal verdict.
func Appeal(state *store.State, itemID string, approve bool, reason string) error {
	item, ok := state.Item(itemID)
	if !ok {
		return ErrUnknownItem
	}
	// An appeal may only open from the original terminal verdict. StatusFinal
	// means an appeal has already resolved, and the state machine forbids
	// re-appealing a final outcome.
	if item.Status == store.StatusFinal {
		return ErrAlreadyAppealed
	}
	if !IsOriginalTerminal(item.Status) {
		return ErrNotReviewable
	}

	// Snapshot the original terminal verdict exactly once, on the first
	// appeal. Later appeals are already rejected above, so this guard exists
	// for safety against future flows that re-enter this path.
	if item.OriginalStatus == "" {
		item.OriginalStatus = item.Status
		item.OriginalReason = item.Reason
		item.OriginalFinalAt = item.FinalAt
	}

	// Drive the appeal through the review state machine: terminal ->
	// appealed -> final. The appeal outcome always resolves onto
	// StatusFinal so it never collides with the original terminal verdict
	// (which stays distinct and recoverable via the Original* fields). A
	// rejected appeal keeps its reason in item.Reason; an approved appeal
	// carries no reason.
	if !CanTransition(item.Status, store.StatusAppealed) {
		return ErrNotReviewable
	}
	item.Status = store.StatusAppealed

	if !CanTransition(item.Status, store.StatusFinal) {
		return ErrNotReviewable
	}
	item.Status = store.StatusFinal
	if approve {
		item.Reason = ""
	} else {
		item.Reason = NormalizeReason(reason)
	}
	item.FinalAt = store.NowUTC()

	if err := state.PutItem(item); err != nil {
		return err
	}

	// Record the appeal keeping both outcomes: the original terminal verdict
	// is preserved in the audit detail, so the terminal record is not lost.
	detail := item.ID +
		" original=" + item.OriginalStatus + ":" + item.OriginalReason +
		" appeal=" + item.Status + ":" + item.Reason
	return audit.Record(state, "appeal_resolved", detail)
}
