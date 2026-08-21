package auto

import "contentmod/internal/store"

// Report aggregates auto review outcomes per rule version.
type Report struct {
	CurrentVersion int64         `json:"current_version"`
	ByVersion      map[int64]int `json:"by_version"`
	Passed         int           `json:"passed"`
	Rejected       int           `json:"rejected"`
	ToHuman        int           `json:"to_human"`
}

// BuildReport computes auto review statistics.
func BuildReport(state *store.State) Report {
	report := Report{
		CurrentVersion: CurrentVersion(state),
		ByVersion:      make(map[int64]int),
	}
	for _, item := range state.ListItems() {
		if item.RuleVersion > 0 {
			report.ByVersion[item.RuleVersion]++
		}
		switch item.Status {
		case store.StatusAutoPass:
			report.Passed++
		case store.StatusAutoReject:
			report.Rejected++
		case store.StatusHumanReview:
			report.ToHuman++
		}
	}
	return report
}

// RuleReport renders each rule with its judged-item count.
func RuleReport(state *store.State) []map[string]any {
	out := make([]map[string]any, 0)
	for _, rule := range SortedRules(state) {
		out = append(out, map[string]any{
			"name":      rule.Name,
			"version":   rule.Version,
			"threshold": rule.Threshold,
			"effective": rule.Effective,
			"items":     len(state.ItemsByRuleVersion(rule.Version)),
		})
	}
	return out
}
