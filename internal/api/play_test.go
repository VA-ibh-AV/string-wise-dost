package api

import (
	"dost/internal/credits"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// pair sets up two logged-in friends: Vaibhav (inviter) and Rohan.
func (e *env) pair() (vaibhav, rohan *http.Client, vID, rID int64) {
	e.t.Helper()
	vID = e.addUser("Vaibhav", "1234")
	vaibhav = e.login("Vaibhav", "1234")
	code := e.invite(vaibhav)
	rohan = e.client()
	st, out := e.do(rohan, "POST", "/api/signup", signupReq{"Rohan", "1111", "🐯", code})
	if st != 201 {
		e.t.Fatalf("signup: %d %v", st, out)
	}
	rID = int64(out["id"].(float64))
	return
}

func (e *env) credits(c *http.Client) int {
	e.t.Helper()
	_, out := e.do(c, "GET", "/api/me", nil)
	return int(out["credits"].(float64))
}

func twoTruths(friend int64, lie int) map[string]any {
	return map[string]any{
		"game":      "two_truths",
		"friend_id": friend,
		"payload":   map[string]any{"statements": []string{"I have been to Leh on a scooter.", "I can't swim.", "I've never missed a deadline."}},
		"answer":    lie,
	}
}

func TestTwoTruthsFooled(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()

	st, out := e.do(v, "POST", "/api/challenges", twoTruths(rID, 2))
	if st != 201 {
		t.Fatalf("create: %d %v", st, out)
	}
	id := int64(out["id"].(float64))
	// Sending earns nothing; the first game of the day +1.
	if c := e.credits(v); c != credits.FirstGame {
		t.Fatalf("sender credits after send: %d", c)
	}

	// Rohan sees it in his turn list, with the answer hidden.
	_, inbox := e.do(r, "GET", "/api/inbox", nil)
	if n := len(inbox["your_turn"].([]any)); n != 1 {
		t.Fatalf("rohan your_turn: %v", inbox)
	}
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if _, leaked := ch["answer"]; leaked {
		t.Fatalf("answer visible to responder before finishing: %v", ch)
	}
	// Vaibhav sees it as waiting.
	_, inbox = e.do(v, "GET", "/api/inbox", nil)
	if n := len(inbox["waiting"].([]any)); n != 1 {
		t.Fatalf("vaibhav waiting: %v", inbox)
	}

	// Only Rohan can answer.
	if st, _ := e.do(v, "POST", fmt.Sprintf("/api/challenges/%d/respond", id), map[string]any{"response": 1}); st != 403 {
		t.Fatalf("sender answered own challenge: %d", st)
	}
	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/respond", id), map[string]any{"response": 7}); st != 400 {
		t.Fatalf("bad response accepted: %d", st)
	}

	// Rohan picks a true one: Vaibhav fooled him.
	st, res := e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/respond", id), map[string]any{"response": 1})
	if st != 200 || res["won"] != false || res["status"] != "finished" {
		t.Fatalf("respond: %d %v", st, res)
	}
	if res["answer"].(float64) != 2 {
		t.Fatalf("answer not revealed after finish: %v", res)
	}
	cr := res["credits"].(map[string]any)
	// Rohan: first game +1. Vaibhav: first game +1, fooled +3.
	if cr["me"].(float64) != credits.FirstGame || cr["friend"].(float64) != credits.FirstGame+credits.FooledYou {
		t.Fatalf("result credits: %v", cr)
	}
	m := res["moment"].(map[string]any)
	if m["kind"] != "friend_fooled_you" || m["line"] == "" || m["said_by"].(map[string]any)["name"] != "Rohan" {
		t.Fatalf("moment: %v", m)
	}
	if m["caption"] != "Vaibhav fooled you in Two Truths and a Lie" {
		t.Fatalf("caption for rohan: %v", m["caption"])
	}

	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/respond", id), map[string]any{"response": 2}); st != 409 {
		t.Fatalf("double respond: %d", st)
	}

	// Both see the line in their feed; the caption follows the viewer.
	_, feed := e.do(v, "GET", "/api/feed", nil)
	fm := feed["moments"].([]any)[0].(map[string]any)
	if fm["caption"] != "You fooled Rohan in Two Truths and a Lie" {
		t.Fatalf("vaibhav feed caption: %v", fm["caption"])
	}
	// One reaction per player.
	mid := int64(fm["id"].(float64))
	if st, _ := e.do(v, "POST", fmt.Sprintf("/api/moments/%d/react", mid), map[string]any{"kind": "laugh"}); st != 204 {
		t.Fatalf("react: %d", st)
	}
	if st, _ := e.do(v, "POST", fmt.Sprintf("/api/moments/%d/react", mid), map[string]any{"kind": "meh"}); st != 409 {
		t.Fatalf("second react: %d", st)
	}

	// A second game today earns no first-game bonus.
	e.do(v, "POST", "/api/challenges", twoTruths(rID, 0))
	if c := e.credits(v); c != credits.FirstGame+credits.FooledYou {
		t.Fatalf("sender credits after second send: %d", c)
	}
}

func TestTwoTruthsCaught(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	_, out := e.do(v, "POST", "/api/challenges", twoTruths(rID, 0))
	id := int64(out["id"].(float64))
	_, res := e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/respond", id), map[string]any{"response": 0})
	if res["won"] != true {
		t.Fatalf("right guess not a win: %v", res)
	}
	if c := e.credits(r); c != credits.FirstGame+credits.GuessRight {
		t.Fatalf("responder credits: %d", c)
	}
	if m := res["moment"].(map[string]any); m["kind"] != "caught_lie" || m["line"] == "" {
		t.Fatalf("moment: %v", m)
	}
}

func TestChallengeRules(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()

	bad := twoTruths(rID, 0)
	bad["payload"] = map[string]any{"statements": []string{"one", "two"}}
	if st, _ := e.do(v, "POST", "/api/challenges", bad); st != 400 {
		t.Fatalf("2 statements accepted: %d", st)
	}
	long := twoTruths(rID, 0)
	long["payload"] = map[string]any{"statements": []string{string(make([]rune, 121)), "b", "c"}}
	if st, _ := e.do(v, "POST", "/api/challenges", long); st != 400 {
		t.Fatalf("121-char statement accepted: %d", st)
	}

	// Not friends: a third player cannot be challenged.
	stranger := e.addUser("Neha", "2222")
	if st, _ := e.do(v, "POST", "/api/challenges", twoTruths(stranger, 0)); st != 403 {
		t.Fatalf("challenge to a stranger: %d", st)
	}

	// Expiry after 24 hours.
	_, out := e.do(v, "POST", "/api/challenges", twoTruths(rID, 0))
	id := int64(out["id"].(float64))
	e.now = e.now.Add(24*time.Hour + time.Second)
	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/respond", id), map[string]any{"response": 0}); st != 410 {
		t.Fatalf("respond after expiry: %d", st)
	}
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if ch["status"] != "expired" {
		t.Fatalf("status after expiry: %v", ch["status"])
	}
	if m := ch["moment"].(map[string]any); m["kind"] != "expired" || m["line"] == "" {
		t.Fatalf("expired moment: %v", m)
	}
}

func TestInviteWithChallenge(t *testing.T) {
	e := newEnv(t)
	e.addUser("Vaibhav", "1234")
	v := e.login("Vaibhav", "1234")

	body := twoTruths(0, 1)
	delete(body, "friend_id")
	body["invite"] = true
	st, out := e.do(v, "POST", "/api/challenges", body)
	if st != 201 || out["invite_url"] == nil {
		t.Fatalf("invite challenge: %d %v", st, out)
	}
	chID := out["id"].(float64)
	url := out["invite_url"].(string)
	code := url[len(url)-16:]

	_, inv := e.do(e.client(), "GET", "/api/invites/"+code, nil)
	if inv["from"].(map[string]any)["game"] != "two_truths" {
		t.Fatalf("invite check: %v", inv)
	}

	// The timer starts when the friend joins, not when the invite was made.
	e.now = e.now.Add(48 * time.Hour)
	r := e.client()
	st, out = e.do(r, "POST", "/api/signup", signupReq{"Rohan", "1111", "", code})
	if st != 201 || out["challenge_id"] != chID {
		t.Fatalf("signup: %d %v", st, out)
	}
	_, inbox := e.do(r, "GET", "/api/inbox", nil)
	if n := len(inbox["your_turn"].([]any)); n != 1 {
		t.Fatalf("challenge not handed to new friend: %v", inbox)
	}
	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/respond", int64(chID)), map[string]any{"response": 1}); st != 200 {
		t.Fatalf("respond: %d", st)
	}
}

func TestCoupons(t *testing.T) {
	e := newEnv(t)
	v, r, vID, rID := e.pair()

	// Rohan has 0 credits: a cookie is refused, nothing changes.
	if st, out := e.do(r, "POST", "/api/coupons", map[string]any{"friend_id": vID, "reward_id": 1}); st != 409 || out["error"] != "not_enough_credits" {
		t.Fatalf("redeem with 0 credits: %d %v", st, out)
	}
	_, cs := e.do(v, "GET", "/api/coupons", nil)
	if len(cs["i_owe"].([]any)) != 0 {
		t.Fatalf("coupon created despite refusal: %v", cs)
	}

	// Earn: Vaibhav sends (1), Rohan guesses right (4). Not enough for a cookie yet.
	_, out := e.do(v, "POST", "/api/challenges", twoTruths(rID, 0))
	e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/respond", int64(out["id"].(float64))), map[string]any{"response": 0})
	if st, _ := e.do(r, "POST", "/api/coupons", map[string]any{"friend_id": vID, "reward_id": 1}); st != 409 {
		t.Fatalf("cookie after one win: %d", st)
	}
	// Many games later: both have 30.
	e.srv.DB.Exec(`UPDATE users SET credits = 30`)

	// Rohan redeems a cookie from Vaibhav.
	if st, out := e.do(r, "POST", "/api/coupons", map[string]any{"friend_id": vID, "reward_id": 1}); st != 201 {
		t.Fatalf("redeem cookie: %d %v", st, out)
	}
	if c := e.credits(r); c != 30-credits.MinCost {
		t.Fatalf("rohan credits after cookie: %d", c)
	}
	_, cs = e.do(v, "GET", "/api/coupons", nil)
	owe := cs["i_owe"].([]any)
	if len(owe) != 1 || owe[0].(map[string]any)["name"] != "Cookie" {
		t.Fatalf("vaibhav i_owe: %v", cs)
	}
	_, feed := e.do(v, "GET", "/api/feed", nil)
	if l := feed["moments"].([]any)[0].(map[string]any)["line"]; !strings.Contains(l.(string), "Rohan ki cookie") {
		t.Fatalf("coupon line: %v", l)
	}
	cid := int64(owe[0].(map[string]any)["id"].(float64))
	// Only the one who owes can mark it done.
	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/coupons/%d/done", cid), nil); st != 404 {
		t.Fatalf("creditor marked done: %d", st)
	}
	if st, _ := e.do(v, "POST", fmt.Sprintf("/api/coupons/%d/done", cid), nil); st != 204 {
		t.Fatalf("done: %d", st)
	}

	// Vaibhav (30 credits) dares Rohan for 20; Rohan (10) skips for half (10).
	if st, _ := e.do(v, "POST", "/api/coupons", map[string]any{"friend_id": rID, "reward_id": 2, "note": "", "cost": 20}); st != 400 {
		t.Fatalf("empty dare accepted: %d", st)
	}
	if st, _ := e.do(v, "POST", "/api/coupons", map[string]any{"friend_id": rID, "reward_id": 2, "note": "Cheap dare", "cost": 5}); st != 400 {
		t.Fatalf("dare under 20 accepted: %d", st)
	}
	st, out := e.do(v, "POST", "/api/coupons", map[string]any{"friend_id": rID, "reward_id": 2, "note": "Sing in the standup", "cost": 20})
	if st != 201 {
		t.Fatalf("dare: %d %v", st, out)
	}
	dareID := int64(out["id"].(float64))
	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/coupons/%d/skip", dareID), nil); st != 204 {
		t.Fatalf("skip: %d", st)
	}
	if c := e.credits(r); c != 0 {
		t.Fatalf("rohan credits after skip: %d", c)
	}
	if c := e.credits(v); c != 30-20 {
		t.Fatalf("vaibhav credits after dare: %d", c)
	}
	_, hist := e.do(r, "GET", "/api/credits/history", nil)
	if n := len(hist["history"].([]any)); n != 4 { // first game, right guess, redeem, skip
		t.Fatalf("rohan ledger rows: %d", n)
	}
	_, me := e.do(r, "GET", "/api/me", nil)
	if me["credits_week"].(float64) != credits.FirstGame+credits.GuessRight {
		t.Fatalf("credits_week: %v", me["credits_week"])
	}
	_, rw := e.do(r, "GET", fmt.Sprintf("/api/friends/%d/rewards", vID), nil)
	if n := len(rw["rewards"].([]any)); n != 2 {
		t.Fatalf("rewards: %v", rw)
	}
}
