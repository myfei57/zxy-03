package verifycase

import (
	"testing"

	"contentmod/internal/blacklist"
	"contentmod/internal/store"
	"contentmod/internal/verdict"
)

func TestBlacklistBlocksBeforeApprove(t *testing.T) {
	state := store.NewState(t.TempDir())
	item := &store.Item{ID: "item-1", Publisher: "bad-publisher", Kind: "text", Status: store.StatusPending, CreatedAt: store.NowUTC()}
	if err := state.PutItem(item); err != nil {
		t.Fatal(err)
	}
	blacklist.Add(state, "bad-publisher", "abuse")
	_ = verdict.Final(state, item.ID, true, "")
	after, _ := state.Item(item.ID)
	if after.Status == store.StatusApproved {
		t.Fatal("item was marked approved before the blacklist check")
	}
}
