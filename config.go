package main

import (
	"strings"
	"time"
)

const initial = `{"currency":"USD","zone":"UTC","fields":[],"pipelines":[{"id":"sales","name":"Sales pipeline","stages":[
{"id":"discovery","name":"Discovery","status":"open","probability":20,"required":[]},
{"id":"qualified","name":"Qualified","status":"open","probability":40,"required":[]},
{"id":"proposal","name":"Proposal sent","status":"open","probability":65,"required":[]},
{"id":"negotiation","name":"Negotiation","status":"open","probability":85,"required":[]},
{"id":"won","name":"Closed won","status":"won","probability":100,"required":[]},
{"id":"lost","name":"Closed lost","status":"lost","probability":0,"required":[]}
]}]}`

func named(xs []any) {
	seen := map[string]bool{}
	for _, v := range xs {
		r := obj(v)
		id := r.s("id")
		require(slug.MatchString(id) && !seen[id] && r.s("name") != "", "Use unique identifiers and non-empty names.")
		seen[id] = true
	}
}
func (a *app) config(in M) {
	a.admin()
	c := in.m("config")
	_, err := time.LoadLocation(c.s("zone"))
	require(err == nil && c.s("zone") != "", "Invalid time zone.")
	require(contains("USD,EUR,GBP,JPY,VND,SGD,AUD,CAD,INR", c.s("currency")), "Unsupported currency.")
	if c.s("currency") != a.cfg.s("currency") {
		require(a.one("select id from records where w=$1 and kind='deal' limit 1", a.w) == nil, "Currency is locked once deals exist.")
	}
	named(c.a("fields"))
	named(c.a("pipelines"))
	require(len(c.a("pipelines")) > 0, "Keep at least one pipeline.")
	for _, f := range c.a("fields") {
		field := obj(f)
		require(contains("contact,company,deal", field.s("kind")) && contains("text,number,date,boolean,select", field.s("type")), "Invalid property type.")
		if field.s("type") == "select" {
			require(field.s("options") != "", "Provide choices.")
		}
	}
	for _, f := range a.cfg.a("fields") {
		old := obj(f)
		next := match(c.a("fields"), old.s("id"))
		require(next.s("type") == old.s("type") && next.s("kind") == old.s("kind"), "Archive properties instead of removing or changing their type.")
	}
	for _, p := range c.a("pipelines") {
		stages := obj(p).a("stages")
		named(stages)
		seen := map[string]bool{}
		for _, s := range stages {
			stage := obj(s)
			status := stage.s("status")
			seen[status] = true
			prob, ok := stage["probability"].(float64)
			require(contains("open,won,lost", status) && ok && prob >= 0 && prob <= 100, "Stage probability must be between 0 and 100.")
			for _, v := range stage.a("required") {
				k, _ := v.(string)
				field := match(c.a("fields"), k)
				require(contains("close,next", k) || field.s("kind") == "deal" && !field.b("archived"), "Choose an active deal property.")
			}
		}
		require(seen["open"] && seen["won"] && seen["lost"], "Every pipeline needs open, won and lost stages.")
	}
	for _, p := range a.cfg.a("pipelines") {
		pid := obj(p).s("id")
		next := match(c.a("pipelines"), pid)
		require(next != nil, "Keep existing pipelines.")
		for _, s := range obj(p).a("stages") {
			old := obj(s)
			id := old.s("id")
			stage := match(next.a("stages"), id)
			if stage != nil {
				require(old.s("status") == stage.s("status"), "Stage outcome cannot change.")
				continue
			}
			to := in.m("move").s(pid + ":" + id)
			affected := a.all(`select id from records where w=$1 and kind='deal' and body->>'pipeline'=$2 and body->>'stage'=$3`, a.w, pid, id)
			for _, r := range affected {
				dest := match(next.a("stages"), to)
				require(dest.s("status") == old.s("status"), "Choose a destination with the same outcome for existing deals.")
				a.exec(`update records set body=jsonb_set(body,'{stage}',to_jsonb($1::text)),version=version+1,updated=now() where id=$2`, to, r.s("id"))
				a.event("Stage migrated", r.s("id"), M{"stage": to, "from_stage": id})
			}
		}
	}
	conflict(a.exec("update workspaces set config=$1,revision=revision+1 where id=$2 and revision=$3", encode(c), a.w, in.n("revision")) == 1)
	a.event("Workspace settings changed", a.w, nil)
}
func (a *app) merge(action string, in M) M {
	u, v := in.s("keep"), in.s("drop")
	x, y := a.get(u), a.get(v)
	kind := x.s("kind")
	require(u != v && kind == y.s("kind") && contains("contact,company", kind) && !x.b("archived") && !y.b("archived"), "Select two active records of the same type.")
	if action == "dismiss" {
		a.exec("insert into dismissed values($1,$2) on conflict do nothing", a.w, pair(u, v))
		return M{}
	}
	allow(a.role != "rep")
	conflict(x.n("version") == in.n("a") && y.n("version") == in.n("b"))
	body, other := x.m("body"), y.m("body")
	links := body.m("links")
	if links == nil {
		links = M{}
	}
	for k, label := range other.m("links") {
		if links[k] == nil {
			links[k] = label
		}
	}
	body["links"] = links
	for _, field := range in.a("use") {
		k, _ := field.(string)
		if strings.HasPrefix(k, "custom.") {
			id := strings.TrimPrefix(k, "custom.")
			if body.m("custom") == nil {
				body["custom"] = M{}
			}
			body.m("custom")[id] = other.m("custom")[id]
		} else if contains("name,email,phone,role,lifecycle,source,industry,size,domain,primary", k) {
			body[k] = other[k]
		}
	}
	a.normalize(kind, body, x.m("body"))
	for _, r := range a.all(`select id,body from records where w=$1 and body->'links' ? $2`, a.w, v) {
		b := r.m("body")
		l := b.m("links")
		if l[u] == nil {
			l[u] = l[v]
		}
		delete(l, v)
		if b.s("primary") == v {
			b["primary"] = u
		}
		a.exec("update records set body=$1,version=version+1,updated=now() where id=$2", encode(b), r.s("id"))
	}
	a.exec("update records set archived=true,merged=$1,version=version+1 where w=$2 and (id=$3 or merged=$3)", u, a.w, v)
	a.exec("update alias_keys set target=$1 where w=$2 and target=$3", u, a.w, v)
	if key := other.s("external"); key != "" {
		a.exec("insert into alias_keys values($1,$2,$3,$4)", a.w, kind, key, u)
	}
	a.exec("update records set body=$1,version=version+1,updated=now() where id=$2", encode(body), u)
	a.event("Merged records", u, M{"source": v})
	a.event("Merged into another record", v, M{"target": u})
	return M{"id": u}
}
