// Package store owns the durable and in-memory state of the ContentMod
// moderation platform: items, rules, queue tasks, escalation records,
// blacklist state, review metrics and audit entries.
package store

// Item review lifecycle states.
const (
	StatusPending     = "pending"
	StatusIngested    = "ingested"
	StatusAutoPass    = "auto_pass"
	StatusAutoReject  = "auto_reject"
	StatusHumanReview = "human_review"
	StatusApproved    = "approved"
	StatusRejected    = "rejected"
	StatusAppealed    = "appealed"
	StatusFinal       = "final"
)

// IsTerminal reports whether a review status is terminal: once an item
// reaches it, the review is over and the item must not be re-queued or
// re-opened (except through the dedicated appeal path). The queue, recovery
// and verdict layers all consult this single definition so a terminal item
// can never be revived by an enqueue or a recycle sweep.
func IsTerminal(status string) bool {
	switch status {
	case StatusApproved, StatusRejected, StatusFinal:
		return true
	}
	return false
}

// Item is one UGC content unit under review.
type Item struct {
	ID          string `json:"id"`
	Publisher   string `json:"publisher"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
	RuleVersion int64  `json:"rule_version"`
	CreatedAt   string `json:"created_at"`
	FinalAt     string `json:"final_at,omitempty"`
}

// Rule is one automatic review rule with an effective version.
type Rule struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Threshold float64 `json:"threshold"`
	Version   int64   `json:"version"`
	Effective bool    `json:"effective"`
}

// QueueTask is one human review task.
type QueueTask struct {
	ItemID      string `json:"item_id"`
	Priority    int    `json:"priority"`
	Escalated   bool   `json:"escalated"`
	EscalatedAt string `json:"escalated_at,omitempty"`
	State       string `json:"state"`
}

// EscalationRecord tracks past escalations for restart recovery.
type EscalationRecord struct {
	ItemID      string `json:"item_id"`
	Escalated   bool   `json:"escalated"`
	EscalatedAt string `json:"escalated_at"`
	Count       int    `json:"count"`
}

// BlacklistEntry is one blocked publisher.
type BlacklistEntry struct {
	Publisher string `json:"publisher"`
	Reason    string `json:"reason"`
	AddedAt   string `json:"added_at"`
}

// BlacklistState tracks the synchronized blacklist version.
type BlacklistState struct {
	Version    int64 `json:"version"`
	EntryCount int   `json:"entry_count"`
}

// ReviewMetrics counts terminal review outcomes.
type ReviewMetrics struct {
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
	Pending  int `json:"pending"`
}

// AuditEntry is one sanitized audit record.
type AuditEntry struct {
	ID     string `json:"id"`
	Event  string `json:"event"`
	Detail string `json:"detail"`
	At     string `json:"at"`
}
