package queue

import (
	"contentmod/internal/store"
	"contentmod/internal/verdict"
)

// Recover re-enqueues pending tasks whose items are not in a terminal
// review state; terminal items are never brought back.
func Recover(state *store.State) int {
	count := 0
	for _, task := range state.Tasks() {
		item, ok := state.Item(task.ItemID)
		if !ok || verdict.IsTerminal(item.Status) {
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
