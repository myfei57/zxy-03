package queue

import (
	"contentmod/internal/store"
)

// Recover re-enqueues assigned tasks so they get reviewed again. It must never
// revive a finalized item: when an item reached a terminal review state its
// queue task may still linger as "assigned" (finalize does not clean up the
// task). Such an orphaned task is retired instead of being flipped back to
// "pending", so a finalized-but-archived item can never be re-opened by the
// recycle sweep. The returned count reflects only tasks genuinely re-queued.
func Recover(state *store.State) int {
	count := 0
	for _, task := range state.Tasks() {
		item, ok := state.Item(task.ItemID)
		if !ok {
			continue
		}
		if store.IsTerminal(item.Status) {
			// The item was finalized while assigned; drop the orphaned task
			// rather than breathing life back into a closed review.
			state.DeleteTask(task.ItemID)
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
