package verifycase

import (
	"testing"

	"contentmod/internal/store"
	"contentmod/internal/verdict"
)

func TestAppealNeverOverwritesFinal(t *testing.T) {
	state := store.NewState(t.TempDir())
	item := &store.Item{ID: "item-1", Publisher: "p", Kind: "text", Status: store.StatusPending, CreatedAt: store.NowUTC()}
	if err := state.PutItem(item); err != nil {
		t.Fatal(err)
	}
	if err := verdict.Final(state, item.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if item.Status != store.StatusApproved {
		t.Fatalf("expected approved terminal state, got %s", item.Status)
	}
	finalAt := item.FinalAt
	if err := verdict.Appeal(state, item.ID, false, "user disagreement"); err != nil {
		t.Fatal(err)
	}
	if item.Status != store.StatusFinal {
		t.Fatalf("appeal must resolve onto the final state, got %s", item.Status)
	}
	if item.Reason != "user disagreement" {
		t.Fatalf("appeal resolution reason lost, got %q", item.Reason)
	}
	if item.FinalAt != finalAt {
		t.Fatalf("appeal overwrote the original final record: %q -> %q", finalAt, item.FinalAt)
	}
}
