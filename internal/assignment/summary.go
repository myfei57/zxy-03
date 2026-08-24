package assignment

import (
	"time"

	"contentmod/internal/store"
)

// Summary describes the SLA state of the review queue.
type Summary struct {
	TotalTasks     int   `json:"total_tasks"`
	Escalated      int   `json:"escalated"`
	Pending        int   `json:"pending"`
	MaxWaitSeconds int64 `json:"max_wait_seconds"`
	Overdue        int   `json:"overdue"`
}

// BuildSummary computes SLA statistics.
func BuildSummary(state *store.State, slaSeconds int64) Summary {
	summary := Summary{
		TotalTasks: len(state.Tasks()),
		Escalated:  len(state.EscalatedTasks()),
		Pending:    len(state.TasksInState("pending")),
	}
	now := time.Now()
	for _, task := range state.Tasks() {
		item, ok := state.Item(task.ItemID)
		if !ok {
			continue
		}
		created, err := time.Parse(time.RFC3339, item.CreatedAt)
		if err != nil {
			continue
		}
		wait := now.Sub(created).Seconds()
		if wait > float64(summary.MaxWaitSeconds) {
			summary.MaxWaitSeconds = int64(wait)
		}
		if !task.Escalated && task.State == "pending" && wait >= float64(slaSeconds) {
			summary.Overdue++
		}
	}
	return summary
}

// OverdueTasks returns pending tasks that exceeded the SLA window.
func OverdueTasks(state *store.State, slaSeconds int64) []*store.QueueTask {
	now := time.Now()
	out := make([]*store.QueueTask, 0)
	for _, task := range state.Tasks() {
		if task.Escalated || task.State != "pending" {
			continue
		}
		item, ok := state.Item(task.ItemID)
		if !ok {
			continue
		}
		created, err := time.Parse(time.RFC3339, item.CreatedAt)
		if err != nil {
			continue
		}
		if now.Sub(created).Seconds() >= float64(slaSeconds) {
			out = append(out, task)
		}
	}
	return out
}
