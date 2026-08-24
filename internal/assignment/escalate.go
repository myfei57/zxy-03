package assignment

import (
	"time"

	"contentmod/internal/queue"
	"contentmod/internal/store"
)

// Escalate raises a task's priority and records the escalation. Tasks that
// were already escalated are never escalated again.
func Escalate(state *store.State, itemID string) error {
	task, ok := state.Task(itemID)
	if !ok {
		return ErrNoTask
	}
	if task.Escalated {
		return ErrAlreadyEscalated
	}
	record, _ := state.Escalation(itemID)
	if record == nil {
		record = &store.EscalationRecord{ItemID: itemID}
	}
	task.Escalated = true
	task.EscalatedAt = store.NowUTC()
	task.Priority = queue.PriorityFor(task.Priority, true)
	record.Escalated = true
	record.EscalatedAt = task.EscalatedAt
	record.Count++
	state.PutTask(task)
	state.PutEscalation(record)
	return nil
}

// TimerTick escalates pending tasks that exceeded the SLA window, skipping
// tasks that are already escalated.
func TimerTick(state *store.State, now time.Time, slaSeconds int64) int {
	count := 0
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
			_ = Escalate(state, task.ItemID)
			count++
		}
	}
	return count
}

// ErrNoTask is returned when a task is missing.
var ErrNoTask = errNoTask{}

type errNoTask struct{}

func (errNoTask) Error() string { return "no such task" }

// ErrAlreadyEscalated is returned when a task is escalated twice.
var ErrAlreadyEscalated = errAlreadyEscalated{}

type errAlreadyEscalated struct{}

func (errAlreadyEscalated) Error() string { return "task already escalated" }
