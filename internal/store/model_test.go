package store

import "testing"

// TestIsTerminal pins the single definition of which review statuses are
// terminal. The queue, recovery and verdict layers all consult this so a
// finalized item can never be revived; a status added here without updating
// this table would silently break that guarantee.
func TestIsTerminal(t *testing.T) {
	terminal := []string{StatusApproved, StatusRejected, StatusFinal}
	for _, status := range terminal {
		if !IsTerminal(status) {
			t.Errorf("IsTerminal(%q) = false, want true", status)
		}
	}
	nonTerminal := []string{
		StatusPending, StatusIngested, StatusAutoPass, StatusAutoReject,
		StatusHumanReview, StatusAppealed, "", "unknown",
	}
	for _, status := range nonTerminal {
		if IsTerminal(status) {
			t.Errorf("IsTerminal(%q) = true, want false", status)
		}
	}
}

// TestDeleteTask verifies that deleting a task removes it so a subsequent
// lookup reports it gone; deleting a missing task must be a no-op.
func TestDeleteTask(t *testing.T) {
	state := NewState(t.TempDir())
	state.PutTask(&QueueTask{ItemID: "i", State: "pending"})

	state.DeleteTask("i")
	if _, ok := state.Task("i"); ok {
		t.Fatal("DeleteTask did not remove the task")
	}
	// Idempotent: deleting again must not panic or error.
	state.DeleteTask("i")
}
