package queue

import (
	"contentmod/internal/store"
)

// Recover re-enqueues assigned tasks so they get reviewed again.
func Recover(state *store.State) int {
	count := 0
	for _, task := range state.Tasks() {
		_, ok := state.Item(task.ItemID)
		if !ok {
			continue
		}
		if task.State == "assigned" {
			task.State = "pending"
			state.PutTask(task)
			count++
		}
	}
	return count
}
