package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"contentmod/internal/intake"
	"contentmod/internal/store"
)

func TestIntakeDurableBeforeState(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "items"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}
	state := store.NewState(dir)
	_, err := intake.Ingest(state, "pub-1", "text")
	if err == nil {
		t.Fatal("expected the durable store write to fail")
	}
	for _, item := range state.ListItems() {
		if item.Status == store.StatusIngested {
			t.Fatal("item was marked ingested even though the durable write failed")
		}
	}
}
