package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"dost/internal/db"
)

func init() { bcryptCost = bcrypt.MinCost }

type env struct {
	t   *testing.T
	srv *Server
	ts  *httptest.Server
	now time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, now: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	e.srv = &Server{DB: d, BaseURL: "https://dost.example", DrawingsDir: t.TempDir(), Now: func() time.Time { return e.now }}
	e.ts = httptest.NewServer(e.srv.Handler())
	t.Cleanup(func() { e.ts.Close(); d.Close() })
	return e
}

// client returns an HTTP client with its own cookie jar (one player).
func (e *env) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func (e *env) do(c *http.Client, method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]any{}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (e *env) addUser(name, pin string) int64 {
	e.t.Helper()
	id, err := CreateUser(context.Background(), e.srv.DB, name, pin, "😎", e.now)
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) login(name, pin string) *http.Client {
	e.t.Helper()
	c := e.client()
	if st, out := e.do(c, "POST", "/api/login", loginReq{name, pin}); st != 200 {
		e.t.Fatalf("login %s: %d %v", name, st, out)
	}
	return c
}

func (e *env) invite(c *http.Client) string {
	e.t.Helper()
	st, out := e.do(c, "POST", "/api/invites", nil)
	if st != 201 {
		e.t.Fatalf("create invite: %d %v", st, out)
	}
	if !strings.HasPrefix(out["url"].(string), "https://dost.example/i/") {
		e.t.Fatalf("bad invite url %v", out["url"])
	}
	return out["code"].(string)
}

func TestInviteSignupFriends(t *testing.T) {
	e := newEnv(t)
	e.addUser("Vaibhav", "1234")
	vaibhav := e.login("Vaibhav", "1234")
	code := e.invite(vaibhav)

	// Anyone can check the invite.
	st, out := e.do(e.client(), "GET", "/api/invites/"+code, nil)
	if st != 200 || out["from"].(map[string]any)["name"] != "Vaibhav" {
		t.Fatalf("check invite: %d %v", st, out)
	}

	// Bad input is refused before the invite is used.
	rohan := e.client()
	for _, tc := range []struct {
		req  signupReq
		want string
	}{
		{signupReq{"R", "1111", "🐯", code}, "bad_name"},
		{signupReq{"Rohan", "12a4", "🐯", code}, "bad_pin"},
		{signupReq{"Rohan", "1111", "R", code}, "bad_avatar"},
		{signupReq{"vaibhav", "1111", "🐯", code}, "name_taken"},
	} {
		if _, out := e.do(rohan, "POST", "/api/signup", tc.req); out["error"] != tc.want {
			t.Fatalf("signup %+v: got %v, want %s", tc.req, out, tc.want)
		}
	}

	if st, out := e.do(rohan, "POST", "/api/signup", signupReq{"Rohan", "1111", "🐯", code}); st != 201 {
		t.Fatalf("signup: %d %v", st, out)
	}

	// The new player is logged in and friends with the inviter.
	st, out = e.do(rohan, "GET", "/api/me", nil)
	if st != 200 || out["name"] != "Rohan" || out["tutorial_done"] != false {
		t.Fatalf("me: %d %v", st, out)
	}
	_, out = e.do(rohan, "GET", "/api/friends", nil)
	if fs := out["friends"].([]any); len(fs) != 1 || fs[0].(map[string]any)["name"] != "Vaibhav" {
		t.Fatalf("rohan friends: %v", out)
	}
	_, out = e.do(vaibhav, "GET", "/api/friends", nil)
	if fs := out["friends"].([]any); len(fs) != 1 || fs[0].(map[string]any)["name"] != "Rohan" {
		t.Fatalf("vaibhav friends: %v", out)
	}

	// The code works only once.
	if st, out := e.do(e.client(), "GET", "/api/invites/"+code, nil); st != 410 || out["error"] != "invite_used" {
		t.Fatalf("reused invite check: %d %v", st, out)
	}
	if st, out := e.do(e.client(), "POST", "/api/signup", signupReq{"Neha", "2222", "🦋", code}); st != 410 || out["error"] != "invite_used" {
		t.Fatalf("reused invite signup: %d %v", st, out)
	}
	// Neha's failed signup left no player behind.
	if st, _ := e.do(e.client(), "POST", "/api/login", loginReq{"Neha", "2222"}); st != 401 {
		t.Fatalf("neha exists after failed signup: %d", st)
	}
}

func TestInviteExpires(t *testing.T) {
	e := newEnv(t)
	e.addUser("Vaibhav", "1234")
	code := e.invite(e.login("Vaibhav", "1234"))

	e.now = e.now.Add(inviteLife + time.Second)
	if st, out := e.do(e.client(), "GET", "/api/invites/"+code, nil); st != 410 || out["error"] != "invite_expired" {
		t.Fatalf("expired check: %d %v", st, out)
	}
	if st, out := e.do(e.client(), "POST", "/api/signup", signupReq{"Rohan", "1111", "🐯", code}); st != 410 {
		t.Fatalf("expired signup: %d %v", st, out)
	}
	if st, _ := e.do(e.client(), "GET", "/api/invites/nope", nil); st != 404 {
		t.Fatalf("unknown code: %d", st)
	}
}

func TestPINLock(t *testing.T) {
	e := newEnv(t)
	e.addUser("Vaibhav", "1234")
	c := e.client()

	for i := 1; i < maxBadPINs; i++ {
		if st, out := e.do(c, "POST", "/api/login", loginReq{"Vaibhav", "0000"}); st != 401 || out["error"] != "wrong_pin" {
			t.Fatalf("wrong pin %d: %d %v", i, st, out)
		}
	}
	if st, out := e.do(c, "POST", "/api/login", loginReq{"Vaibhav", "0000"}); st != http.StatusLocked {
		t.Fatalf("fifth wrong pin: %d %v", st, out)
	}
	// Even the right PIN is refused while locked.
	if st, _ := e.do(c, "POST", "/api/login", loginReq{"Vaibhav", "1234"}); st != http.StatusLocked {
		t.Fatalf("right pin while locked: %d", st)
	}
	e.now = e.now.Add(lockTime + time.Second)
	if st, _ := e.do(c, "POST", "/api/login", loginReq{"Vaibhav", "1234"}); st != 200 {
		t.Fatalf("login after lock: %d", st)
	}
	// Unknown names get the same answer as a wrong PIN.
	if st, out := e.do(c, "POST", "/api/login", loginReq{"Nobody", "1234"}); st != 401 || out["error"] != "wrong_pin" {
		t.Fatalf("unknown name: %d %v", st, out)
	}
}

func TestSessionExpiryAndLogout(t *testing.T) {
	e := newEnv(t)
	e.addUser("Vaibhav", "1234")
	c := e.login("Vaibhav", "1234")

	if st, _ := e.do(c, "GET", "/api/me", nil); st != 200 {
		t.Fatalf("me: %d", st)
	}
	if st, _ := e.do(c, "POST", "/api/logout", nil); st != 204 {
		t.Fatalf("logout: %d", st)
	}
	if st, _ := e.do(c, "GET", "/api/me", nil); st != 401 {
		t.Fatalf("me after logout: %d", st)
	}

	c = e.login("Vaibhav", "1234")
	e.now = e.now.Add(sessionLife + time.Second)
	if st, _ := e.do(c, "GET", "/api/me", nil); st != 401 {
		t.Fatalf("me after expiry: %d", st)
	}
	if st, _ := e.do(e.client(), "GET", "/api/me", nil); st != 401 {
		t.Fatalf("me without cookie: %d", st)
	}
}

func TestSeen(t *testing.T) {
	e := newEnv(t)
	e.addUser("Vaibhav", "1234")
	c := e.login("Vaibhav", "1234")

	if st, _ := e.do(c, "POST", "/api/me/seen", seenReq{Tutorial: true}); st != 204 {
		t.Fatalf("seen tutorial: %d", st)
	}
	for i := 0; i < 2; i++ { // marking twice stores it once
		if st, _ := e.do(c, "POST", "/api/me/seen", seenReq{Guide: "scribble"}); st != 204 {
			t.Fatalf("seen guide: %d", st)
		}
	}
	if st, _ := e.do(c, "POST", "/api/me/seen", seenReq{Guide: "chess"}); st != 400 {
		t.Fatalf("unknown game: %d", st)
	}
	if st, _ := e.do(c, "POST", "/api/me/seen", seenReq{Guide: "pack_tip"}); st != 204 {
		t.Fatalf("pack tip: %d", st)
	}
	for _, tour := range []string{"tour_turn", "tour_result", "tour_home"} {
		if st, _ := e.do(c, "POST", "/api/me/seen", seenReq{Guide: tour}); st != 204 {
			t.Fatalf("%s: %d", tour, st)
		}
	}
	_, out := e.do(c, "GET", "/api/me", nil)
	if out["tutorial_done"] != true || len(out["guides_seen"].([]any)) != 5 {
		t.Fatalf("me: %v", out)
	}
}

func TestCrossSiteRefused(t *testing.T) {
	e := newEnv(t)
	e.addUser("Vaibhav", "1234")
	for _, h := range []map[string]string{
		{"Origin": "https://evil.example"},
		{"Sec-Fetch-Site": "cross-site"},
	} {
		body := strings.NewReader(`{"name":"Vaibhav","pin":"1234"}`)
		req, _ := http.NewRequest("POST", e.ts.URL+"/api/login", body)
		for k, v := range h {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Fatalf("headers %v: got %d, want 403", h, resp.StatusCode)
		}
	}
}
