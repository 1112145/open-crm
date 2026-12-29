package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const scope = ` from records r join members m on m.w=r.w and m.id=r.owner
 where r.w=$1 and ($2='admin' or ($2='manager' and m.team=$3) or r.owner=$4) `
const columns = `select r.id,r.kind,r.owner,r.archived,r.version,r.updated,r.body,r.merged`

func (a *app) visible(extra string, args ...any) []M {
	return a.all(columns+scope+extra, append([]any{a.w, a.role, a.team, a.person}, args...)...)
}
func (a *app) get(id string) M {
	r := a.one(columns+scope+" and r.id=$5", a.w, a.role, a.team, a.person, id)
	if r == nil {
		panic(problem{404, "Record unavailable."})
	}
	return r
}
func cleanLinks(rows []M, ids map[string]bool) {
	for _, r := range rows {
		b := r.m("body")
		links := b.m("links")
		for k := range links {
			if !ids[k] {
				delete(links, k)
			}
		}
		if !ids[b.s("primary")] {
			delete(b, "primary")
		}
		if !ids[r.s("merged")] {
			delete(r, "merged")
		}
	}
}
func (a *app) state(me M, in M) snapshot {
	set := a.records(me.s("data_stamp"))
	ids := set.ids
	if in.s("stamp") != "" && in.s("stamp") == me.s("data_stamp") && in.s("user") == me.s("id") {
		set.rows = "null"
	}
	members := a.all(`select id,name,role,team,email,active,password='' and identity is null pending from members where w=$1 and ($2='admin' or team=$3 or id=$4) order by name`, a.w, a.role, a.team, a.person)
	views := a.all(`select id,person,shared,spec from views where w=$1 and (person=$2 or shared and person in(select id from members where w=$1 and team=$3))`, a.w, a.person, a.team)
	notifications := a.all(`select i.id,i.task,i.at from inbox i join records r on r.id=i.task and r.w=i.w where i.w=$1 and i.person=$2 and r.owner=i.person and not r.archived and r.body->>'status'='Open' order by at desc`, a.w, a.person)
	jobs := a.all(`select id,status,progress,result,created from jobs where w=$1 and person=$2 and kind='import' order by created desc limit 10`, a.w, a.person)
	pairs := []string{}
	for _, d := range a.all("select pair from dismissed where w=$1", a.w) {
		s := strings.Split(d.s("pair"), ":")
		if len(s) == 2 && ids[s[0]] && ids[s[1]] {
			pairs = append(pairs, d.s("pair"))
		}
	}
	return snapshot{M{"me": me, "members": members, "views": views, "jobs": jobs, "dismissed": pairs, "notifications": notifications}, set.rows}
}
func (a *app) search(in M) []M {
	query := " and not r.archived"
	args := []any{}
	if kind := in.s("kind"); kind != "" {
		query += " and r.kind=$5"
		args = append(args, kind)
	}
	if q := in.s("q"); q != "" {
		query += fmt.Sprintf(` and lower(coalesce(r.body->>'name','') || ' ' || coalesce(r.body->>'email','') || ' ' ||
 coalesce(r.body->>'digits','') || ' ' || coalesce(r.body->>'domain','')) like lower($%d)`, 5+len(args))
		args = append(args, "%"+q+"%")
	}
	query += fmt.Sprintf(" order by r.updated desc,r.id limit 50 offset $%d", 5+len(args))
	rows := a.visible(query, append(args, max(0, in.n("offset")))...)
	for _, r := range rows {
		delete(r.m("body"), "links")
		delete(r.m("body"), "primary")
	}
	return rows
}
func (a *app) history(action string, in M) []M {
	if action == "history" {
		a.get(in.s("id"))
		return a.all(`select id,action,actor,at,detail from events where w=$1 and subject=$2 order by id desc limit 200`, a.w, in.s("id"))
	}
	a.admin()
	return a.all(`select id,subject,actor,at,action,detail-'previous' as detail from events where w=$1 and ($2='' or subject=$2) and ($3='' or actor=$3) and ($4='' or at>=nullif($4,'')::timestamptz) and ($5='' or at<nullif($5,'')::timestamptz) order by id desc limit 200 offset $6`, a.w, in.s("id"), in.s("actor"), in.s("from"), in.s("until"), max(0, in.n("offset")))
}
func (a *app) assignee(id string) {
	require(a.one(`select id from members where w=$1 and id=$2 and active and ($3='admin' or ($3='manager' and team=$4) or id=$5)`, a.w, id, a.role, a.team, a.person) != nil, "Choose an active owner in your scope.")
}
func contains(list, s string) bool {
	for _, v := range strings.Split(list, ",") {
		if s == v {
			return true
		}
	}
	return false
}
func match(xs []any, id string) M {
	for _, x := range xs {
		if obj(x).s("id") == id {
			return obj(x)
		}
	}
	return nil
}
func (a *app) stage(b M) M {
	return match(match(a.cfg.a("pipelines"), b.s("pipeline")).a("stages"), b.s("stage"))
}
func instant(s string) time.Time {
	v, e := time.Parse(time.RFC3339, s)
	require(e == nil, "Enter a valid date and time.")
	return v
}
func day(s string) { _, e := time.Parse("2006-01-02", s); require(e == nil, "Enter a valid date.") }
func (a *app) properties(kind string, b, old M) {
	vals := b.m("custom")
	if vals == nil {
		vals = M{}
	}
	prev := old.m("custom")
	for key, v := range vals {
		field := match(a.cfg.a("fields"), key)
		require(field != nil && field.s("kind") == kind, "Unknown property.")
		if field.b("archived") {
			continue
		}
		_, ok := v.(string)
		require(ok, "Invalid property value.")
		s := vals.s(key)
		if s == "" {
			continue
		}
		switch field.s("type") {
		case "number":
			_, e := strconv.ParseFloat(s, 64)
			require(e == nil && number.MatchString(s), "Enter a number for "+field.s("name"))
		case "date":
			day(s)
		case "boolean":
			require(s == "true" || s == "false", "Choose true or false.")
		case "select":
			require(contains(field.s("options"), s) || s == prev.s(key), "Invalid option for "+field.s("name"))
		}
	}
	for _, f := range a.cfg.a("fields") {
		field := obj(f)
		if field.b("archived") && field.s("kind") == kind {
			k := field.s("id")
			delete(vals, k)
			if prev[k] != nil {
				vals[k] = prev[k]
			}
		}
	}
	b["custom"] = vals
}

var nonDigit = regexp.MustCompile(`[^0-9]`)
var number = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

func (a *app) normalize(kind string, b, old M) {
	b["name"] = b.s("name")
	require(b.s("name") != "" && len(b.s("name")) <= 300, "Enter a name or subject up to 300 characters.")
	require(len(encode(b)) < 128000, "Record too large.")
	a.properties(kind, b, old)
	if b.s("external") != "" {
		b["external"] = b.s("external")
	}
	switch kind {
	case "contact":
		if b.s("email") != "" {
			b["email"] = email(b.s("email"))
		}
		digits := nonDigit.ReplaceAllString(b.s("phone"), "")
		require(digits == "" || len(digits) >= 6, "Enter a valid phone number.")
		require(b.s("email") != "" || digits != "", "Add an email address or phone number.")
		b["digits"] = digits
		if b.s("lifecycle") == "" {
			b["lifecycle"] = "Lead"
		}
		require(contains("Lead,Qualified,Opportunity,Customer,Other", b.s("lifecycle")), "Invalid lifecycle stage.")
	case "company":
		domain := strings.ToLower(strings.TrimSpace(b.s("domain")))
		domain = strings.TrimPrefix(strings.TrimPrefix(domain, "https://"), "http://")
		domain = strings.TrimPrefix(strings.Split(domain, "/")[0], "www.")
		require(!strings.ContainsAny(domain, " @"), "Enter a domain without spaces.")
		b["domain"] = domain
	case "deal":
		s := a.stage(b)
		require(s != nil, "Choose a stage in this pipeline.")
		amount, ok := b["amount"].(float64)
		require(ok && amount >= 0 && amount <= 1e13 && float64(int64(amount)) == amount, "Use a non-negative amount in whole minor units.")
		b["currency"] = a.cfg.s("currency")
		if b.s("close") != "" {
			day(b.s("close"))
		}
		if s.s("status") == "lost" {
			require(b.s("reason") != "", "Enter a loss reason.")
		}
		for _, k := range s.a("required") {
			key, _ := k.(string)
			require(b.s(key) != "" || b.m("custom").s(key) != "", "Required for this stage: "+key)
		}
		if s.s("status") == "open" {
			delete(b, "closed")
		} else if old.s("stage") == b.s("stage") && old.s("closed") != "" {
			b["closed"] = old.s("closed")
		} else {
			b["closed"] = time.Now().UTC().Format(time.RFC3339)
		}
	case "activity":
		require(contains("Call,Meeting,Note", b.s("type")), "Select an activity type.")
		instant(b.s("at"))
	case "task":
		require(contains("Open,Done,Cancelled", b.s("status")) && contains("Normal,High,Low", b.s("priority")), "Select task status and priority.")
		instant(b.s("due"))
		require(b.n("remind") >= -1 && b.n("remind") <= 10080, "Invalid reminder.")
	default:
		require(false, "Unknown record type.")
	}
}
func (a *app) links(kind string, b, prev M) {
	links := b.m("links")
	if links == nil {
		links = M{}
	}
	for id, label := range links {
		target := a.get(id)
		allowed := map[string]string{"contact": "company", "deal": "contact,company", "task": "contact,company,deal", "activity": "contact,company,deal"}[kind]
		require(contains(allowed, target.s("kind")) && !target.b("archived"), "Invalid linked record.")
		_, ok := label.(string)
		require(ok, "Invalid relationship label.")
	}
	if b.s("primary") != "" {
		require(kind == "contact" && links[b.s("primary")] != nil, "Choose a linked primary company.")
	}
	// A partial update must not delete associations that the editor cannot see.
	for id, label := range prev.m("links") {
		if links[id] != nil {
			continue
		}
		if a.one("select r.id"+scope+" and r.id=$5 and not r.archived", a.w, a.role, a.team, a.person, id) == nil {
			links[id] = label
			if prev.s("primary") == id && b.s("primary") == "" {
				b["primary"] = id
			}
		}
	}
	b["links"] = links
}
func (a *app) save(in M) M {
	kind, id, owner, b := in.s("kind"), in.s("id"), in.s("owner"), in.m("body")
	if owner == "" {
		owner = a.person
	}
	old := M{}
	previous := M{}
	fresh := id == ""
	action := "Created"
	if !fresh {
		old = a.get(id)
		previous = old.m("body")
		conflict(old.n("version") == in.n("version") && old.s("merged") == "")
		require(old.s("kind") == kind, "Record type cannot change.")
		action = "Updated"
		if old.b("archived") != in.b("archived") {
			action = "Archived"
			if old.b("archived") {
				action = "Restored"
			}
			b = previous
			owner = old.s("owner")
		} else {
			require(!old.b("archived"), "Restore this record to edit it.")
		}
	} else {
		id = uid()
	}
	if fresh || old.s("owner") != owner {
		a.assignee(owner)
	}
	require(b != nil, "Missing fields.")
	if action == "Created" || action == "Updated" {
		a.normalize(kind, b, previous)
		a.links(kind, b, previous)
	}
	if key := b.s("external"); key != "" {
		found := a.external(kind, key)
		require(found == "" || found == id, "External ID already in use.")
	}
	if fresh {
		a.exec("insert into records(id,w,kind,owner,body) values($1,$2,$3,$4,$5)", id, a.w, kind, owner, encode(b))
	} else {
		conflict(a.exec("update records set version=version+1, owner=$1,body=$2,archived=$3,updated=clock_timestamp() where id=$4 and version=$5", owner, encode(b), in.b("archived"), id, in.n("version")) == 1)
	}
	detail := M{}
	if kind == "activity" && !fresh {
		require(old.s("owner") == owner, "The activity author cannot be changed.")
	}
	if old.s("owner") != owner {
		detail["owner"] = owner
	}
	for _, k := range []string{"stage", "lifecycle", "status", "pipeline"} {
		if previous.s(k) != b.s(k) {
			detail[k] = b.s(k)
			detail["from_"+k] = previous.s(k)
		}
	}
	if kind == "activity" && !fresh {
		detail["previous"] = previous.s("text")
	}
	if kind == "deal" && previous.s("stage") != b.s("stage") {
		detail["stageName"] = a.stage(b).s("name")
		detail["outcome"] = a.stage(b).s("status")
	}
	a.event(action+" "+kind, id, detail)
	if kind == "task" && (fresh || old.s("owner") != owner || old.b("archived") != in.b("archived") || previous.s("status") != b.s("status") || previous.s("due") != b.s("due") || previous.n("remind") != b.n("remind")) {
		a.schedule(id, owner, b, in.b("archived"))
	}
	return M{"id": id}
}
func pair(one, two string) string {
	ids := []string{one, two}
	sort.Strings(ids)
	return strings.Join(ids, ":")
}
func (a *app) external(kind, key string) string {
	if key == "" {
		return ""
	}
	return a.one(`select id from records where w=$1 and kind=$2 and body->>'external'=$3 and merged is null union select target from alias_keys where w=$1 and kind=$2 and external=$3 limit 1`, a.w, kind, key).s("id")
}
func (a *app) manage(action string, in M) M {
	switch action {
	case "config":
		a.config(in)
	case "view":
		id := in.s("id")
		if id != "" {
			allow(a.exec("delete from views where id=$1 and person=$2 and w=$3", id, a.person, a.w) > 0)
		} else {
			require(in.m("spec").s("name") != "", "Name your view.")
			a.exec("insert into views values($1,$2,$3,$4,$5)", uid(), a.w, a.person, in.b("shared"), encode(in.m("spec")))
		}
	case "bulk":
		allow(a.role != "rep")
		owner := in.s("owner")
		a.assignee(owner)
		n := 0
		require(len(in.a("ids")) <= 1000, "Select up to 1,000 records at a time.")
		for _, v := range in.a("ids") {
			id, _ := v.(string)
			if a.one("select r.id"+scope+" and r.id=$5 and r.kind in ('contact','company','deal') and not r.archived", a.w, a.role, a.team, a.person, id) != nil {
				a.exec("update records set owner=$1,version=version+1,updated=now() where id=$2", owner, id)
				a.event("Owner changed", id, M{"owner": owner})
				n++
			}
		}
		return M{"message": fmt.Sprintf("Assigned %d, skipped %d.", n, len(in.a("ids"))-n)}
	case "dismiss", "merge":
		return a.merge(action, in)
	}
	return M{}
}
