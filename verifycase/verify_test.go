package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"contentmod/internal/store"
	"contentmod/internal/verdict"
)

func TestReviewStateDurableBeforeMetrics(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)
	item := &store.Item{ID: "item-1", Publisher: "p", Kind: "text", Status: store.StatusHumanReview, CreatedAt: store.NowUTC()}
	if err := state.PutItem(item); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "items")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "items"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verdict.Final(state, item.ID, true, ""); err == nil {
		t.Fatal("expected the terminal write to fail")
	}
	if metrics := state.Metrics(); metrics.Approved != 0 {
		t.Fatalf("metrics advanced before the terminal state was durable, approved=%d", metrics.Approved)
	}
}
