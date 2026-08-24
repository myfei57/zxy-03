package intake

import (
	"fmt"

	"contentmod/internal/store"
)

// Ingest durably stores the item first and only then marks it ingested, so
// a failed write never leaves an ingested-but-missing item.
func Ingest(state *store.State, publisher, kind string) (*store.Item, error) {
	item := NewItem(publisher, kind)
	if err := state.PutItem(item); err != nil {
		return nil, fmt.Errorf("ingest item: %w", err)
	}
	item.Status = store.StatusIngested
	if err := state.PutItem(item); err != nil {
		return nil, fmt.Errorf("mark item ingested: %w", err)
	}
	return item, nil
}
