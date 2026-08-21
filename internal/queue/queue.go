// Package queue manages the human review queue and recovery.
package queue

import (
	"contentmod/internal/store"
)

// Enqueue adds an item to the review queue as pending. It refuses terminal
// items: once an item has been finalized it must never re-enter the human
// queue, or a finalized-but-archived item could be reviewed again. The
// boolean reports whether the task was actually enqueued.
func Enqueue(state *store.State, itemID string, priority int) bool {
	if item, ok := state.Item(itemID); ok && store.IsTerminal(item.Status) {
		return false
	}
	state.PutTask(&store.QueueTask{
		ItemID:   itemID,
		Priority: PriorityFor(priority, false),
		State:    "pending",
	})
	return true
}

// Dequeue returns the highest priority pending task.
func Dequeue(state *store.State) (*store.QueueTask, bool) {
	var best *store.QueueTask
	for _, task := range state.Tasks() {
		if task.State != "pending" {
			continue
		}
		if best == nil || task.Priority > best.Priority {
			best = task
		}
	}
	if best == nil {
		return nil, false
	}
	best.State = "assigned"
	state.PutTask(best)
	return best, true
}

// TaskState returns the current state of a task.
func TaskState(state *store.State, itemID string) string {
	task, ok := state.Task(itemID)
	if !ok {
		return ""
	}
	return task.State
}
