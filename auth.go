package main

import (
	"golang.org/x/crypto/bcrypt"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

var throttle = struct {
	sync.Mutex
	attempts map[string]int
	next     time.Time
}{attempts: map[string]int{}}

func limit(key string, max int) {
	throttle.Lock()
	defer throttle.Unlock()
	if time.Now().After(throttle.next) {
		throttle.next = time.Now().Add(5 * time.Minute)
		clear(throttle.attempts)
	}
	throttle.attempts[key]++
	if throttle.attempts[key] > max {
		panic(problem{429, "Too many attempts. Try again in five minutes."})
	}
}
func password(raw string) string {
	require(len(raw) >= 12 && len(raw) <= 72, "Use a password between 12 and 72 bytes.")
	b, e := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	check(e)
	return string(b)
}
func email(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	m, e := mail.ParseAddress(s)
	require(e == nil && m.Address == s && len(s) < 255, "Enter a valid email address.")
	return s
}
func (a *app) cookie(value string) {
	ttl := 43200
	if value == "" {
		ttl = -1
	}
	http.SetCookie(a.writer, &http.Cookie{Name: "crm_session", Value: value, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(os.Getenv("BASE_URL"), "https://"), SameSite: http.SameSiteLaxMode, MaxAge: ttl})
}
func (a *app) session() string {
	c, e := a.req.Cookie("crm_session")
	if e != nil {
		return ""
	}
	return digest(c.Value)
}
func (a *app) authorize() M {
	me := a.one(`select m.id,m.w,m.role,m.team,m.name,m.email,s.name workspace,s.data_stamp,s.config,s.revision from members m join tokens t on t.person=m.id join workspaces s on s.id=m.w where t.digest=$1 and t.expires>now() and t.purpose='session' and m.active`, a.session())
	if me == nil {
		panic(problem{401, "Sign in to continue."})
	}
	a.w = me.s("w")
	a.person = me.s("id")
	a.role = me.s("role")
	a.team = me.s("team")
	a.cfg = me.m("config")
	return me
}
func (a *app) signIn(id string) M {
	raw := uid() + uid()
	a.exec("insert into tokens values($1,$2,'session',now()+interval '12 hours')", digest(raw), id)
	a.cookie(raw)
	a.person = id
	a.event("Signed in", id, nil)
	return M{}
}
func (a *app) issueLink(id, purpose string) string {
	raw := uid() + uid()
	a.exec("delete from tokens where person=$1 and purpose=$2", id, purpose)
	a.exec("insert into tokens values($1,$2,$3,now()+interval '1 hour')", digest(raw), id, purpose)
	return strings.TrimRight(env("BASE_URL", "http://localhost:8080"), "/") + "/#access=" + raw
}
func (a *app) auth(action string, in M) M {
	ip, _, _ := net.SplitHostPort(a.req.RemoteAddr)
	limit(ip, 100)
	a.w = strings.ToLower(in.s("workspace"))
	if a.w == "" {
		a.w = "main"
	}
	require(slug.MatchString(a.w), "Invalid workspace ID.")
	if action == "setup" {
		allow(os.Getenv("SETUP_KEY") != "" && in.s("key") == os.Getenv("SETUP_KEY"))
		a.exec("select pg_advisory_xact_lock(574921)")
		allow(a.one("select id from workspaces limit 1") == nil)
		a.initialize(in)
		if in.b("demo") {
			a.seed()
		}
		return a.signIn(a.person)
	}
	if action == "redeem" {
		t := a.one(`select t.person,t.purpose,m.w from tokens t join members m on m.id=t.person where t.digest=$1 and t.expires>now() and t.purpose in('invite','reset') and m.active for update of m,t`, digest(in.s("token")))
		require(t != nil, "This link is invalid or has expired.")
		a.w = t.s("w")
		a.person = t.s("person")
		a.exec("update members set password=$1 where id=$2", password(in.s("password")), a.person)
		a.exec("delete from tokens where person=$1", a.person)
		a.event("Access link redeemed", a.person, nil)
		return M{}
	}
	addr := strings.ToLower(in.s("email"))
	require(len(addr) <= 254, "Enter a valid email.")
	key := ip + ":" + action + ":" + a.w + ":" + addr
	limit(key, 12)
	row := a.one("select id,password from members where w=$1 and email=$2 and active for update", a.w, addr)
	if action == "reset" {
		if row != nil && row.s("password") != "" && os.Getenv("SMTP_ADDR") != "" {
			link := a.issueLink(row.s("id"), "reset")
			go func() {
				from := env("SMTP_FROM", "crm@example.test")
				host, _, _ := net.SplitHostPort(os.Getenv("SMTP_ADDR"))
				var auth smtp.Auth
				if user := os.Getenv("SMTP_USER"); user != "" {
					auth = smtp.PlainAuth("", user, os.Getenv("SMTP_PASSWORD"), host)
				}
				_ = smtp.SendMail(os.Getenv("SMTP_ADDR"), auth, from, []string{addr}, []byte("From: "+from+"\r\nTo: "+addr+"\r\nSubject: Reset your Open CRM password\r\n\r\nOpen this link within one hour:\r\n"+link+"\r\n"))
			}()
		}
		return M{}
	}
	if row == nil || bcrypt.CompareHashAndPassword([]byte(row.s("password")), []byte(in.s("password"))) != nil {
		panic(problem{401, "Check your workspace, email and password."})
	}
	throttle.Lock()
	delete(throttle.attempts, key)
	throttle.attempts[ip]--
	throttle.Unlock()
	return a.signIn(row.s("id"))
}

var slug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,47}$`)

func validRole(s string) bool { return s == "admin" || s == "manager" || s == "rep" }
func (a *app) members(action string, in M) M {
	id := in.s("id")
	if action == "changePassword" {
		p := a.one("select password from members where id=$1", a.person)
		require(bcrypt.CompareHashAndPassword([]byte(p.s("password")), []byte(in.s("current"))) == nil, "Current password is incorrect.")
		a.exec("update members set password=$1 where id=$2", password(in.s("password")), a.person)
		a.exec("delete from tokens where person=$1", a.person)
		a.event("Password changed", a.person, nil)
		a.cookie("")
		return M{}
	}
	a.admin()
	current := a.one("select id,role,active,password from members where id=$1 and w=$2 for update", id, a.w)
	if action == "revoke" {
		allow(current != nil)
		a.exec("delete from tokens where person=$1", id)
		a.event("Access revoked", id, nil)
		return M{}
	}
	role := in.s("role")
	team := in.s("team")
	name := in.s("name")
	if action == "invite" && current != nil {
		require(current.s("password") == "" && current.b("active"), "This member already has access or is disabled.")
	} else {
		require(validRole(role) && team != "" && name != "", "Enter a name, team and role.")
		if action == "invite" {
			addr := email(in.s("email"))
			id = uid()
			require(a.exec("insert into members(id,w,name,email,role,team) values($1,$2,$3,$4,$5,$6) on conflict do nothing", id, a.w, name, addr, role, team) == 1, "This email is already a member.")
		} else {
			allow(current != nil)
			if current.s("role") == "admin" && (!in.b("active") || role != "admin") {
				require(a.one("select id from members where w=$1 and active and role='admin' and id<>$2 and password<>''", a.w, id) != nil, "Keep at least one active administrator.")
			}
			a.exec("update members set role=$1,team=$2,active=$3,name=$4 where id=$5", role, team, in.b("active"), name, id)
			if !in.b("active") {
				a.exec("delete from tokens where person=$1", id)
			}
			a.event("Membership changed", id, M{"role": role, "team": team, "active": in.b("active")})
			return M{}
		}
	}
	a.event("Invitation created", id, nil)
	return M{"link": a.issueLink(id, "invite")}
}
