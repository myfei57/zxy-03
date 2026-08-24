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

// Dequeue returns the highest priority pending task.
func Dequeue(state *store.State) (*store.QueueTask, bool) {
	var best *store.QueueTask
	for _, task := range state.Tasks() {
		if task.State != "pending" || task.Escalated {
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
