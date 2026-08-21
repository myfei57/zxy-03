package queue

import "contentmod/internal/store"

// Stats summarizes the review queue.
func Stats(state *store.State) map[string]int {
	out := map[string]int{}
	for _, task := range state.Tasks() {
		out[task.State]++
		if task.Escalated {
			out["escalated"]++
		}
	}
	return out
}
