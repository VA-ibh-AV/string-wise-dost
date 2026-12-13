package api

import (
	"dost/internal/credits"
	"fmt"
	"net/http"
	"testing"
)

func (e *env) respond(c *http.Client, id int64, response any) (int, map[string]any) {
	e.t.Helper()
	return e.do(c, "POST", fmt.Sprintf("/api/challenges/%d/respond", id), map[string]any{"response": response})
}

func (e *env) send(c *http.Client, body map[string]any) int64 {
	e.t.Helper()
	st, out := e.do(c, "POST", "/api/challenges", body)
	if st != 201 {
		e.t.Fatalf("create %v: %d %v", body["game"], st, out)
	}
	return int64(out["id"].(float64))
}

func TestPromptsAndWouldYouRather(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()

	_, out := e.do(v, "GET", fmt.Sprintf("/api/prompts?game=would_you_rather&friend=%d", rID), nil)
	ps := out["prompts"].([]any)
	if len(ps) != 3 {
		t.Fatalf("prompts: %v", out)
	}
	p := ps[0].(map[string]any)
	pid := int64(p["id"].(float64))

	// The sender names the prompt; edited text is ignored.
	id := e.send(v, map[string]any{
		"game": "would_you_rather", "friend_id": rID, "answer": 1,
		"payload": map[string]any{"prompt_id": pid, "question": "edited", "options": []string{"a", "b"}},
	})
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	pl := ch["payload"].(map[string]any)
	if pl["question"] != p["question"] {
		t.Fatalf("deck question changed: %v vs %v", pl, p)
	}
	if _, leaked := ch["answer"]; leaked {
		t.Fatalf("answer leaked: %v", ch)
	}

	// A played prompt is not offered again while unseen ones remain.
	for i := 0; i < 5; i++ {
		_, out = e.do(v, "GET", fmt.Sprintf("/api/prompts?game=would_you_rather&friend=%d", rID), nil)
		for _, q := range out["prompts"].([]any) {
			if int64(q.(map[string]any)["id"].(float64)) == pid {
				t.Fatalf("seen prompt offered again")
			}
		}
	}

	// Right guess: both win, responder +10.
	before := e.credits(r)
	st, res := e.respond(r, id, 1)
	if st != 200 || res["result"] != "won" {
		t.Fatalf("respond: %d %v", st, res)
	}
	// First game of the day +1, right guess +3.
	if got := e.credits(r) - before; got != credits.FirstGame+credits.GuessRight {
		t.Fatalf("responder earned %d", got)
	}
	_, ch = e.do(v, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if ch["result"] != "won" {
		t.Fatalf("sender result: %v", ch["result"])
	}
	m := ch["moment"].(map[string]any)
	if m["kind"] != "right_answer" || m["caption"] != "Rohan knew your answer in Would You Rather" {
		t.Fatalf("moment: %v", m)
	}
}

func TestKnowMeWritten(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	bad := []map[string]any{
		{"question": "Fav colour?", "options": []string{"Red", "Blue", "Green"}},        // 3 options
		{"question": "Fav colour?", "options": []string{"Red", "red", "Green", "Blue"}}, // duplicate
		{"question": "", "options": []string{"Red", "Blue", "Green", "Pink"}},           // empty
	}
	for _, p := range bad {
		if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "know_me", "friend_id": rID, "payload": p, "answer": 0}); st != 400 {
			t.Fatalf("bad know_me accepted: %v", p)
		}
	}
	id := e.send(v, map[string]any{
		"game": "know_me", "friend_id": rID, "answer": 2,
		"payload": map[string]any{"question": "Fav colour?", "options": []string{"Red", "Blue", "Green", "Pink"}},
	})
	senderBefore := e.credits(v)
	st, res := e.respond(r, id, 0)
	if st != 200 || res["result"] != "lost" {
		t.Fatalf("respond: %d %v", st, res)
	}
	if e.credits(v) != senderBefore {
		t.Fatalf("sender earned on a wrong guess")
	}
	if m := res["moment"].(map[string]any); m["kind"] != "wrong_answer" || m["said_by"] != nil {
		t.Fatalf("moment: %v", m)
	}
}

func TestRPS(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	rps := func(pick string) map[string]any {
		return map[string]any{"game": "rps", "friend_id": rID, "payload": map[string]any{}, "answer": pick}
	}
	if st, _ := e.do(v, "POST", "/api/challenges", rps("lizard")); st != 400 {
		t.Fatalf("bad pick accepted")
	}

	// Sender wins: +10.
	id := e.send(v, rps("rock"))
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if _, leaked := ch["answer"]; leaked {
		t.Fatalf("rps pick leaked: %v", ch)
	}
	vBefore := e.credits(v)
	st, res := e.respond(r, id, "scissors")
	if st != 200 || res["result"] != "lost" {
		t.Fatalf("respond: %d %v", st, res)
	}
	if got := e.credits(v) - vBefore; got != credits.WinH2H {
		t.Fatalf("winner earned %d", got)
	}
	if m := res["moment"].(map[string]any); m["kind"] != "h2h_loss" || m["caption"] != "You lost Rock Paper Scissors" {
		t.Fatalf("moment: %v", m)
	}

	// Tie: +1 each.
	id = e.send(v, rps("paper"))
	vBefore, rBefore := e.credits(v), e.credits(r)
	st, res = e.respond(r, id, "paper")
	if st != 200 || res["result"] != "tie" {
		t.Fatalf("tie: %d %v", st, res)
	}
	if dv, dr := e.credits(v)-vBefore, e.credits(r)-rBefore; dv != credits.TieH2H || dr != credits.TieH2H {
		t.Fatalf("tie credits: %d %d", dv, dr)
	}
	// Tiles count the whole challenge: just the tie (not the first game today).
	if c := res["credits"].(map[string]any); c["me"] != float64(credits.TieH2H) || c["friend"] != float64(credits.TieH2H) {
		t.Fatalf("tie tiles: %v", c)
	}
}

func TestCustomRewards(t *testing.T) {
	e := newEnv(t)
	v, r, vID, rID := e.pair()
	path := func(f string, a ...any) string { return fmt.Sprintf(f, a...) }

	if st, _ := e.do(v, "POST", path("/api/friends/%d/rewards", rID), map[string]any{"name": "", "cost": 5}); st != 400 {
		t.Fatalf("empty name accepted")
	}
	if st, _ := e.do(v, "POST", path("/api/friends/%d/rewards", rID), map[string]any{"name": "Samosa run", "cost": 0}); st != 400 {
		t.Fatalf("zero cost accepted")
	}
	_, out := e.do(v, "POST", path("/api/friends/%d/rewards", rID), map[string]any{"name": "Samosa run", "cost": 25})
	id := int64(out["id"].(float64))

	// Rohan sees the request in his inbox; Vaibhav cannot approve his own.
	_, inbox := e.do(r, "GET", "/api/inbox", nil)
	reqs := inbox["reward_requests"].([]any)
	if len(reqs) != 1 || reqs[0].(map[string]any)["mine"] != false || reqs[0].(map[string]any)["type"] != "new" {
		t.Fatalf("requests: %v", reqs)
	}
	if st, _ := e.do(v, "POST", path("/api/rewards/%d/approve", id), nil); st != 403 {
		t.Fatalf("self-approve: %d", st)
	}
	// Not redeemable before approval.
	if st, _ := e.do(r, "POST", "/api/coupons", map[string]any{"friend_id": vID, "reward_id": id}); st != 404 {
		t.Fatalf("redeemed a proposed reward: %d", st)
	}
	if st, _ := e.do(r, "POST", path("/api/rewards/%d/approve", id), nil); st != 204 {
		t.Fatalf("approve: %d", st)
	}
	_, list := e.do(v, "GET", path("/api/friends/%d/rewards", rID), nil)
	if n := len(list["rewards"].([]any)); n != 3 {
		t.Fatalf("rewards after approve: %v", list)
	}

	// Cost change: a new row replaces the old one once approved.
	_, out = e.do(r, "POST", path("/api/rewards/%d/change", id), map[string]any{"cost": 30})
	changeID := int64(out["id"].(float64))
	if st, _ := e.do(r, "POST", path("/api/rewards/%d/remove", id), nil); st != 409 {
		t.Fatalf("second request on a pending reward: %d", st)
	}
	if st, _ := e.do(v, "POST", path("/api/rewards/%d/approve", changeID), nil); st != 204 {
		t.Fatalf("approve change: %d", st)
	}
	_, list = e.do(v, "GET", path("/api/friends/%d/rewards", rID), nil)
	var found bool
	for _, x := range list["rewards"].([]any) {
		rw := x.(map[string]any)
		if rw["name"] == "Samosa run" {
			found = rw["cost"] == 30.0 && int64(rw["id"].(float64)) == changeID
		}
	}
	if !found {
		t.Fatalf("cost change not applied: %v", list)
	}

	// Removal, rejected: it stays. Then approved: it goes.
	e.do(v, "POST", path("/api/rewards/%d/remove", changeID), nil)
	if st, _ := e.do(r, "POST", path("/api/rewards/%d/reject", changeID), nil); st != 204 {
		t.Fatalf("reject removal: %d", st)
	}
	e.do(v, "POST", path("/api/rewards/%d/remove", changeID), nil)
	e.do(r, "POST", path("/api/rewards/%d/approve", changeID), nil)
	_, list = e.do(v, "GET", path("/api/friends/%d/rewards", rID), nil)
	if n := len(list["rewards"].([]any)); n != 2 {
		t.Fatalf("removal not applied: %v", list)
	}

	// A rejected new reward adds the "rejected" dost line.
	_, out = e.do(v, "POST", path("/api/friends/%d/rewards", rID), map[string]any{"name": "Get up", "cost": 40})
	e.do(r, "POST", path("/api/rewards/%d/reject", int64(out["id"].(float64))), nil)
	_, feed := e.do(v, "GET", "/api/feed", nil)
	m := feed["moments"].([]any)[0].(map[string]any)
	if m["kind"] != "rejected" || m["caption"] != "Rohan turned down your reward: Get up" {
		t.Fatalf("rejected moment: %v", m)
	}
}
