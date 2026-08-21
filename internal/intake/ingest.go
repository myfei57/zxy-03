package intake

import (
	"fmt"

	"contentmod/internal/store"
)

// Ingest persists the item first and only then advances it to the ingested
// state, so a storage failure leaves no record claiming to be ingested that
// is not actually on disk.
func Ingest(state *store.State, publisher, kind string) (*store.Item, error) {
	item := NewItem(publisher, kind)
	if err := state.PutItem(item); err != nil {
		return nil, fmt.Errorf("ingest item: %w", err)
	}
	item.Status = store.StatusIngested
	if err := state.PutItem(item); err != nil {
		return nil, fmt.Errorf("mark ingested: %w", err)
	}
	return item, nil
}
