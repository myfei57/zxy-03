package intake

import (
	"fmt"

	"contentmod/internal/store"
)

// Ingest marks the item ingested and stores it.
func Ingest(state *store.State, publisher, kind string) (*store.Item, error) {
	item := NewItem(publisher, kind)
	item.Status = store.StatusIngested
	if err := state.PutItem(item); err != nil {
		return nil, fmt.Errorf("ingest item: %w", err)
	}
	return item, nil
}
