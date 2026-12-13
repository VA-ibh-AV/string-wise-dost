package api

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"dost/internal/notifier"
	"dost/internal/recap"
)

func rpsGame(friend int64, pick string) map[string]any {
	return map[string]any{"game": "rps", "friend_id": friend, "payload": map[string]any{}, "answer": pick}
}

func TestStatsAndRecap(t *testing.T) {
	e, f, v, r, vID, rID := pushEnv(t) // Monday 14 Dec, 11:00 India time
	// Vaibhav wins RPS 3 times, Rohan wins once, one tie.
	for _, picks := range [][2]string{{"rock", "scissors"}, {"paper", "rock"}, {"scissors", "paper"}, {"rock", "paper"}, {"rock", "rock"}} {
		id := e.send(v, rpsGame(rID, picks[0]))
		e.respond(r, id, picks[1])
	}
	// Two Truths: Rohan catches the lie (Rohan +1).
	id := e.send(v, twoTruths(rID, 0))
	e.respond(r, id, 0)
	// Would You Rather: Rohan guesses right; only the guesser scores.
	pid := firstPrompt(e, v, "would_you_rather", rID)
	id = e.send(v, map[string]any{"game": "would_you_rather", "friend_id": rID, "answer": 0, "payload": map[string]any{"prompt_id": pid}})
	e.respond(r, id, 0)

	_, out := e.do(v, "GET", fmt.Sprintf("/api/friends/%d/stats", rID), nil)
	st := out["stats"].(map[string]any)
	total := st["total"].(map[string]any)
	if total["me"] != 3.0 || total["friend"] != 3.0 || total["ties"] != 1.0 || total["played"] != 7.0 {
		t.Fatalf("total: %v", total)
	}
	if st["win_rate"] != 42.0 { // 3 of 7
		t.Fatalf("win rate: %v", st["win_rate"])
	}
	if b := st["best_mine"].(map[string]any); b["game"] != "rps" || b["wins"] != 3.0 || b["played"] != 5.0 {
		t.Fatalf("best game: %v", b)
	}
	if st["best_friend"] != nil { // Rohan won 1 of 5 RPS; the others were played once
		if b := st["best_friend"].(map[string]any); b["game"] != "rps" {
			t.Fatalf("friend best: %v", b)
		}
	}
	if len(out["recent"].([]any)) != 7 {
		t.Fatalf("recent: %d", len(out["recent"].([]any)))
	}
	// Rohan sees the mirror image.
	_, out = e.do(r, "GET", fmt.Sprintf("/api/friends/%d/stats", vID), nil)
	if tot := out["stats"].(map[string]any)["total"].(map[string]any); tot["me"] != 3.0 || tot["friend"] != 3.0 {
		t.Fatalf("rohan total: %v", tot)
	}
	// Only friends can see stats.
	stranger := e.client()
	e.addUser("Stranger", "9999")
	stranger = e.login("Stranger", "9999")
	if st, _ := e.do(stranger, "GET", fmt.Sprintf("/api/friends/%d/stats", rID), nil); st != 403 {
		t.Fatalf("stranger stats: %d", st)
	}

	// Recap: nothing before Sunday 7 pm, then one card and one alert each.
	ctx := context.Background()
	f.take("https://push.example/v")
	f.take("https://push.example/r")
	if n, _ := recap.Send(ctx, e.srv.DB, e.srv.Notify, time.Date(2026, 12, 20, 18, 30, 0, 0, notifier.IST)); n != 0 {
		t.Fatalf("recap before time: %d", n)
	}
	sunday := time.Date(2026, 12, 20, 19, 5, 0, 0, notifier.IST)
	e.now = sunday
	if n, err := recap.Send(ctx, e.srv.DB, e.srv.Notify, sunday); n != 1 || err != nil {
		t.Fatalf("recap: %d %v", n, err)
	}
	if n, _ := recap.Send(ctx, e.srv.DB, e.srv.Notify, sunday.Add(time.Hour)); n != 0 {
		t.Fatalf("recap sent twice")
	}
	got := f.take("https://push.example/v")
	if len(got) != 1 || got[0].Kind != "recap" || !strings.Contains(got[0].Body, "Aap 3 – 3 Rohan · 7 games") {
		t.Fatalf("recap alert: %+v", got)
	}
	_, feed := e.do(v, "GET", "/api/feed", nil)
	m := feed["moments"].([]any)[0].(map[string]any)
	if m["kind"] != "weekly_tie" || !strings.HasPrefix(m["caption"].(string), "📅 This week: You 3 – 3 Rohan · 7 games") || m["line"] == "" {
		t.Fatalf("recap card: %v", m)
	}
	// A quiet week after a busy one: a soft line, no alert.
	next := sunday.AddDate(0, 0, 7)
	e.now = next
	if n, _ := recap.Send(ctx, e.srv.DB, e.srv.Notify, next); n != 1 {
		t.Fatalf("quiet recap: %d", n)
	}
	if n := len(f.take("https://push.example/v")); n != 0 {
		t.Fatalf("alert on a quiet week")
	}
	// Two quiet weeks in a row: nothing.
	if n, _ := recap.Send(ctx, e.srv.DB, e.srv.Notify, next.AddDate(0, 0, 7)); n != 0 {
		t.Fatalf("second quiet recap: %d", n)
	}
}

func TestReactionsAndReplies(t *testing.T) {
	e, f, v, r, _, rID := pushEnv(t)
	id := e.send(v, rpsGame(rID, "rock"))
	// Not before the game is finished.
	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/challenges/%d/react", id), map[string]any{"emoji": "😂"}); st != 409 {
		t.Fatalf("react while waiting: %d", st)
	}
	e.now = e.now.Add(time.Minute) // Vaibhav left the app
	e.respond(r, id, "scissors")
	f.take("https://push.example/v")
	path := fmt.Sprintf("/api/challenges/%d/", id)
	if st, _ := e.do(r, "POST", path+"react", map[string]any{"emoji": "🍕"}); st != 400 {
		t.Fatalf("odd emoji: %d", st)
	}
	st, out := e.do(r, "POST", path+"react", map[string]any{"emoji": "😤"})
	if st != 200 || len(out["reactions"].([]any)) != 1 {
		t.Fatalf("react: %d %v", st, out)
	}
	if got := f.take("https://push.example/v"); len(got) != 1 || !strings.Contains(got[0].Body, "😤") {
		t.Fatalf("react alert: %+v", got)
	}
	// Changing it soon after: one reaction, no second alert.
	e.do(r, "POST", path+"react", map[string]any{"emoji": "😭"})
	_, ch := e.do(v, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	rs := ch["reactions"].([]any)
	if len(rs) != 1 || rs[0].(map[string]any)["emoji"] != "😭" || rs[0].(map[string]any)["mine"] != false {
		t.Fatalf("reactions: %v", rs)
	}
	if n := len(f.take("https://push.example/v")); n != 0 {
		t.Fatalf("alert again within 10 minutes: %d", n)
	}
	// Same emoji again removes it.
	if _, out := e.do(r, "POST", path+"react", map[string]any{"emoji": "😭"}); len(out["reactions"].([]any)) != 0 {
		t.Fatalf("not removed: %v", out)
	}
	// Replies: up to 5 each, 80 characters, own ones can be removed.
	if st, _ := e.do(v, "POST", path+"replies", map[string]any{"text": strings.Repeat("a", 81)}); st != 400 {
		t.Fatalf("long reply: %d", st)
	}
	for i := 0; i < RepliesPerGame; i++ {
		if st, _ := e.do(v, "POST", path+"replies", map[string]any{"text": fmt.Sprintf("GG dost %d", i)}); st != 200 {
			t.Fatalf("reply %d: %d", i, st)
		}
	}
	if st, _ := e.do(v, "POST", path+"replies", map[string]any{"text": "one more"}); st != 409 {
		t.Fatalf("6th reply: %d", st)
	}
	_, ch = e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	reps := ch["replies"].([]any)
	first := reps[0].(map[string]any)
	if len(reps) != 5 || first["text"] != "GG dost 0" || first["mine"] != false {
		t.Fatalf("replies: %v", reps)
	}
	rid := int64(first["id"].(float64))
	if st, _ := e.do(r, "DELETE", fmt.Sprintf("%sreplies/%d", path, rid), nil); st != 404 {
		t.Fatalf("deleted someone else's reply: %d", st)
	}
	if st, out := e.do(v, "DELETE", fmt.Sprintf("%sreplies/%d", path, rid), nil); st != 200 || len(out["replies"].([]any)) != 4 {
		t.Fatalf("delete own: %d", st)
	}
	// Outsiders cannot react.
	e.addUser("Stranger", "9999")
	s := e.login("Stranger", "9999")
	if st, _ := e.do(s, "POST", path+"react", map[string]any{"emoji": "😂"}); st != 404 {
		t.Fatalf("stranger react: %d", st)
	}
}
