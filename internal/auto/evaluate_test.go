package auto

import (
	"testing"

	"contentmod/internal/intake"
	"contentmod/internal/store"
)

// TestEvaluateUsesCurrentRuleVersion ensures that after a new rule is
// published, newly evaluated content is judged against the new rule's
// threshold and version rather than a stale snapshot cached at process
// start. Regression test for the "机审还在用旧规则判新内容" defect.
func TestEvaluateUsesCurrentRuleVersion(t *testing.T) {
	state := store.NewState(t.TempDir())

	// Initial rule: threshold 60. A score of 50 passes.
	v1 := PublishRule(state, "rule-v1", 60)
	item1 := ingestItem(state)

	passed1, ruleVer1, err := Evaluate(state, item1, 50)
	if err != nil {
		t.Fatalf("Evaluate item1: %v", err)
	}
	if ruleVer1 != v1.Version {
		t.Fatalf("item1 judged by rule version %d, want %d", ruleVer1, v1.Version)
	}
	if !passed1 {
		t.Fatalf("item1 expected to pass with score 50 under threshold 60, got rejected")
	}
	if item1.RuleVersion != v1.Version {
		t.Fatalf("item1.RuleVersion = %d, want %d", item1.RuleVersion, v1.Version)
	}
	if item1.Status != store.StatusAutoPass {
		t.Fatalf("item1.Status = %q, want %q", item1.Status, store.StatusAutoPass)
	}

	// Operations publishes a stricter rule: threshold 40. The same score
	// of 50 must now be rejected, and judged under the new version.
	v2 := PublishRule(state, "rule-v2", 40)
	item2 := ingestItem(state)

	passed2, ruleVer2, err := Evaluate(state, item2, 50)
	if err != nil {
		t.Fatalf("Evaluate item2: %v", err)
	}
	if ruleVer2 != v2.Version {
		t.Fatalf("item2 judged by rule version %d, want %d (new rule not applied)", ruleVer2, v2.Version)
	}
	if passed2 {
		t.Fatalf("item2 expected to be rejected with score 50 under new threshold 40, but passed")
	}
	if item2.RuleVersion != v2.Version {
		t.Fatalf("item2.RuleVersion = %d, want %d", item2.RuleVersion, v2.Version)
	}
	if item2.Status != store.StatusAutoReject {
		t.Fatalf("item2.Status = %q, want %q", item2.Status, store.StatusAutoReject)
	}
}

// TestEvaluateRevisitsThresholdAfterRepublish ensures that republishing a
// rule with a higher version (but same numeric threshold value) still flips
// the verdict when the score sits exactly on the boundary, proving the
// evaluation reads live state rather than a memoized number.
func TestEvaluateRevisitsThresholdAfterRepublish(t *testing.T) {
	state := store.NewState(t.TempDir())

	// threshold 50, score 50 -> rejected (>= threshold).
	PublishRule(state, "rule-a", 50)
	item1 := ingestItem(state)
	passed1, _, err := Evaluate(state, item1, 50)
	if err != nil {
		t.Fatalf("Evaluate item1: %v", err)
	}
	if passed1 {
		t.Fatalf("item1 score 50 under threshold 50 should be rejected, got pass")
	}

	// Republish with threshold 51: the same score of 50 must now pass.
	v2 := PublishRule(state, "rule-b", 51)
	item2 := ingestItem(state)
	passed2, ruleVer2, err := Evaluate(state, item2, 50)
	if err != nil {
		t.Fatalf("Evaluate item2: %v", err)
	}
	if ruleVer2 != v2.Version {
		t.Fatalf("item2 judged by rule version %d, want %d", ruleVer2, v2.Version)
	}
	if !passed2 {
		t.Fatalf("item2 score 50 under threshold 51 should pass, got rejected (stale threshold)")
	}
}

// TestVersionBookReadReflectsCurrentVersion asserts that the version book
// reports the current effective version even after a new rule is published,
// i.e. it never returns a cached prior version.
func TestVersionBookReadReflectsCurrentVersion(t *testing.T) {
	state := store.NewState(t.TempDir())
	book := VersionBook{}

	v1 := PublishRule(state, "rule-v1", 60)
	if got := book.Read(state); got != v1.Version {
		t.Fatalf("VersionBook.Read after first publish = %d, want %d", got, v1.Version)
	}

	v2 := PublishRule(state, "rule-v2", 40)
	if got := book.Read(state); got != v2.Version {
		t.Fatalf("VersionBook.Read after second publish = %d, want %d (returned stale version)", got, v2.Version)
	}
}

func ingestItem(state *store.State) *store.Item {
	item, err := intake.Ingest(state, "publisher", "comment")
	if err != nil {
		panic(err)
	}
	return item
}
