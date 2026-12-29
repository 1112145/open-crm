package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type client struct {
	*testing.T
	url string
	c   *http.Client
}

func (c client) send(status int, op string, m M) M {
	c.Helper()
	r, e := http.NewRequest("POST", c.url+"/api/"+op, strings.NewReader(encode(m)))
	if e != nil {
		c.Fatal(e)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Open-CRM", "1")
	res, e := c.c.Do(r)
	if e != nil {
		c.Fatal(e)
	}
	defer res.Body.Close()
	var b M
	json.NewDecoder(res.Body).Decode(&b)
	if res.StatusCode != status {
		c.Fatalf("operation %s expected %d, got %d: %s", op, status, res.StatusCode, b.s("error"))
	}
	return b
}
func (c client) ok(op string, m M) M { c.Helper(); return c.send(200, op, m) }
func (c client) record(id string) M {
	c.Helper()
	r := match(c.ok("state", M{}).a("rows"), id)
	if r == nil {
		c.Fatal("record missing")
	}
	return r
}

// isolated serves the CRM from a schema of its own.
func isolated(t *testing.T) *httptest.Server {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for the PostgreSQL suite")
	}
	u, e := url.Parse(dsn)
	check(e)
	pool, e := sql.Open("pgx", dsn)
	check(e)
	t.Cleanup(func() { pool.Close() })
	ns := "test_" + uid()
	_, e = pool.Exec("create schema " + ns)
	check(e)
	t.Cleanup(func() { pool.Exec("drop schema " + ns + " cascade") })
	q := u.Query()
	q.Set("search_path", ns)
	u.RawQuery = q.Encode()
	db, e = sql.Open("pgx", u.String())
	check(e)
	t.Cleanup(func() { db.Close() })
	migrate()
	migrate()
	srv := httptest.NewServer(server())
	t.Cleanup(srv.Close)
	t.Setenv("BASE_URL", srv.URL)
	t.Setenv("SETUP_KEY", uid())
	return srv
}
func TestSales(t *testing.T) {
	srv := isolated(t)
	makeClient := func() client { cookies, _ := cookiejar.New(nil); return client{t, srv.URL, &http.Client{Jar: cookies}} }
	admin := makeClient()
	rep := makeClient()
	mgr := makeClient()
	secret := uid()
	admin.ok("setup", M{"key": os.Getenv("SETUP_KEY"), "workspace": "main", "name": "Admin", "company": "Sample", "email": "admin@example.test", "password": secret})
	admin.send(403, "setup", M{"key": os.Getenv("SETUP_KEY")})
	adminID := admin.ok("state", M{}).m("me").s("id")
	admin.send(422, "member", M{"id": adminID, "name": "Admin", "team": "Sales", "role": "rep", "active": true})
	invite := func(c client, role, team string) string {
		addr := role + "@example.test"
		result := admin.ok("invite", M{"name": role, "team": team, "email": addr, "role": role})
		input := M{"token": strings.Split(result.s("link"), "#access=")[1], "password": secret}
		c.ok("redeem", input)
		c.send(422, "redeem", input)
		c.ok("login", M{"email": addr, "password": secret})
		return c.ok("state", M{}).m("me").s("id")
	}
	repID := invite(rep, "rep", "Sales")
	invite(mgr, "manager", "Sales")
	rep.send(403, "audit", M{})
	rep.send(403, "export", M{})
	rep.send(403, "config", M{})
	rep.send(403, "bulk", M{})
	private := admin.ok("save", M{"kind": "company", "body": M{"name": "Private"}}).s("id")
	rep.send(404, "history", M{"id": private})
	rep.send(404, "save", M{"kind": "company", "id": private, "version": 1, "body": M{"name": "No"}})
	if len(rep.ok("state", M{}).a("rows")) != 0 {
		t.Fatal("private record leaked")
	}
	customer := rep.ok("save", M{"kind": "contact", "body": M{"name": "Lead", "email": "LEAD@example.test"}}).s("id")
	contact := mgr.record(customer)
	if contact.m("body").s("email") != "lead@example.test" {
		t.Fatal("normalization")
	}
	rep.ok("save", contact)
	rep.send(409, "save", contact)
	// A different workspace cannot retrieve or link the same ID.
	tx, _ := db.Begin()
	other := app{tx: tx, w: "other"}
	other.initialize(M{"name": "Other", "company": "Other", "email": "admin@example.test", "password": secret})
	check(tx.Commit())
	stranger := makeClient()
	stranger.ok("login", M{"workspace": "other", "email": "admin@example.test", "password": secret})
	stranger.send(404, "history", M{"id": customer})
	stranger.send(404, "save", M{"kind": "deal", "body": M{"name": "Deal", "amount": 100, "stage": "won", "pipeline": "sales", "links": M{customer: "Customer"}}})
	if len(stranger.ok("state", M{}).a("rows")) > 0 {
		t.Fatal("cross-workspace disclosure")
	}
	payload := M{"kind": "contact", "rows": []M{{"name": "A", "external": "a", "email": "first@example.test"}, {"name": "B", "external": "b", "email": "first@example.test"}, {"external": "c", "name": "invalid"}}}
	result := admin.ok("preview", payload)
	if result.n("created") != 2 || len(result.a("errors")) != 1 {
		t.Fatal("invalid preview", result)
	}
	job := admin.ok("import", payload)
	now := time.Now().Add(time.Second)
	work(context.Background(), now)
	if admin.ok("job", job).m("result").n("created") != 2 {
		t.Fatal("wrong progress")
	}
	if admin.ok("preview", payload).n("skipped") != 2 {
		t.Fatal("repeat import should skip identical rows")
	}
	contacts := []M{}
	for _, r := range admin.ok("state", M{}).a("rows") {
		if obj(r).m("body").s("email") == "first@example.test" {
			contacts = append(contacts, obj(r))
		}
	}
	if len(contacts) != 2 {
		t.Fatal("import")
	}
	u1, u2 := contacts[0].s("id"), contacts[1].s("id")
	b := M{"name": "Deal", "amount": 8000, "stage": "discovery", "pipeline": "sales", "links": M{u2: "Contact"}}
	deal := admin.ok("save", M{"kind": "deal", "body": b}).s("id")
	input := M{"keep": u1, "drop": u2, "a": 1, "b": 1}
	admin.ok("merge", input)
	admin.send(422, "merge", input)
	d := admin.record(deal)
	if d.m("body").m("links")[u1] == nil {
		t.Fatal("lost association")
	}
	d.m("body")["stage"] = "lost"
	admin.send(422, "save", d)
	d.m("body")["stage"] = "won"
	admin.ok("save", d)
	if admin.record(deal).m("body").s("closed") == "" {
		t.Fatal("missing close time")
	}
	d = admin.record(deal)
	d.m("body")["stage"] = "proposal"
	admin.ok("save", d)
	if admin.record(deal).m("body").s("closed") != "" {
		t.Fatal("reopened deal has close time")
	}
	due := time.Now().Add(time.Hour)
	task := rep.ok("save", M{"kind": "task", "body": M{"name": "Call", "status": "Open", "priority": "High", "due": due.Format(time.RFC3339), "remind": 0}})
	if work(context.Background(), now) {
		t.Fatal("reminder early")
	}
	work(context.Background(), due.Add(time.Second))
	work(context.Background(), due.Add(time.Minute))
	if len(rep.ok("state", M{}).a("notifications")) != 1 {
		t.Fatal("notification missing or repeated")
	}
	a := rep.record(task.s("id"))
	a.m("body")["status"] = "Done"
	rep.ok("save", a)
	if len(rep.ok("state", M{}).a("notifications")) > 0 {
		t.Fatal("stale alert")
	}
	admin.ok("member", M{"id": repID, "name": "Rep", "team": "Other", "active": true, "role": "rep"})
	mgr.send(404, "history", M{"id": customer})
	admin.ok("member", M{"id": repID, "name": "Rep", "team": "Other", "active": false, "role": "rep"})
	rep.send(401, "state", M{})
}
