package blacklist

import "contentmod/internal/store"

// View combines entries with the synchronized version.
type View struct {
	Version int64                   `json:"version"`
	Entries []*store.BlacklistEntry `json:"entries"`
}

// List returns the blacklist view.
func List(state *store.State) View {
	return View{
		Version: state.BlackState().Version,
		Entries: state.Blacklist(),
	}
}
