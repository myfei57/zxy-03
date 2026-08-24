// Package intake ingests UGC content and hands it to auto or human review.
package intake

import (
	"github.com/google/uuid"

	"contentmod/internal/store"
)

// NewItem builds a pending item for ingestion.
func NewItem(publisher, kind string) *store.Item {
	return &store.Item{
		ID:        uuid.NewString(),
		Publisher: publisher,
		Kind:      kind,
		Status:    store.StatusPending,
		CreatedAt: store.NowUTC(),
	}
}
