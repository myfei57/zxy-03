package console

import (
	"fmt"
	"net/http"
)

const pageShell = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>%s</title>
<style>
body{font-family:system-ui,sans-serif;margin:2rem;background:#f4f6f8;color:#1f2937}
h1{font-size:1.25rem} table{border-collapse:collapse;background:#fff;width:100%%}
th,td{border:1px solid #dde3ea;padding:.4rem .6rem;text-align:left;font-size:.9rem}
th{background:#e8edf3} .badge{display:inline-block;padding:.1rem .5rem;border-radius:999px;font-size:.75rem}
.ok{background:#d9f6dd;color:#0a7a2f}.bad{background:#fde2e2;color:#b00020}.mid{background:#e8ecf1;color:#555}
</style></head><body>
<nav><a href="/">总览</a> · <a href="/console/items">内容</a> · <a href="/console/reviews">审核</a> · <a href="/console/blacklist">封禁</a> · <a href="/console/sla">SLA</a></nav>
<h1>%s</h1><div id="app">加载中…</div>
<script>%s</script></body></html>`

const commonJS = `
async function getJSON(u){const r=await fetch(u);return r.json()}
function esc(v){return String(v).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]))}
function table(rows,cols){return '<table><tr>'+cols.map(c=>'<th>'+c+'</th>').join('')+'</tr>'+rows.map(r=>'<tr>'+r.map(c=>'<td>'+c+'</td>').join('')+'</tr>').join('')+'</table>'}
function badge(s){const m={'approved':'ok','auto_pass':'ok','rejected':'bad','auto_reject':'bad','final':'ok'};return '<span class="badge '+(m[s]||'mid')+'">'+esc(s)+'</span>'}
`

func (a *API) index(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
Promise.all([getJSON('/api/overview'),getJSON('/api/audit')]).then(([o,a])=>{
  document.getElementById('app').innerHTML='<p>内容 '+o.items+' 条，待审 '+o.pending+'，通过 '+o.approved+'，拒绝 '+o.rejected+'，升级 '+o.escalated+'。</p>'+
    '<p>规则 '+o.rules+' 版（生效 '+o.activeRules+'），队列任务 '+o.tasks+'，终审 '+o.terminal+'，封禁 '+o.blacklist+'。</p>'+
    '<p>机审：通过 '+o.auto.passed+'，拒绝 '+o.auto.rejected+'，转人审 '+o.auto.to_human+'；终审按原因：'+Object.keys(o.verdict.by_reason).map(k=>k+'='+o.verdict.by_reason[k]).join('，')+'。</p>'+
    '<p>审计事件：'+Object.keys(a.summary).map(k=>k+'='+a.summary[k]).join('，')+'</p>';
})`
	servePage(w, "ContentMod 总览", "ContentMod 总览", script)
}

func (a *API) itemsPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/items').then(items=>{
  const counts={}; items.forEach(x=>{counts[x.status]=(counts[x.status]||0)+1});
  document.getElementById('app').innerHTML='<p>按状态：'+Object.keys(counts).map(k=>k+'='+counts[k]).join('，')+'；支持 ?status= & ?publisher= & ?kind= & ?rule_version= & ?hours= 过滤。</p>'+
    table(items.map(x=>[esc(x.id.slice(0,8)),esc(x.publisher),esc(x.kind),badge(x.status),x.rule_version,esc(x.reason||''),esc(x.final_at||'')]),['内容','发布者','类型','状态','规则版本','原因','终审时间']);
})`
	servePage(w, "内容", "内容列表", script)
}

func (a *API) reviewsPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/reviews').then(r=>{
  document.getElementById('app').innerHTML='<p>队列：'+Object.keys(r.stats).map(k=>k+'='+r.stats[k]).join('，')+'；共 '+r.total+' 个任务。</p>'+
    table(r.tasks.map(x=>[esc(x.item_id.slice(0,8)),x.priority,x.escalated?'是':'否',badge(x.state)]),['内容','优先级','已升级','状态']);
})`
	servePage(w, "审核", "人审队列", script)
}

func (a *API) blacklistPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/blacklist').then(b=>{
  const v=b.view;
  document.getElementById('app').innerHTML='<p>版本 '+v.version+'，条目 '+v.entries.length+'；原因分布：'+Object.keys(b.stats.by_reason).map(k=>k+'='+b.stats.by_reason[k]).join('，')+'</p>'+
    table(v.entries.map(x=>[esc(x.publisher),esc(x.reason),esc(x.added_at)]),['发布者','原因','时间']);
})`
	servePage(w, "封禁", "封禁名单", script)
}

func (a *API) slaPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/sla').then(s=>{
  document.getElementById('app').innerHTML='<p>任务 '+s.summary.total_tasks+'，升级 '+s.summary.escalated+'，待审 '+s.summary.pending+'，最长等待 '+s.summary.max_wait_seconds+' 秒，超时未升级 '+s.summary.overdue+'。</p>'+
    table(s.tasks.map(x=>[esc(x.item_id.slice(0,8)),x.priority,esc(x.escalated_at||'')]),['内容','优先级','升级时间']);
})`
	servePage(w, "SLA", "SLA 升级", script)
}

func servePage(w http.ResponseWriter, title, heading, script string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(fmt.Sprintf(pageShell, title, heading, script)))
}
