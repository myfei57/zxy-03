// Package auto evaluates items against the currently effective review
// rules.
package auto

import (
	"sort"

	"contentmod/internal/store"
)

// CurrentVersion returns the highest effective rule version.
func CurrentVersion(state *store.State) int64 {
	var version int64
	for _, rule := range state.Rules() {
		if rule.Effective && rule.Version > version {
			version = rule.Version
		}
	}
	return version
}

// EffectiveRule returns the currently effective rule, if any.
func EffectiveRule(state *store.State) (store.Rule, bool) {
	version := CurrentVersion(state)
	for _, rule := range state.Rules() {
		if rule.Effective && rule.Version == version {
			return *rule, true
		}
	}
	return store.Rule{}, false
}

// PublishRule publishes a new rule version and retires the old one.
func PublishRule(state *store.State, name string, threshold float64) store.Rule {
	version := CurrentVersion(state) + 1
	for _, rule := range state.Rules() {
		rule.Effective = false
		state.PutRule(rule)
	}
	rule := &store.Rule{ID: name, Name: name, Threshold: threshold, Version: version, Effective: true}
	state.PutRule(rule)
	return *rule
}

// SortedRules returns rules newest first.
func SortedRules(state *store.State) []store.Rule {
	rules := make([]store.Rule, 0)
	for _, rule := range state.Rules() {
		rules = append(rules, *rule)
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].Version > rules[j].Version })
	return rules
}

// ActiveRulesCount returns how many rules are currently effective.
func ActiveRulesCount(state *store.State) int {
	count := 0
	for _, rule := range state.Rules() {
		if rule.Effective {
			count++
		}
	}
	return count
}

// ThresholdForVersion returns the threshold of a rule version.
func ThresholdForVersion(state *store.State, version int64) (float64, bool) {
	for _, rule := range state.Rules() {
		if rule.Version == version {
			return rule.Threshold, true
		}
	}
	return 0, false
}
