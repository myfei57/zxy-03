package verifycase

import (
	"testing"

	"contentmod/internal/blacklist"
	"contentmod/internal/store"
)

func TestBlacklistSyncHoldsVersionOnPartialFailure(t *testing.T) {
	state := store.NewState(t.TempDir())
	regions := []blacklist.Region{{ID: "cn-east"}, {ID: "cn-south"}, {ID: "global"}}
	if err := blacklist.Sync(state, regions, "cn-south"); err == nil {
		t.Fatal("expected the sync to report the failing region")
	}
	if version := state.BlackState().Version; version != 0 {
		t.Fatalf("blacklist version advanced despite partial sync failure: %d", version)
	}
}
