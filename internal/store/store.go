package store

import (
	"path/filepath"
	"sort"
	"sync"
)

// State is the central in-memory + file-backed registry.
type State struct {
	mu          sync.RWMutex
	root        string
	items       map[string]*Item
	rules       map[string]*Rule
	tasks       map[string]*QueueTask
	escalations map[string]*EscalationRecord
	blacklist   map[string]*BlacklistEntry
	blackState  *BlacklistState
	metrics     *ReviewMetrics
	audit       []AuditEntry
}

// NewState creates a State rooted at dir.
func NewState(dir string) *State {
	return &State{
		root:        dir,
		items:       make(map[string]*Item),
		rules:       make(map[string]*Rule),
		tasks:       make(map[string]*QueueTask),
		escalations: make(map[string]*EscalationRecord),
		blacklist:   make(map[string]*BlacklistEntry),
		blackState:  &BlacklistState{},
		metrics:     &ReviewMetrics{},
	}
}

func (s *State) PutItem(item *Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[item.ID] = item
	return SaveJSON(s.itemPath(item.ID), item)
}

func (s *State) Item(id string) (*Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}

func (s *State) ListItems() []*Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Item, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *State) PutRule(rule *Rule) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules[rule.ID] = rule
}

func (s *State) Rules() []*Rule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Rule, 0, len(s.rules))
	for _, rule := range s.rules {
		out = append(out, rule)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *State) PutTask(task *QueueTask) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.ItemID] = task
}

// DeleteTask removes a task from the queue. It is used to retire the orphaned
// task of an item that reached a terminal review state, so a later recycle
// sweep cannot find it and revive the item.
func (s *State) DeleteTask(itemID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tasks, itemID)
}

func (s *State) Task(itemID string) (*QueueTask, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[itemID]
	return task, ok
}

func (s *State) Tasks() []*QueueTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*QueueTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		out = append(out, task)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Priority > out[j].Priority })
	return out
}

func (s *State) PutEscalation(record *EscalationRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.escalations[record.ItemID] = record
}

func (s *State) Escalation(itemID string) (*EscalationRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.escalations[itemID]
	return record, ok
}

func (s *State) PutBlacklist(entry *BlacklistEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blacklist[entry.Publisher] = entry
}

// RemoveBlacklist deletes a publisher from the blacklist.
func (s *State) RemoveBlacklist(publisher string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.blacklist, publisher)
}

func (s *State) Blacklisted(publisher string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.blacklist[publisher]
	return ok
}

func (s *State) Blacklist() []*BlacklistEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*BlacklistEntry, 0, len(s.blacklist))
	for _, entry := range s.blacklist {
		out = append(out, entry)
	}
	return out
}

func (s *State) SetBlackState(state *BlacklistState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blackState = state
	return SaveJSON(filepath.Join(s.root, "blacklist-state.json"), state)
}

func (s *State) BlackState() *BlacklistState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := *s.blackState
	return &cp
}

func (s *State) Metrics() *ReviewMetrics {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := *s.metrics
	return &cp
}

func (s *State) SetMetrics(metrics *ReviewMetrics) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.metrics = metrics
}

func (s *State) AppendAudit(entry AuditEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append(s.audit, entry)
}

// ReplaceAudit swaps the full audit trail (used by trimming).
func (s *State) ReplaceAudit(entries []AuditEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append([]AuditEntry(nil), entries...)
}

func (s *State) Audit() []AuditEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]AuditEntry, len(s.audit))
	copy(out, s.audit)
	return out
}

// Save persists the registry to disk.
func (s *State) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	payload := map[string]any{
		"items":       s.items,
		"rules":       s.rules,
		"tasks":       s.tasks,
		"escalations": s.escalations,
		"blacklist":   s.blacklist,
		"metrics":     s.metrics,
	}
	return SaveJSON(filepath.Join(s.root, "state.json"), payload)
}

func (s *State) itemPath(id string) string {
	return filepath.Join(s.root, "items", id+".json")
}

// Load restores previously saved state.
func (s *State) Load() error {
	payload := struct {
		Items       map[string]*Item             `json:"items"`
		Rules       map[string]*Rule             `json:"rules"`
		Tasks       map[string]*QueueTask        `json:"tasks"`
		Escalations map[string]*EscalationRecord `json:"escalations"`
		Blacklist   map[string]*BlacklistEntry   `json:"blacklist"`
		Metrics     *ReviewMetrics               `json:"metrics"`
	}{}
	if err := LoadJSON(filepath.Join(s.root, "state.json"), &payload); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, item := range payload.Items {
		s.items[id] = item
	}
	for id, rule := range payload.Rules {
		s.rules[id] = rule
	}
	for id, task := range payload.Tasks {
		s.tasks[id] = task
	}
	for id, record := range payload.Escalations {
		s.escalations[id] = record
	}
	for id, entry := range payload.Blacklist {
		s.blacklist[id] = entry
	}
	if payload.Metrics != nil {
		s.metrics = payload.Metrics
	}
	var blackState BlacklistState
	if err := LoadJSON(filepath.Join(s.root, "blacklist-state.json"), &blackState); err != nil {
		return err
	}
	s.blackState = &blackState
	return nil
}
