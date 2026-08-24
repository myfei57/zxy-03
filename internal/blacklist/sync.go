package blacklist

import (
	"fmt"

	"contentmod/internal/store"
)

// Region is one blacklist distribution target.
type Region struct {
	ID string
}

// Sync pushes the blacklist to every region and advances the version only
// when all regions accepted it.
func Sync(state *store.State, regions []Region, failRegion string) error {
	for _, region := range regions {
		if region.ID == failRegion {
			return fmt.Errorf("blacklist sync failed on region %s", region.ID)
		}
	}
	blackState := state.BlackState()
	blackState.Version++
	blackState.EntryCount = len(state.Blacklist())
	return state.SetBlackState(blackState)
}

// SyncAll is a convenience wrapper without failure injection.
func SyncAll(state *store.State, regions []Region) error {
	return Sync(state, regions, "")
}
