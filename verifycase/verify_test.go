package verifycase

import (
	"testing"

	"contentmod/internal/assignment"
	"contentmod/internal/queue"
	"contentmod/internal/store"
)

func TestAssignmentProcessesEscalated(t *testing.T) {
	state := store.NewState(t.TempDir())
	for _, id := range []string{"item-a", "item-b"} {
		item := &store.Item{ID: id, Publisher: "p", Kind: "text", Status: store.StatusPending, CreatedAt: store.NowUTC()}
		if err := state.PutItem(item); err != nil {
			t.Fatal(err)
		}
		queue.Enqueue(state, id, queue.BasePriority)
	}
	if err := assignment.Escalate(state, "item-b"); err != nil {
		t.Fatal(err)
	}
	task, ok := assignment.Assign(state)
	if !ok {
		t.Fatal("no task assigned")
	}
	if task.ItemID != "item-b" {
		t.Fatalf("escalated task must be assigned first, got %s", task.ItemID)
	}
}
