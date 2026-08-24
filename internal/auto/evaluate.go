package auto

import (
	"contentmod/internal/store"
)

// Evaluate judges an item with the currently effective rule state. The
// returned version is the rule version that was applied.
func Evaluate(state *store.State, item *store.Item, score float64) (bool, int64, error) {
	book := VersionBook{}
	version := book.Read(state)
	threshold, ok := ThresholdForVersion(state, version)
	if !ok {
		item.Status = store.StatusHumanReview
		return false, 0, nil
	}
	item.RuleVersion = version
	if score >= threshold {
		item.Status = store.StatusAutoReject
		return false, version, nil
	}
	item.Status = store.StatusAutoPass
	return true, version, nil
}
