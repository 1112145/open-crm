package main

import (
	"context"
	"log"
	"strings"
	"time"
)

func (a *app) schedule(id, owner string, b M, archived bool) {
	a.exec("delete from inbox where task=$1", id)
	a.exec("delete from jobs where kind='reminder' and args->>'task'=$1 and status='ready'", id)
	if archived || b.s("status") != "Open" || b.n("remind") < 0 {
		return
	}
	due := instant(b.s("due")).Add(-time.Duration(b.n("remind")) * time.Minute)
	key := digest(id + owner + due.UTC().Format(time.RFC3339))
	a.exec("insert into jobs(id,w,person,kind,args,run_at) values($1,$2,$3,'reminder',$4,$5) on conflict do nothing", key, a.w, owner, encode(M{"task": id}), due)
}
func (a *app) batch(action string, in M) M {
	switch action {
	case "retry":
		require(a.exec("update jobs set status='ready',tries=0,run_at=now() where id=$1 and person=$2 and w=$3 and status='failed'", in.s("id"), a.person, a.w) == 1, "Select a failed import.")
	case "export":
		allow(a.role != "rep")
		ids := in.a("ids")
		require(len(ids) <= 50000, "Select fewer rows.")
		rows := a.visible(" and r.id in (select jsonb_array_elements_text($5::jsonb)) and not r.archived and r.kind in ('contact','company','deal')", encode(ids))
		for _, r := range rows {
			delete(r.m("body"), "links")
			delete(r.m("body"), "primary")
		}
		a.event("Exported records", a.w, M{"count": len(rows)})
		return M{"rows": rows}
	default:
		allow(a.role != "rep")
		if action == "job" {
			return a.one("select id,status,progress,result from jobs where person=$1 and w=$2 and id=$3", a.person, a.w, in.s("id"))
		}
		rows := in.a("rows")
		require(len(rows) > 0 && len(rows) <= 2000 && contains("company,contact", in.s("kind")), "Choose a CSV with 1 to 2,000 data rows.")
		if action == "preview" {
			a.exec("savepoint simulate")
			result := a.importRows(in, 0, len(rows), M{})
			a.exec("rollback to simulate")
			return result
		}
		id := uid()
		a.exec("insert into jobs(id,w,person,kind,args,run_at) values($1,$2,$3,'import',$4,now())", id, a.w, a.person, encode(in))
		a.event("Import queued", id, M{"rows": len(rows)})
		return M{"id": id}
	}
	return M{}
}
func (a *app) importRows(in M, start, end int, result M) M {
	counts := map[string]int{}
	for _, key := range []string{"created", "updated", "skipped"} {
		counts[key] = result.n(key)
	}
	errs := result.a("errors")
	if errs == nil {
		errs = []any{}
	}
	for i := start; i < end; i++ {
		row := obj(in.a("rows")[i])
		kind := in.s("kind")
		func() {
			defer func() {
				if e := recover(); e != nil {
					if problem, ok := e.(problem); ok {
						errs = append(errs, M{"line": i + 2, "error": problem.message})
					} else {
						panic(e)
					}
				}
			}()
			// Stable external IDs take precedence over mutable fields such as email.
			key := row.s("external")
			require(key != "", "External ID is required for a repeatable import.")
			id := a.external(kind, key)
			rec := M{"kind": kind, "owner": a.person}
			b := M{"custom": M{}, "links": M{}}
			mode := "created"
			if id != "" {
				rec = a.get(id)
				require(!rec.b("archived"), "Restore the archived record first.")
				b = rec.m("body")
				mode = "updated"
			}
			before := encode(b)
			for k := range row {
				if row.s(k) == "" {
					continue
				}
				if strings.HasPrefix(k, "custom.") {
					b.m("custom")[strings.TrimPrefix(k, "custom.")] = row.s(k)
				} else if contains("name,email,phone,role,domain,size,industry,lifecycle,source", k) {
					b[k] = row.s(k)
				}
			}
			if id == "" {
				b["external"] = key
			}
			if kind == "contact" && row.s("companyExternal") != "" {
				company := a.external("company", row.s("companyExternal"))
				require(company != "" && !a.get(company).b("archived"), "Company external ID was not found.")
				b.m("links")[company] = "Employee"
				b["primary"] = company
			}
			a.normalize(kind, b, rec.m("body"))
			if before == encode(b) {
				counts["skipped"]++
				return
			}
			rec["body"] = b
			a.save(rec)
			counts[mode]++
		}()
	}
	for k, v := range counts {
		result[k] = v
	}
	result["errors"] = errs
	result["total"] = len(in.a("rows"))
	return result
}
func worker(ctx context.Context) {
	for ctx.Err() == nil {
		if !work(ctx, time.Now()) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}
func work(ctx context.Context, now time.Time) (worked bool) {
	id := ""
	defer func() {
		if err := recover(); err != nil && ctx.Err() == nil {
			log.Printf("Job execution failed (%T)", err)
			if id != "" {
				_, _ = db.Exec(`update jobs set tries=tries+1,run_at=now()+make_interval(secs=>power(2,tries+1)::int),status=case when tries>=4 then 'failed' else 'ready' end where id=$1 and status='ready'`, id)
			}
		}
	}()
	tx, e := db.BeginTx(ctx, nil)
	check(e)
	defer tx.Rollback()
	a := app{tx: tx}
	j := a.one("select * from jobs where status='ready' and run_at<=$1 order by run_at for update skip locked limit 1", now)
	if j == nil {
		return false
	}
	id = j.s("id")
	a.w = j.s("w")
	a.person = j.s("person")
	// Do not wait on a writer holding a workspace lock while we hold a job row.
	if !a.one("select pg_try_advisory_xact_lock(hashtextextended($1,42)) ok", a.w).b("ok") {
		return false
	}
	m := a.one("select role,team from members where id=$1 and w=$2 and active", a.person, a.w)
	a.role = m.s("role")
	a.team = m.s("team")
	args := j.m("args")
	status := "done"
	if m == nil || j.s("kind") == "import" && a.role == "rep" {
		status = "failed"
	} else if j.s("kind") == "reminder" {
		a.exec(`insert into inbox(id,w,person,task) select $1,w,owner,id from records where id=$2 and w=$3 and owner=$4 and not archived and body->>'status'='Open' on conflict do nothing`, id, args.s("task"), a.w, a.person)
	} else {
		a.cfg = a.one("select config from workspaces where id=$1", a.w).m("config")
		start := j.n("progress")
		end := min(start+50, len(args.a("rows")))
		result := a.importRows(args, start, end, j.m("result"))
		a.exec("update jobs set progress=$1,result=$2,tries=0 where id=$3", end, encode(result), id)
		if end < len(args.a("rows")) {
			status = "ready"
		} else {
			a.event("Import completed", id, M{"rows": end, "errors": len(result.a("errors"))})
		}
	}
	a.exec(`update jobs set status=$1, args=case when $1='done' and kind='import' then '{}'::jsonb else args end where id=$2`, status, id)
	check(tx.Commit())
	return true
}
