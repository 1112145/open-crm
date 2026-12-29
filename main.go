package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"
)

//go:embed schema.sql
var schema string
var db *sql.DB

type M map[string]any

func (m M) s(k string) string { v, _ := m[k].(string); return strings.TrimSpace(v) }
func (m M) b(k string) bool   { v, _ := m[k].(bool); return v }
func (m M) n(k string) int    { v, _ := m[k].(float64); return int(v) }
func (m M) a(k string) []any  { v, _ := m[k].([]any); return v }
func obj(x any) M {
	if v, ok := x.(M); ok {
		return v
	}
	v, _ := x.(map[string]any)
	return v
}
func (m M) m(k string) M     { return obj(m[k]) }
func encode(x any) string    { b, e := json.Marshal(x); check(e); return string(b) }
func decode(s string) M      { var m M; check(json.Unmarshal([]byte(s), &m)); return m }
func uid() string            { var b [16]byte; _, e := rand.Read(b[:]); check(e); return hex.EncodeToString(b[:]) }
func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func check(e error) {
	if e != nil {
		panic(e)
	}
}

type problem struct {
	status  int
	message string
}

func require(pass bool, msg string) {
	if !pass {
		panic(problem{422, msg})
	}
}
func allow(ok bool) {
	if !ok {
		panic(problem{403, "You do not have access to this action."})
	}
}
func conflict(ok bool) {
	if !ok {
		panic(problem{409, "This record has changed. Refresh and try again."})
	}
}

type app struct {
	tx                    *sql.Tx
	w, person, role, team string
	cfg                   M
	writer                http.ResponseWriter
	req                   *http.Request
}

func (a *app) exec(q string, args ...any) int64 {
	res, e := a.tx.Exec(q, args...)
	check(e)
	n, e := res.RowsAffected()
	check(e)
	return n
}
func (a *app) one(q string, args ...any) M {
	var raw string
	err := a.tx.QueryRow("select to_jsonb(t) from ("+q+") t", args...).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil
	}
	check(err)
	return decode(raw)
}
func (a *app) all(q string, args ...any) []M {
	rows, e := a.tx.Query("select to_jsonb(t) from ("+q+") t", args...)
	check(e)
	defer rows.Close()
	out := []M{}
	for rows.Next() {
		var raw string
		check(rows.Scan(&raw))
		out = append(out, decode(raw))
	}
	check(rows.Err())
	return out
}
func (a *app) admin() { allow(a.role == "admin") }
func (a *app) event(action, target string, detail M) {
	if detail == nil {
		detail = M{}
	}
	a.exec("insert into events(w,actor,subject,action,detail) values($1,$2,$3,$4,$5)", a.w, a.person, target, action, encode(detail))
}
func (a *app) handle(action string, in M) any {
	switch action {
	case "login", "reset", "redeem", "setup":
		return a.auth(action, in)
	case "status":
		return M{"setup": a.one("select id from workspaces limit 1") == nil && os.Getenv("SETUP_KEY") != "", "sso": ssoName()}
	case "logout":
		a.exec("delete from tokens where digest=$1", a.session())
		a.cookie("")
		return M{}
	}
	me := a.authorize()
	// Serialize writes within the workspace, including config and ownership changes.
	if action != "state" && action != "history" && action != "audit" && action != "search" {
		a.exec("select pg_advisory_xact_lock(hashtextextended($1,42))", a.w)
		me = a.authorize()
	}
	switch action {
	case "state":
		return a.state(me, in)
	case "save":
		return a.save(in)
	case "merge", "dismiss", "bulk", "view", "config":
		return a.manage(action, in)
	case "history", "audit":
		return a.history(action, in)
	case "invite", "member", "revoke", "changePassword":
		return a.members(action, in)
	case "import", "preview", "export", "job", "retry":
		return a.batch(action, in)
	case "read":
		a.exec("delete from inbox where w=$1 and person=$2", a.w, a.person)
	case "search":
		return a.search(in)
	default:
		panic(problem{404, "Unknown operation."})
	}
	return M{}
}
func respond(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
func api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	defer func() {
		if failure := recover(); failure != nil {
			if e, ok := failure.(problem); ok {
				respond(w, e.status, M{"error": e.message})
			} else {
				log.Printf("Operation %s failed (%T)", r.URL.Path, failure)
				respond(w, 500, M{"error": "Operation failed. Check your input or retry."})
			}
		}
	}()
	allow(r.Method == "POST" && r.Header.Get("X-Open-CRM") == "1" && strings.HasPrefix(r.Header.Get("Content-Type"), "application/json"))
	if origin := r.Header.Get("Origin"); origin != "" {
		allow(origin == strings.TrimSuffix(env("BASE_URL", "http://localhost:8080"), "/"))
	}
	var in M
	require(json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&in) == nil && in != nil, "Expected a JSON object under 8 MB.")
	var opts *sql.TxOptions
	if r.URL.Path == "/api/state" {
		opts = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
	}
	tx, e := db.BeginTx(r.Context(), opts)
	check(e)
	defer tx.Rollback()
	a := app{tx: tx, writer: w, req: r}
	result := a.handle(strings.TrimPrefix(r.URL.Path, "/api/"), in)
	check(tx.Commit())
	if s, ok := result.(snapshot); ok {
		s.write(w)
		return
	}
	respond(w, 200, result)
}
func server() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", api)
	mux.HandleFunc("GET /auth/start", sso(ssoStart))
	mux.HandleFunc("GET /auth/callback", sso(ssoFinish))
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		var n int
		if db.QueryRowContext(r.Context(), "select version from migrations where version=1").Scan(&n) != nil {
			http.Error(w, "Unavailable", 503)
			return
		}
		io.WriteString(w, "ready")
	})
	dir := env("WEB_DIR", "web/dist")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			http.FileServer(http.Dir(dir)).ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
	return mux
}
func migrate() {
	tx, e := db.Begin()
	check(e)
	defer tx.Rollback()
	_, e = tx.Exec(schema)
	check(e)
	check(tx.Commit())
}
func main() {
	var e error
	db, e = sql.Open("pgx", os.Getenv("DATABASE_URL"))
	check(e)
	defer db.Close()
	db.SetMaxOpenConns(20)
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	migrate()
	switch cmd {
	case "migrate":
		return
	case "create-admin", "seed":
		cli(cmd)
		return
	case "serve", "worker":
		if e := checkSSO(); e != nil {
			log.Fatal(e)
		}
	default:
		log.Fatal("Use serve, migrate, create-admin, seed or worker")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if cmd == "worker" {
		worker(ctx)
		return
	}
	if os.Getenv("EXTERNAL_WORKER") != "true" {
		go worker(ctx)
	}
	srv := &http.Server{Addr: env("LISTEN", ":8080"), Handler: server(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		timeout, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		srv.Shutdown(timeout)
	}()
	log.Println("Open CRM listening on", srv.Addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
