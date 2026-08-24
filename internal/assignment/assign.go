// Package assignment picks review tasks and manages SLA escalation.
package assignment

import (
	"contentmod/internal/queue"
	"contentmod/internal/store"
)

// Assign takes the next task from the queue using its current escalated
// priority, so escalated tasks are never skipped.
func Assign(state *store.State) (*store.QueueTask, bool) {
	return queue.Dequeue(state)
}
