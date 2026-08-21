package queue_test

import (
	"testing"

	"contentmod/internal/assignment"
	"contentmod/internal/queue"
	"contentmod/internal/store"
)

// Regression: an escalated task must be picked by Dequeue (using its current,
// bumped priority) instead of being skipped until timeout.
func TestDequeuePicksEscalatedTask(t *testing.T) {
	state := store.NewState(t.TempDir())
	// Ordinary pending tasks at base priority.
	queue.Enqueue(state, "normal", 10)
	queue.Enqueue(state, "other", 10)

	// Escalate "normal" -> its priority is bumped +90 and flagged Escalated.
	if err := assignment.Escalate(state, "normal"); err != nil {
		t.Fatalf("escalate: %v", err)
	}

	// Dequeue must select the escalated task (highest priority pending).
	got, ok := queue.Dequeue(state)
	if !ok {
		t.Fatal("expected a task, got none")
	}
	if got.ItemID != "normal" {
		t.Fatalf("expected escalated task 'normal', got %q (escalated task was skipped)", got.ItemID)
	}
	if !got.Escalated {
		t.Fatal("selected task should be the escalated one")
	}
}
