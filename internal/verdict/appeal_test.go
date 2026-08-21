package verdict

import (
	"errors"
	"strings"
	"testing"

	"contentmod/internal/store"
)

// newState builds an empty in-memory state rooted at a temp dir.
func newTestState(t *testing.T) *store.State {
	t.Helper()
	return store.NewState(t.TempDir())
}

// finalizeReject puts an item through ingestion and finalizes it as rejected.
func finalizeReject(t *testing.T, state *store.State, id, reason string) {
	t.Helper()
	item := &store.Item{
		ID:        id,
		Publisher: "pub-1",
		Kind:      "post",
		Status:    store.StatusIngested,
		CreatedAt: store.NowUTC(),
	}
	if err := state.PutItem(item); err != nil {
		t.Fatalf("put item: %v", err)
	}
	if err := Final(state, id, false, reason); err != nil {
		t.Fatalf("final reject: %v", err)
	}
}

func TestAppealPreservesOriginalTerminalVerdict(t *testing.T) {
	state := newTestState(t)
	const id = "item-1"
	finalizeReject(t, state, id, "spam")

	// The original terminal verdict before the appeal.
	origItem, _ := state.Item(id)
	if origItem.Status != store.StatusRejected {
		t.Fatalf("pre-appeal status = %q, want rejected", origItem.Status)
	}
	if origItem.Reason != "spam" {
		t.Fatalf("pre-appeal reason = %q, want spam", origItem.Reason)
	}
	origFinalAt := origItem.FinalAt
	if origFinalAt == "" {
		t.Fatal("pre-appeal final_at not set")
	}

	// Appeal reverses the verdict to approved.
	if err := Appeal(state, id, true, ""); err != nil {
		t.Fatalf("appeal: %v", err)
	}

	appealed, _ := state.Item(id)
	// The appeal outcome lives on StatusFinal, not StatusApproved, so the
	// original terminal verdict is never overwritten in place.
	if appealed.Status != store.StatusFinal {
		t.Fatalf("post-appeal status = %q, want final", appealed.Status)
	}
	if appealed.Reason != "" {
		t.Fatalf("post-appeal approved reason = %q, want empty", appealed.Reason)
	}

	// The original terminal verdict must be fully recoverable.
	if appealed.OriginalStatus != store.StatusRejected {
		t.Errorf("original status = %q, want rejected", appealed.OriginalStatus)
	}
	if appealed.OriginalReason != "spam" {
		t.Errorf("original reason = %q, want spam", appealed.OriginalReason)
	}
	if appealed.OriginalFinalAt != origFinalAt {
		t.Errorf("original final_at changed: got %q, want %q", appealed.OriginalFinalAt, origFinalAt)
	}
	// The new final_at must be set (and, absent a same-timestamp collision,
	// differ from the original). We assert it is non-empty and that the
	// original timestamp is still recoverable separately.
	if appealed.FinalAt == "" {
		t.Error("appeal final_at not set")
	}
}

func TestAppealRejectKeepsOriginalAndRecordsReason(t *testing.T) {
	state := newTestState(t)
	const id = "item-2"
	finalizeReject(t, state, id, "spam")

	// Appeal upholds the rejection with a new, specific reason.
	if err := Appeal(state, id, false, "policy-7.2"); err != nil {
		t.Fatalf("appeal: %v", err)
	}

	appealed, _ := state.Item(id)
	if appealed.Status != store.StatusFinal {
		t.Fatalf("post-appeal status = %q, want final", appealed.Status)
	}
	if appealed.Reason != "policy-7.2" {
		t.Fatalf("post-appeal reason = %q, want policy-7.2", appealed.Reason)
	}
	// The original verdict is untouched and recoverable.
	if appealed.OriginalStatus != store.StatusRejected || appealed.OriginalReason != "spam" {
		t.Errorf("original verdict lost: status=%q reason=%q", appealed.OriginalStatus, appealed.OriginalReason)
	}
}

func TestAppealCannotBeReAppealed(t *testing.T) {
	state := newTestState(t)
	const id = "item-3"
	finalizeReject(t, state, id, "spam")

	if err := Appeal(state, id, true, ""); err != nil {
		t.Fatalf("first appeal: %v", err)
	}
	// A second appeal must not overwrite the appeal outcome or original.
	err := Appeal(state, id, false, "second")
	if err == nil {
		t.Fatal("second appeal unexpectedly succeeded, overwriting the appeal outcome")
	}
	if !errors.Is(err, ErrAlreadyAppealed) {
		t.Fatalf("second appeal err = %v, want ErrAlreadyAppealed", err)
	}
	// State must be unchanged: still the first appeal's outcome.
	appealed, _ := state.Item(id)
	if appealed.Status != store.StatusFinal {
		t.Errorf("state mutated after rejected re-appeal: status=%q", appealed.Status)
	}
	if appealed.OriginalStatus != store.StatusRejected || appealed.OriginalReason != "spam" {
		t.Errorf("original verdict mutated: status=%q reason=%q", appealed.OriginalStatus, appealed.OriginalReason)
	}
}

func TestAppealRejectsNonTerminal(t *testing.T) {
	state := newTestState(t)
	item := &store.Item{ID: "item-4", Status: store.StatusIngested, CreatedAt: store.NowUTC()}
	if err := state.PutItem(item); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := Appeal(state, "item-4", true, ""); !errors.Is(err, ErrNotReviewable) {
		t.Fatalf("appeal on non-terminal err = %v, want ErrNotReviewable", err)
	}
}

func TestAppealUnknownItem(t *testing.T) {
	state := newTestState(t)
	if err := Appeal(state, "missing", true, ""); !errors.Is(err, ErrUnknownItem) {
		t.Fatalf("appeal unknown err = %v, want ErrUnknownItem", err)
	}
}

func TestAppealRecordsBothVerdictsInAudit(t *testing.T) {
	state := newTestState(t)
	const id = "item-5"
	finalizeReject(t, state, id, "spam")
	if err := Appeal(state, id, false, "policy-7.2"); err != nil {
		t.Fatalf("appeal: %v", err)
	}
	entries := state.AuditByEvent("appeal_resolved")
	if len(entries) != 1 {
		t.Fatalf("appeal audit entries = %d, want 1", len(entries))
	}
	detail := entries[0].Detail
	if !strings.Contains(detail, "rejected") || !strings.Contains(detail, "spam") {
		t.Errorf("audit detail missing original verdict: %q", detail)
	}
	if !strings.Contains(detail, "policy-7.2") {
		t.Errorf("audit detail missing appeal reason: %q", detail)
	}
}

func TestBuildStatsCountsAppealOutcome(t *testing.T) {
	state := newTestState(t)
	// One original rejection, one appeal that approves it.
	finalizeReject(t, state, "a", "spam")
	if err := Appeal(state, "a", true, ""); err != nil {
		t.Fatalf("appeal: %v", err)
	}
	// One plain rejection that is never appealed.
	finalizeReject(t, state, "b", "ads")

	stats := BuildStats(state)
	// 'a' flipped to approved via appeal -> Approved=1; 'b' still rejected -> Rejected=1.
	if stats.Approved != 1 {
		t.Errorf("approved = %d, want 1", stats.Approved)
	}
	if stats.Rejected != 1 {
		t.Errorf("rejected = %d, want 1", stats.Rejected)
	}
	if stats.Appealed != 1 {
		t.Errorf("appealed = %d, want 1", stats.Appealed)
	}
}

func TestOriginalVerdictRecoverable(t *testing.T) {
	state := newTestState(t)
	const id = "item-6"
	finalizeReject(t, state, id, "spam")
	// Before appeal: no original snapshot.
	if _, _, _, ok := OriginalVerdict(state, id); ok {
		t.Fatal("OriginalVerdict reported ok before any appeal")
	}
	if err := Appeal(state, id, true, ""); err != nil {
		t.Fatalf("appeal: %v", err)
	}
	status, reason, _, ok := OriginalVerdict(state, id)
	if !ok {
		t.Fatal("OriginalVerdict not ok after appeal")
	}
	if status != store.StatusRejected || reason != "spam" {
		t.Errorf("original = %q/%q, want rejected/spam", status, reason)
	}
}
