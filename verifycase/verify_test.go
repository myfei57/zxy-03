package verifycase

import (
	"strings"
	"testing"

	"contentmod/internal/audit"
	"contentmod/internal/store"
	"contentmod/internal/verdict"
)

func TestAppealPreservesFinalReason(t *testing.T) {
	state := store.NewState(t.TempDir())
	item := &store.Item{ID: "item-1", Publisher: "p", Kind: "text", Status: store.StatusPending, CreatedAt: store.NowUTC()}
	if err := state.PutItem(item); err != nil {
		t.Fatal(err)
	}
	if err := verdict.Final(state, item.ID, false, "policy-violation"); err != nil {
		t.Fatal(err)
	}
	if err := verdict.Appeal(state, item.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if item.Status != store.StatusFinal {
		t.Fatalf("appeal should resolve onto the final state, got %s", item.Status)
	}
	if item.Reason != "policy-violation" {
		t.Fatalf("appeal lost the original rejection reason: got %q", item.Reason)
	}
	found := false
	for _, entry := range audit.LastN(state, 5) {
		if entry.Event == "appeal_resolved" && strings.Contains(entry.Detail, "policy-violation") {
			found = true
		}
	}
	if !found {
		t.Fatal("audit trail does not keep the original rejection reason")
	}
}
