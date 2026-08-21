package queue

import (
	"testing"

	"contentmod/internal/store"
)

// putItem is a test helper that installs an item in the in-memory state with a
// fixed status, mirroring the shape intake/verdict produce.
func putItem(state *store.State, id, status string) {
	state.PutItem(&store.Item{
		ID:        id,
		Publisher: "pub",
		Kind:      "post",
		Status:    status,
		CreatedAt: "2024-01-01T00:00:00Z",
	})
}

// TestRecoverDoesNotReviveFinalized reproduces the regression: an item was
// finalized (rejected + archived) while its queue task still lingered in the
// "assigned" state. The recycle sweep used to flip that task back to
// "pending", which put a terminal item back into the human queue. Recover must
// instead retire the orphaned task and never resurrect the review.
func TestRecoverDoesNotReviveFinalized(t *testing.T) {
	state := store.NewState(t.TempDir())
	putItem(state, "i-rejected", store.StatusRejected)
	// Simulate the post-finalize orphan: the task is still "assigned" because
	// Final never cleared it.
	state.PutTask(&store.QueueTask{ItemID: "i-rejected", Priority: BasePriority, State: "assigned"})

	recovered := Recover(state)

	if recovered != 0 {
		t.Fatalf("Recover re-queued a terminal item; recovered=%d, want 0", recovered)
	}
	if _, ok := state.Task("i-rejected"); ok {
		t.Fatal("Recover left an orphaned task for a finalized item; it must be retired")
	}
	// A subsequent dequeue must not surface the finalized item.
	if task, ok := Dequeue(state); ok {
		t.Fatalf("Dequeue returned a finalized item's task: %+v", task)
	}
}

// TestRecoverDoesNotReviveApprovedAndFinal covers the other terminal statuses
// the recycle sweep used to be able to revive.
func TestRecoverDoesNotReviveApprovedAndFinal(t *testing.T) {
	for _, status := range []string{store.StatusApproved, store.StatusFinal} {
		state := store.NewState(t.TempDir())
		putItem(state, "item", status)
		state.PutTask(&store.QueueTask{ItemID: "item", Priority: BasePriority, State: "assigned"})

		if got := Recover(state); got != 0 {
			t.Errorf("status=%s: Recover re-queued terminal item; got %d, want 0", status, got)
		}
		if _, ok := state.Task("item"); ok {
			t.Errorf("status=%s: orphaned task was not retired", status)
		}
	}
}

// TestRecoverRequeuesLiveAssigned confirms the legitimate recovery path still
// works: an assigned task whose item is NOT terminal must be flipped back to
// pending so it can be reviewed again after a crash mid-review.
func TestRecoverRequeuesLiveAssigned(t *testing.T) {
	state := store.NewState(t.TempDir())
	putItem(state, "i-live", store.StatusHumanReview)
	state.PutTask(&store.QueueTask{ItemID: "i-live", Priority: BasePriority, State: "assigned"})

	recovered := Recover(state)
	if recovered != 1 {
		t.Fatalf("Recover re-queued %d live tasks, want 1", recovered)
	}
	task, ok := state.Task("i-live")
	if !ok {
		t.Fatal("Recover dropped a live task that it must keep")
	}
	if task.State != "pending" {
		t.Fatalf("live task state = %q, want pending", task.State)
	}
}

// TestRecoverSkipsMissingItem ensures a task whose item was deleted is left
// alone (the existing behavior), rather than crashing.
func TestRecoverSkipsMissingItem(t *testing.T) {
	state := store.NewState(t.TempDir())
	state.PutTask(&store.QueueTask{ItemID: "ghost", Priority: BasePriority, State: "assigned"})

	if got := Recover(state); got != 0 {
		t.Fatalf("Recover re-queued a ghost item; got %d, want 0", got)
	}
}

// TestEnqueueRejectsTerminal asserts the explicit requirement that a terminal
// item can never be enqueued, no matter how many times an operator pokes the
// enqueue endpoint.
func TestEnqueueRejectsTerminal(t *testing.T) {
	for _, status := range []string{store.StatusApproved, store.StatusRejected, store.StatusFinal} {
		state := store.NewState(t.TempDir())
		putItem(state, "item", status)

		if ok := Enqueue(state, "item", BasePriority); ok {
			t.Errorf("status=%s: Enqueue accepted a terminal item, want false", status)
		}
		if _, ok := state.Task("item"); ok {
			t.Errorf("status=%s: Enqueue created a task for a terminal item", status)
		}
	}
}

// TestEnqueueAcceptsLive confirms non-terminal items still enqueue normally.
func TestEnqueueAcceptsLive(t *testing.T) {
	state := store.NewState(t.TempDir())
	putItem(state, "item", store.StatusHumanReview)

	if !Enqueue(state, "item", BasePriority) {
		t.Fatal("Enqueue refused a live item")
	}
	task, ok := state.Task("item")
	if !ok || task.State != "pending" {
		t.Fatalf("live item not enqueued as pending; task=%+v ok=%v", task, ok)
	}
}
