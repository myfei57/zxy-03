package verifycase

import (
	"testing"
	"time"

	"contentmod/internal/assignment"
	"contentmod/internal/queue"
	"contentmod/internal/store"
)

func TestEscalationTimerExcludesRestart(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)
	item := &store.Item{ID: "item-1", Publisher: "p", Kind: "text", Status: store.StatusPending, CreatedAt: time.Now().UTC().Add(-3 * time.Hour).Format(time.RFC3339)}
	if err := state.PutItem(item); err != nil {
		t.Fatal(err)
	}
	queue.Enqueue(state, item.ID, queue.BasePriority)
	now := time.Now()
	if got := assignment.TimerTick(state, now, 3600); got != 1 {
		t.Fatalf("first SLA tick should escalate the overdue task, got %d", got)
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	restarted := store.NewState(dir)
	if err := restarted.Load(); err != nil {
		t.Fatal(err)
	}
	if got := assignment.TimerTick(restarted, now.Add(30*time.Minute), 3600); got != 0 {
		t.Fatalf("SLA timer re-escalated an already escalated task after restart, got %d", got)
	}
	record, ok := restarted.Escalation(item.ID)
	if !ok {
		t.Fatal("escalation record is missing after restart")
	}
	if record.Count != 1 {
		t.Fatalf("escalation count should stay at 1, got %d", record.Count)
	}
}
