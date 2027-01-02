package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// An OpenID Connect provider only proves who someone is. Membership, role and team stay in the workspace.
// OIDC_JOIN_WORKSPACE can name one workspace that everyone at the provider may join.

const attemptCookie = "crm_signin"
const joinTeam = "New members"

var ssoClient = &http.Client{Timeout: 10 * time.Second}
var discovered struct {
	sync.Mutex
	*oidc.Provider
}

// denied is a reason that the sign-in page explains.
type denied string

func ssoName() string {
	if os.Getenv("OIDC_ISSUER") == "" {
		return ""
	}
	return env("OIDC_NAME", "SSO")
}
func checkSSO() error {
	issuer, id, secret := os.Getenv("OIDC_ISSUER"), os.Getenv("OIDC_CLIENT_ID"), os.Getenv("OIDC_CLIENT_SECRET")
	if issuer+id+secret == "" {
		return nil
	}
	if issuer == "" || id == "" || secret == "" {
		return errors.New("OIDC_ISSUER, OIDC_CLIENT_ID and OIDC_CLIENT_SECRET are required together")
	}
	u, e := url.Parse(issuer)
	if e != nil || u.Host == "" || u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")) {
		return errors.New("OIDC_ISSUER must be an https address")
	}
	if join := os.Getenv("OIDC_JOIN_WORKSPACE"); join != "" && !slug.MatchString(join) {
		return errors.New("OIDC_JOIN_WORKSPACE must be a workspace ID")
	}
	return nil
}

// connect finds the provider when it is first needed, so that the CRM also starts without it.
func connect(ctx context.Context) (*oidc.Provider, oauth2.Config, error) {
	discovered.Lock()
	defer discovered.Unlock()
	if discovered.Provider == nil {
		p, e := oidc.NewProvider(ctx, os.Getenv("OIDC_ISSUER"))
		if e != nil {
			return nil, oauth2.Config{}, e
		}
		discovered.Provider = p
	}
	return discovered.Provider, oauth2.Config{ClientID: os.Getenv("OIDC_CLIENT_ID"), ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"), Endpoint: discovered.Endpoint(),
		RedirectURL: strings.TrimRight(env("BASE_URL", "http://localhost:8080"), "/") + "/auth/callback", Scopes: []string{oidc.ScopeOpenID, "profile", "email"}}, nil
}
func attempt(w http.ResponseWriter, value string, ttl int) {
	http.SetCookie(w, &http.Cookie{Name: attemptCookie, Value: value, Path: "/auth/", HttpOnly: true, Secure: strings.HasPrefix(os.Getenv("BASE_URL"), "https://"), SameSite: http.SameSiteLaxMode, MaxAge: ttl})
}

// sso sends the browser to the page that the step returns, or back to the sign-in page with the reason.
func sso(step func(http.ResponseWriter, *http.Request) string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ssoName() == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		defer func() {
			if failure := recover(); failure != nil {
				reason, known := failure.(denied)
				if !known {
					log.Printf("Sign-in with the identity provider failed: %q", fmt.Sprint(failure))
					reason = "failed"
				}
				http.Redirect(w, r, "/#signin="+string(reason), http.StatusSeeOther)
			}
		}()
		r = r.WithContext(oidc.ClientContext(r.Context(), ssoClient))
		http.Redirect(w, r, step(w, r), http.StatusSeeOther)
	}
}
func ssoStart(w http.ResponseWriter, r *http.Request) string {
	workspace := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("workspace")))
	if workspace == "" {
		workspace = "main"
	}
	if !slug.MatchString(workspace) {
		panic(denied("account"))
	}
	_, cfg, e := connect(r.Context())
	check(e)
	state, nonce, verifier := rand.Text(), rand.Text(), oauth2.GenerateVerifier()
	attempt(w, strings.Join([]string{state, nonce, verifier, workspace}, "."), 600)
	// The previous person may still be signed in at the provider on a shared computer.
	prompt := "select_account"
	if r.URL.Query().Get("prompt") == "login" {
		// Some providers, such as authentik, have no list to choose from. They can only ask again.
		prompt = "login"
	}
	return cfg.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", prompt))
}
func ssoFinish(w http.ResponseWriter, r *http.Request) string {
	c, e := r.Cookie(attemptCookie)
	check(e)
	attempt(w, "", -1)
	kept, q := strings.Split(c.Value, "."), r.URL.Query()
	if len(kept) != 4 || kept[0] == "" || q.Get("state") != kept[0] || !slug.MatchString(kept[3]) {
		panic("the answer belongs to another attempt")
	}
	if code := q.Get("error"); code == "access_denied" {
		return "/"
	} else if code != "" {
		panic(code + ": " + q.Get("error_description"))
	}
	provider, cfg, e := connect(r.Context())
	check(e)
	answer, e := cfg.Exchange(r.Context(), q.Get("code"), oauth2.VerifierOption(kept[2]))
	check(e)
	raw, _ := answer.Extra("id_token").(string)
	token, e := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}).Verify(r.Context(), raw)
	check(e)
	if token.Nonce != kept[1] || token.Subject == "" {
		panic("the token belongs to another attempt")
	}
	var claims struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Verified any    `json:"email_verified"`
	}
	check(token.Claims(&claims))
	addr := ""
	if claims.Verified == true || claims.Verified == "true" {
		addr = strings.ToLower(strings.TrimSpace(claims.Email))
	}

	tx, e := db.BeginTx(r.Context(), nil)
	check(e)
	defer tx.Rollback()
	a := app{tx: tx, writer: w, req: r, w: kept[3]}
	a.signInAs(token.Issuer+" "+token.Subject, addr, strings.TrimSpace(claims.Name))
	check(tx.Commit())
	return "/"
}

// signInAs opens a session for the member with this identity. The first time, the verified address finds the member.
func (a *app) signInAs(identity, addr, name string) {
	row := a.one("select id,active from members where w=$1 and identity=$2 for update", a.w, identity)
	if row == nil {
		if addr == "" {
			panic(denied("email"))
		}
		row = a.one("select id,active from members where w=$1 and email=$2 for update", a.w, addr)
		if row == nil && a.w == os.Getenv("OIDC_JOIN_WORKSPACE") {
			a.join(addr, name)
			row = a.one("select id,active from members where w=$1 and email=$2 for update", a.w, addr)
		}
	}
	if row == nil || !row.b("active") {
		panic(denied("account"))
	}
	a.person = row.s("id")
	if a.exec("update members set identity=$1 where id=$2 and identity is distinct from $1", identity, a.person) == 1 {
		a.event("Identity provider linked", a.person, nil)
	}
	a.signIn(a.person)
}

// join adds someone whom nobody has invited. They only see their own records, and their team has no
// one but others who joined like this, until an administrator changes that.
func (a *app) join(addr, name string) {
	if a.one("select id from workspaces where id=$1", a.w) == nil {
		return
	}
	if name == "" {
		name, _, _ = strings.Cut(addr, "@")
	}
	id := uid()
	// The same person may be signing in twice at this moment.
	if a.exec("insert into members(id,w,name,email,role,team) values($1,$2,$3,$4,'rep',$5) on conflict do nothing", id, a.w, name, email(addr), joinTeam) == 1 {
		a.person = id
		a.event("Member joined", id, nil)
	}
}
