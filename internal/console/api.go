package console

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"contentmod/internal/assignment"
	"contentmod/internal/audit"
	"contentmod/internal/auto"
	"contentmod/internal/blacklist"
	"contentmod/internal/intake"
	"contentmod/internal/queue"
	"contentmod/internal/store"
	"contentmod/internal/verdict"
)

// API is the HTTP surface of the service.
type API struct {
	state *store.State
}

// NewAPI wires the console API.
func NewAPI(state *store.State) *API {
	return &API{state: state}
}

// Router builds the full HTTP route tree.
func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Get("/healthz/detail", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{
			"items":  ItemCount(a.state),
			"tasks":  a.state.TaskCount(),
			"rules":  a.state.RuleCount(),
			"audit":  a.state.AuditCount(),
			"status": "ok",
		})
	})
	r.Get("/api/items", a.listItems)
	r.Get("/api/items/counts", a.itemCounts)
	r.Get("/api/items/{id}", a.itemDetail)
	r.Get("/api/reviews", a.listReviews)
	r.Get("/api/reviews/overdue", a.reviewsOverdue)
	r.Get("/api/reviews/{id}/enqueue", a.enqueueReview)
	r.Post("/api/reviews/requeue", a.requeue)
	r.Get("/api/blacklist", a.getBlacklist)
	r.Get("/api/blacklist/{publisher}", a.blacklistDetail)
	r.Delete("/api/blacklist/{publisher}", a.blacklistRemove)
	r.Get("/api/sla", a.getSla)
	r.Get("/api/sla/records", a.slaRecordsAll)
	r.Get("/api/metrics", a.metrics)
	r.Get("/api/audit", a.listAudit)
	r.Post("/api/audit/trim", a.trimAudit)
	r.Get("/api/rules", a.listRules)
	r.Get("/api/rules/{id}/items", a.ruleItems)
	r.Get("/api/rules/{id}", a.ruleDetail)
	r.Get("/api/verdict-stats", a.verdictStats)
	r.Get("/api/overview", a.overview)
	r.Post("/api/items", a.ingest)
	r.Post("/api/items/{id}/auto", a.autoReview)
	r.Post("/api/items/{id}/assign", a.assign)
	r.Post("/api/items/{id}/escalate", a.escalate)
	r.Post("/api/items/{id}/finalize", a.finalize)
	r.Post("/api/items/{id}/appeal", a.appeal)
	r.Post("/api/rules", a.publishRule)
	r.Post("/api/blacklist", a.addBlacklist)
	r.Post("/api/blacklist/sync", a.syncBlacklist)
	r.Post("/api/sla/tick", a.slaTick)
	r.Get("/", a.index)
	r.Get("/console/items", a.itemsPage)
	r.Get("/console/reviews", a.reviewsPage)
	r.Get("/console/blacklist", a.blacklistPage)
	r.Get("/console/sla", a.slaPage)
	return r
}

func (a *API) listItems(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	publisher := r.URL.Query().Get("publisher")
	ruleVersion := r.URL.Query().Get("rule_version")
	kind := r.URL.Query().Get("kind")
	hours := r.URL.Query().Get("hours")
	var out []*store.Item
	if status != "" {
		out = a.state.ItemsByStatus(status)
	} else if publisher != "" {
		out = a.state.ItemsByPublisher(publisher)
	} else if ruleVersion != "" {
		out = a.state.ItemsByRuleVersion(parseInt(ruleVersion))
	} else if kind != "" {
		out = a.state.ItemsByKind(kind)
	} else if hours != "" {
		out = a.state.ItemsSince(int(parseInt(hours)))
	} else {
		out = a.state.ListItems()
	}
	writeJSON(w, out)
}

func (a *API) listReviews(w http.ResponseWriter, r *http.Request) {
	minPriority := r.URL.Query().Get("min_priority")
	tasks := a.state.Tasks()
	if minPriority != "" {
		tasks = a.state.TasksByPriority(int(parseInt(minPriority)))
	}
	writeJSON(w, map[string]any{
		"tasks": tasks,
		"stats": queue.Stats(a.state),
		"total": a.state.TaskCount(),
	})
}

func (a *API) itemDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item, ok := a.state.Item(id)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	response := map[string]any{
		"item":        item,
		"finalReason": verdict.FinalReason(a.state, id),
	}
	if status, reason, finalAt, ok := verdict.OriginalVerdict(a.state, id); ok {
		response["originalVerdict"] = map[string]string{
			"status":   status,
			"reason":   reason,
			"final_at": finalAt,
		}
	}
	if task, ok := a.state.TaskForItem(id); ok {
		response["task"] = task
	}
	writeJSON(w, response)
}

func (a *API) itemCounts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, a.state.StatusCounts())
}

func (a *API) reviewsOverdue(w http.ResponseWriter, r *http.Request) {
	slaSeconds, _ := strconv.ParseInt(r.URL.Query().Get("sla"), 10, 64)
	if slaSeconds <= 0 {
		slaSeconds = 3600
	}
	writeJSON(w, assignment.OverdueTasks(a.state, slaSeconds))
}

func (a *API) enqueueReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	queue.Enqueue(a.state, id, queue.BasePriority)
	writeJSON(w, map[string]string{"item_id": id, "status": "enqueued"})
}

func (a *API) requeue(w http.ResponseWriter, _ *http.Request) {
	count := queue.Recover(a.state)
	writeJSON(w, map[string]int{"recovered": count})
}

func (a *API) getBlacklist(w http.ResponseWriter, r *http.Request) {
	reason := r.URL.Query().Get("reason")
	prefix := r.URL.Query().Get("prefix")
	view := blacklist.List(a.state)
	if reason != "" {
		view.Entries = a.state.BlacklistByReason(reason)
	} else if prefix != "" {
		view.Entries = a.state.BlacklistByPublisherPrefix(prefix)
	}
	writeJSON(w, map[string]any{
		"view":  view,
		"stats": blacklist.BuildStats(a.state),
	})
}

func (a *API) blacklistDetail(w http.ResponseWriter, r *http.Request) {
	publisher := chi.URLParam(r, "publisher")
	if !a.state.Blacklisted(publisher) {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "publisher not blacklisted"})
		return
	}
	writeJSON(w, map[string]any{
		"publisher": publisher,
		"items":     a.state.ItemsByPublisher(publisher),
	})
}

func (a *API) blacklistRemove(w http.ResponseWriter, r *http.Request) {
	publisher := chi.URLParam(r, "publisher")
	a.state.RemoveBlacklist(publisher)
	writeJSON(w, map[string]string{"publisher": publisher, "status": "removed"})
}

func (a *API) getSla(w http.ResponseWriter, r *http.Request) {
	slaSeconds, _ := strconv.ParseInt(r.URL.Query().Get("sla"), 10, 64)
	if slaSeconds <= 0 {
		slaSeconds = 3600
	}
	writeJSON(w, map[string]any{
		"tasks":   a.state.EscalatedTasks(),
		"records": slaRecords(a.state),
		"summary": assignment.BuildSummary(a.state, slaSeconds),
	})
}

func (a *API) slaRecordsAll(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, slaRecords(a.state))
}

func (a *API) metrics(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"items":        ItemCount(a.state),
		"pending":      PendingCount(a.state),
		"approved":     ApprovedCount(a.state),
		"rejected":     RejectedCount(a.state),
		"escalated":    EscalatedCount(a.state),
		"blacklist":    BlacklistCount(a.state),
		"review":       a.state.Metrics(),
		"ruleVersion":  auto.CurrentVersion(a.state),
		"rules":        a.state.RuleCount(),
		"activeRules":  auto.ActiveRulesCount(a.state),
		"tasks":        a.state.TaskCount(),
		"pendingTasks": a.state.PendingTaskCount(),
		"terminal":     a.state.TerminalCount(),
	})
}

func (a *API) listAudit(w http.ResponseWriter, r *http.Request) {
	event := r.URL.Query().Get("event")
	n := r.URL.Query().Get("n")
	entries := a.state.Audit()
	if event != "" {
		entries = a.state.AuditByEvent(event)
	}
	if n != "" {
		entries = audit.LastN(a.state, int(parseInt(n)))
	}
	writeJSON(w, map[string]any{
		"summary": audit.Summary(a.state),
		"entries": entries,
		"count":   a.state.AuditCount(),
	})
}

func (a *API) listRules(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"rules":       auto.SortedRules(a.state),
		"report":      auto.BuildReport(a.state),
		"rule_report": auto.RuleReport(a.state),
	})
}

func (a *API) ruleDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rule, ok := a.state.RuleByID(id)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "rule not found"})
		return
	}
	writeJSON(w, map[string]any{
		"rule":  rule,
		"items": len(a.state.ItemsByRuleVersion(rule.Version)),
	})
}

func (a *API) ruleItems(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rule, ok := a.state.RuleByID(id)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "rule not found"})
		return
	}
	threshold, _ := auto.ThresholdForVersion(a.state, rule.Version)
	writeJSON(w, map[string]any{
		"rule":      rule,
		"threshold": threshold,
		"items":     a.state.ItemsByRuleVersion(rule.Version),
	})
}

func (a *API) verdictStats(w http.ResponseWriter, r *http.Request) {
	reason := r.URL.Query().Get("reason")
	kind := r.URL.Query().Get("kind")
	stats := verdict.BuildStats(a.state)
	if reason != "" {
		writeJSON(w, map[string]any{
			"stats": stats,
			"items": verdict.RejectedByReason(a.state, reason),
		})
		return
	}
	if kind != "" {
		writeJSON(w, map[string]any{
			"stats": stats,
			"items": verdict.FinalizedByKind(a.state, kind),
		})
		return
	}
	writeJSON(w, stats)
}

func (a *API) overview(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"items":     ItemCount(a.state),
		"pending":   PendingCount(a.state),
		"approved":  ApprovedCount(a.state),
		"rejected":  RejectedCount(a.state),
		"appealed":  AppealedCount(a.state),
		"escalated": EscalatedCount(a.state),
		"blacklist": BlacklistCount(a.state),
		"auto":      auto.BuildReport(a.state),
		"verdict":   verdict.BuildStats(a.state),
		"sla":       assignment.BuildSummary(a.state, 3600),
		"black":     blacklist.BuildStats(a.state),
		"rules":     a.state.RuleCount(),
		"tasks":     a.state.TaskCount(),
		"terminal":  a.state.TerminalCount(),
	})
}

func (a *API) trimAudit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Max int `json:"max"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Max <= 0 {
		body.Max = 1000
	}
	writeJSON(w, map[string]int{"removed": audit.Trim(a.state, body.Max)})
}

func (a *API) ingest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Publisher string `json:"publisher"`
		Kind      string `json:"kind"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	item, err := intake.Ingest(a.state, body.Publisher, body.Kind)
	if err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, item)
}

func (a *API) autoReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item, ok := a.state.Item(id)
	if !ok {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	var body struct {
		Score float64 `json:"score"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	passed, version, err := auto.Evaluate(a.state, item, body.Score)
	if err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	_ = a.state.PutItem(item)
	writeJSON(w, map[string]any{"item_id": id, "passed": passed, "rule_version": version, "status": item.Status})
}

func (a *API) assign(w http.ResponseWriter, _ *http.Request) {
	task, ok := assignment.Assign(a.state)
	if !ok {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": "no pending task"})
		return
	}
	writeJSON(w, task)
}

func (a *API) escalate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := assignment.Escalate(a.state, id); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"item_id": id, "status": "escalated"})
}

func (a *API) finalize(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Approve bool   `json:"approve"`
		Reason  string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := verdict.Final(a.state, id, body.Approve, body.Reason); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"item_id": id, "status": "finalized"})
}

func (a *API) appeal(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Approve bool   `json:"approve"`
		Reason  string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := verdict.Appeal(a.state, id, body.Approve, body.Reason); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"item_id": id, "status": "appealed"})
}

func (a *API) publishRule(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name      string  `json:"name"`
		Threshold float64 `json:"threshold"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	rule := auto.PublishRule(a.state, body.Name, body.Threshold)
	writeJSON(w, rule)
}

func (a *API) addBlacklist(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Publisher string `json:"publisher"`
		Reason    string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	blacklist.Add(a.state, body.Publisher, body.Reason)
	writeJSON(w, map[string]string{"publisher": body.Publisher, "status": "added"})
}

func (a *API) syncBlacklist(w http.ResponseWriter, _ *http.Request) {
	regions := []blacklist.Region{{ID: "cn-east"}, {ID: "cn-south"}, {ID: "global"}}
	if err := blacklist.SyncAll(a.state, regions); err != nil {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, blacklist.List(a.state))
}

func (a *API) slaTick(w http.ResponseWriter, r *http.Request) {
	slaSeconds, _ := strconv.ParseInt(r.URL.Query().Get("sla"), 10, 64)
	if slaSeconds <= 0 {
		slaSeconds = 3600
	}
	count := assignment.TimerTick(a.state, time.Now(), slaSeconds)
	writeJSON(w, map[string]int{"escalated": count})
}

func slaRecords(state *store.State) []map[string]any {
	out := make([]map[string]any, 0)
	for _, task := range state.EscalatedTasks() {
		count := 0
		if record, ok := state.Escalation(task.ItemID); ok {
			count = record.Count
		}
		out = append(out, map[string]any{
			"item_id": task.ItemID,
			"count":   count,
		})
	}
	return out
}

func writeJSON(w http.ResponseWriter, value any) {
	writeJSONStatus(w, http.StatusOK, value)
}

func writeJSONStatus(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func parseInt(value string) int64 {
	var out int64
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			break
		}
		out = out*10 + int64(ch-'0')
	}
	return out
}
