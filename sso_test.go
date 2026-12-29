package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

// identityProvider signs in whoever says describes. Tests change its fields to misbehave.
type identityProvider struct {
	*httptest.Server
	key, signer                       *rsa.PrivateKey
	says                              M
	challenge, nonce, state, redirect string
	refuse                            string
}

func encoded(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func newIdentityProvider(t *testing.T) *identityProvider {
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	check(e)
	p := &identityProvider{key: key, signer: key}
	mux := http.NewServeMux()
	// Like at authentik, the slash at the end is part of the issuer.
	mux.HandleFunc("GET /crm/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, M{"issuer": p.URL + "/crm/", "authorization_endpoint": p.URL + "/authorize", "token_endpoint": p.URL + "/token", "jwks_uri": p.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("GET /keys", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, M{"keys": []M{{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "1", "n": encoded(key.N.Bytes()), "e": encoded(big.NewInt(int64(key.E)).Bytes())}}})
	})
	mux.HandleFunc("GET /authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("client_id") != "crm" || q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" {
			t.Errorf("unexpected request %s", r.URL)
		}
		p.challenge, p.nonce, p.state, p.redirect = q.Get("code_challenge"), q.Get("nonce"), q.Get("state"), q.Get("redirect_uri")
		answer := url.Values{"code": {"the-code"}, "state": {p.state}}
		if p.refuse != "" {
			answer = url.Values{"error": {p.refuse}, "state": {p.state}}
		}
		http.Redirect(w, r, p.redirect+"?"+answer.Encode(), 302)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		id, secret, ok := r.BasicAuth()
		if !ok {
			id, secret = r.FormValue("client_id"), r.FormValue("client_secret")
		}
		verifier := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if id != "crm" || secret != "the-secret" || r.FormValue("code") != "the-code" || encoded(verifier[:]) != p.challenge || r.FormValue("redirect_uri") != p.redirect {
			respond(w, 400, M{"error": "invalid_grant"})
			return
		}
		claims := M{"iss": p.URL + "/crm/", "aud": "crm", "nonce": p.nonce, "exp": time.Now().Add(time.Hour).Unix()}
		maps.Copy(claims, p.says)
		body, _ := json.Marshal(claims)
		text := encoded([]byte(`{"alg":"RS256","kid":"1"}`)) + "." + encoded(body)
		hash := sha256.Sum256([]byte(text))
		signature, e := rsa.SignPKCS1v15(nil, p.signer, crypto.SHA256, hash[:])
		check(e)
		respond(w, 200, M{"access_token": "x", "token_type": "Bearer", "id_token": text + "." + encoded(signature)})
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	t.Setenv("OIDC_ISSUER", p.URL+"/crm/")
	t.Setenv("OIDC_CLIENT_ID", "crm")
	t.Setenv("OIDC_CLIENT_SECRET", "the-secret")
	discovered.Provider = nil
	t.Cleanup(func() { discovered.Provider = nil })
	return p
}

// visit follows the redirects and returns the page of the CRM that the browser ends up on.
func (c client) visit(path string) string {
	c.Helper()
	res, e := c.c.Get(c.url + path)
	if e != nil {
		c.Fatal(e)
	}
	res.Body.Close()
	u := res.Request.URL
	if u.Host != strings.TrimPrefix(c.url, "http://") {
		c.Fatalf("ended up on %s", u)
	}
	u.Scheme, u.Host = "", ""
	return u.String()
}

func TestSingleSignOn(t *testing.T) {
	srv := isolated(t)
	fresh := func() client { cookies, _ := cookiejar.New(nil); return client{t, srv.URL, &http.Client{Jar: cookies}} }
	admin, secret := fresh(), uid()
	admin.ok("setup", M{"key": os.Getenv("SETUP_KEY"), "workspace": "main", "name": "Admin", "company": "Sample", "email": "admin@example.test", "password": secret})
	if admin.ok("status", M{}).s("sso") != "" {
		t.Fatal("offers a provider that is not configured")
	}
	if res, e := http.Get(srv.URL + "/auth/start"); e != nil || res.StatusCode != 404 {
		t.Fatal("expected 404 without a provider", e)
	}
	p := newIdentityProvider(t)
	t.Setenv("OIDC_NAME", "Example ID")
	if admin.ok("status", M{}).s("sso") != "Example ID" {
		t.Fatal("the sign-in page does not know the provider")
	}
	expect := func(c client, path, page string) {
		t.Helper()
		if got := c.visit(path); got != page {
			t.Fatalf("%v: ended up on %s instead of %s", p.says, got, page)
		}
		if page != "/" {
			c.send(401, "state", M{})
		}
	}

	// An invited member does not need the link or a password. The role comes from the workspace.
	admin.ok("invite", M{"name": "Rep", "team": "Sales", "email": "rep@example.test", "role": "rep"})
	rep := fresh()
	p.says = M{"sub": "7", "email": "Rep@example.test", "email_verified": true, "groups": []string{"admin"}}
	expect(rep, "/auth/start", "/")
	me := rep.ok("state", M{}).m("me")
	if me.s("email") != "rep@example.test" || me.s("role") != "rep" {
		t.Fatal("signed in as", me)
	}
	member := func() M { return match(admin.ok("state", M{}).a("members"), me.s("id")) }
	if member().b("pending") {
		t.Fatal("someone who signed in still counts as invited")
	}
	// From then on the subject counts, not the address.
	p.says = M{"sub": "7", "email": "new@example.test"}
	expect(fresh(), "/auth/start", "/")
	var links int
	check(db.QueryRow("select count(*) from events where action='Identity provider linked' and subject=$1", me.s("id")).Scan(&links))
	if links != 1 {
		t.Fatalf("%d links in the audit log", links)
	}

	for _, says := range []M{
		{"sub": "8", "email": "admin@example.test"},
		{"sub": "8", "email": "admin@example.test", "email_verified": false},
		{"sub": "8", "email_verified": true},
	} {
		p.says = says
		expect(fresh(), "/auth/start", "/#signin=email")
	}
	p.says = M{"sub": "8", "email": "stranger@example.test", "email_verified": true}
	expect(fresh(), "/auth/start", "/#signin=account")

	// The same person can be a member of several workspaces.
	tx, _ := db.Begin()
	other := app{tx: tx, w: "other"}
	other.initialize(M{"name": "Other", "company": "Other", "email": "rep@example.test", "password": secret})
	check(tx.Commit())
	p.says = M{"sub": "7", "email": "rep@example.test", "email_verified": true}
	elsewhere := fresh()
	expect(elsewhere, "/auth/start?workspace=OTHER", "/")
	if elsewhere.ok("state", M{}).m("me").s("role") != "admin" {
		t.Fatal("wrong workspace")
	}
	expect(fresh(), "/auth/start?workspace=missing", "/#signin=account")
	expect(fresh(), "/auth/start?workspace=a.b", "/#signin=account")

	// A new account at the provider replaces the lost one. Disabled members stay out.
	p.says["sub"] = "9"
	expect(fresh(), "/auth/start", "/")
	admin.ok("member", M{"id": me.s("id"), "name": "Rep", "team": "Sales", "active": false, "role": "rep"})
	rep.send(401, "state", M{})
	expect(fresh(), "/auth/start", "/#signin=account")
	admin.ok("member", M{"id": me.s("id"), "name": "Rep", "team": "Sales", "active": true, "role": "rep"})
	admin.ok("login", M{"email": "admin@example.test", "password": secret})
}

func TestSingleSignOnRefusesBadAnswers(t *testing.T) {
	srv := isolated(t)
	fresh := func() client { cookies, _ := cookiejar.New(nil); return client{t, srv.URL, &http.Client{Jar: cookies}} }
	fresh().ok("setup", M{"key": os.Getenv("SETUP_KEY"), "workspace": "main", "name": "Admin", "company": "Sample", "email": "admin@example.test", "password": uid()})
	p := newIdentityProvider(t)
	good := M{"sub": "1", "email": "admin@example.test", "email_verified": true}
	fails := func(name string, c client, path, page string) {
		t.Helper()
		if got := c.visit(path); got != page {
			t.Errorf("%s: ended up on %s", name, got)
		}
		c.send(401, "state", M{})
	}
	for name, change := range map[string]M{
		"nonce":    {"nonce": "other"},
		"audience": {"aud": "another-client"},
		"issuer":   {"iss": "https://example.test/"},
		"expired":  {"exp": time.Now().Add(-time.Hour).Unix()},
		"subject":  {"sub": ""},
	} {
		p.says = maps.Clone(good)
		maps.Copy(p.says, change)
		fails(name, fresh(), "/auth/start", "/#signin=failed")
	}
	p.says = good
	p.signer, _ = rsa.GenerateKey(rand.Reader, 2048)
	fails("signature", fresh(), "/auth/start", "/#signin=failed")
	p.signer = p.key

	// An answer works once, and only in the browser that asked for it.
	c := fresh()
	if got := c.visit("/auth/start"); got != "/" {
		t.Fatalf("ended up on %s", got)
	}
	replay := "/auth/callback?code=the-code&state=" + p.state
	c.ok("logout", M{})
	fails("replay", c, replay, "/#signin=failed")
	fails("another browser", fresh(), replay, "/#signin=failed")
	fails("no answer", fresh(), "/auth/callback", "/#signin=failed")

	p.refuse = "access_denied"
	fails("cancelled", fresh(), "/auth/start", "/")
	p.refuse = "server_error"
	fails("refused", fresh(), "/auth/start", "/#signin=failed")

	p.Close()
	discovered.Provider = nil
	fails("unavailable", fresh(), "/auth/start", "/#signin=failed")
}

func TestSingleSignOnSettings(t *testing.T) {
	for _, x := range []struct {
		issuer, id, secret string
		ok                 bool
	}{{"", "", "", true}, {"https://id.example.test/", "crm", "s", true}, {"http://localhost:9000", "crm", "s", true},
		{"https://id.example.test/", "", "s", false}, {"https://id.example.test/", "crm", "", false}, {"", "crm", "s", false}, {"http://id.example.test/", "crm", "s", false}, {"id.example.test", "crm", "s", false}} {
		t.Setenv("OIDC_ISSUER", x.issuer)
		t.Setenv("OIDC_CLIENT_ID", x.id)
		t.Setenv("OIDC_CLIENT_SECRET", x.secret)
		if e := checkSSO(); (e == nil) != x.ok {
			t.Errorf("%+v: %v", x, e)
		}
	}
}
