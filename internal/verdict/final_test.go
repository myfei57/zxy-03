package verdict

import (
	"testing"

	"contentmod/internal/store"
)

// TestFinalThenIsTerminal locks the end-to-end contract behind the regression:
// after Final rejects an item, the item is terminal and must therefore be
// un-enqueueable and un-recoverable by the queue layer. This guards the
// invariant from the verdict side (the queue side is covered in the queue
// package).
func TestFinalThenIsTerminal(t *testing.T) {
	state := store.NewState(t.TempDir())
	state.PutItem(&store.Item{
		ID:        "i",
		Publisher: "pub",
		Kind:      "post",
		Status:    store.StatusHumanReview,
		CreatedAt: "2024-01-01T00:00:00Z",
	})

	if err := Final(state, "i", false, "spam"); err != nil {
		t.Fatalf("Final: %v", err)
	}
	item, ok := state.Item("i")
	if !ok {
		t.Fatal("item vanished after Final")
	}
	if !IsTerminal(item.Status) {
		t.Fatalf("after Final(reject) status=%q is not terminal, want terminal", item.Status)
	}
	if item.Status != store.StatusRejected {
		t.Fatalf("status = %q, want %q", item.Status, store.StatusRejected)
	}
	if item.FinalAt == "" {
		t.Fatal("FinalAt not set on a finalized item")
	}
}

// TestFinalApprovesWithBlacklist confirms the existing approve-blocked-by-
// blacklist path is untouched by the terminal-guard refactor.
func TestFinalApprovesWithBlacklist(t *testing.T) {
	state := store.NewState(t.TempDir())
	state.PutItem(&store.Item{
		ID:        "i",
		Publisher: "badpub",
		Kind:      "post",
		Status:    store.StatusHumanReview,
		CreatedAt: "2024-01-01T00:00:00Z",
	})
	state.PutBlacklist(&store.BlacklistEntry{Publisher: "badpub", Reason: "banned", AddedAt: "2024-01-01T00:00:00Z"})

	if err := Final(state, "i", true, ""); err == nil {
		t.Fatal("Final approved a blacklisted publisher; want error")
	}
	item, _ := state.Item("i")
	if IsTerminal(item.Status) {
		t.Fatalf("status=%q became terminal despite blocked approve; want still reviewable", item.Status)
	}
}
