package verifycase

import (
	"testing"

	"contentmod/internal/auto"
	"contentmod/internal/store"
)

func TestAutoReviewUsesCurrentRules(t *testing.T) {
	state := store.NewState(t.TempDir())
	auto.PublishRule(state, "v1", 50)
	first := &store.Item{ID: "item-1", Publisher: "p", Kind: "text", Status: store.StatusPending, CreatedAt: store.NowUTC()}
	if err := state.PutItem(first); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auto.Evaluate(state, first, 60); err != nil {
		t.Fatal(err)
	}
	if first.Status != store.StatusAutoReject {
		t.Fatalf("first item should be rejected by the v1 threshold, got %s", first.Status)
	}
	auto.PublishRule(state, "v2", 90)
	second := &store.Item{ID: "item-2", Publisher: "p", Kind: "text", Status: store.StatusPending, CreatedAt: store.NowUTC()}
	if err := state.PutItem(second); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auto.Evaluate(state, second, 60); err != nil {
		t.Fatal(err)
	}
	if second.Status != store.StatusAutoPass {
		t.Fatalf("second item must be judged by the current v2 threshold, got %s", second.Status)
	}
	if second.RuleVersion != 2 {
		t.Fatalf("second item should record the current rule version 2, got %d", second.RuleVersion)
	}
}
