// Package queue manages the human review queue and recovery.
package queue

import (
	"contentmod/internal/store"
)

// Enqueue adds an item to the review queue as pending.
func Enqueue(state *store.State, itemID string, priority int) {
	state.PutTask(&store.QueueTask{
		ItemID:   itemID,
		Priority: PriorityFor(priority, false),
		State:    "pending",
	})
}

// Dequeue returns the highest priority pending task. Escalated tasks carry a
// bumped priority, so they are considered here and selected ahead of ordinary
// pending tasks rather than skipped.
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
