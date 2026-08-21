package verifycase

import (
	"testing"

	"contentmod/internal/queue"
	"contentmod/internal/store"
	"contentmod/internal/verdict"
)

func TestTerminalItemNeverRequeued(t *testing.T) {
	state := store.NewState(t.TempDir())
	item := &store.Item{ID: "item-1", Publisher: "p", Kind: "text", Status: store.StatusPending, CreatedAt: store.NowUTC()}
	if err := state.PutItem(item); err != nil {
		t.Fatal(err)
	}
	queue.Enqueue(state, item.ID, queue.BasePriority)
	task, ok := queue.Dequeue(state)
	if !ok {
		t.Fatal("no task to assign")
	}
	if task.State != "assigned" {
		t.Fatalf("task should be assigned after dequeue, got %s", task.State)
	}
	if err := verdict.Final(state, item.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if !verdict.IsTerminal(item.Status) {
		t.Fatalf("item should be terminal after finalization, got %s", item.Status)
	}
	if got := queue.Recover(state); got != 0 {
		t.Fatalf("terminal item was requeued: recovery touched %d tasks", got)
	}
	after, ok := state.Task(item.ID)
	if ok && after.State == "pending" {
		t.Fatal("terminal item reappeared in the review queue")
	}
}
