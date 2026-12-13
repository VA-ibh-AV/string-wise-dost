package api

import (
	"context"
	"dost/internal/credits"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"dost/internal/jobs"
	"dost/internal/notifier"
	"dost/internal/streaks"
)

// playDay has both friends play once: Vaibhav sends, Rohan answers.
func (e *env) playDay(v, r *http.Client, rID int64) map[string]any {
	e.t.Helper()
	id := e.send(v, twoTruths(rID, 0))
	_, res := e.respond(r, id, 0)
	return res
}

func streakOf(e *env, c *http.Client) map[string]any {
	_, out := e.do(c, "GET", "/api/friends", nil)
	return out["friends"].([]any)[0].(map[string]any)["streak"].(map[string]any)
}

func TestStreaks(t *testing.T) {
	e := newEnv(t)
	e.now = time.Date(2026, 12, 14, 12, 0, 0, 0, notifier.IST) // Monday noon, India time
	v, r, _, rID := e.pair()

	// Only one friend played: the day does not count yet.
	e.send(v, twoTruths(rID, 0))
	if s := streakOf(e, v); s["days"] != 0.0 || s["played_today"] != true || s["today"] != false {
		t.Fatalf("one player: %v", s)
	}
	// Rohan answers: day 1.
	_, res := e.respond(r, 1, 0)
	if s := res["streak"].(map[string]any); s["days"] != 1.0 || s["today"] != true {
		t.Fatalf("day 1: %v", s)
	}
	// Late at night is still the same India day; just after midnight is the next.
	e.now = time.Date(2026, 12, 14, 23, 50, 0, 0, notifier.IST)
	e.playDay(v, r, rID)
	if s := streakOf(e, v); s["days"] != 1.0 {
		t.Fatalf("same day twice: %v", s)
	}
	before := e.credits(v)
	for d := 1; d <= 6; d++ {
		e.now = time.Date(2026, 12, 14+d, 0, 10, 0, 0, notifier.IST)
		// Yesterday still counts until today is played.
		if s := streakOf(e, v); s["days"] != float64(d) || s["today"] != false {
			t.Fatalf("day %d before play: %v", d+1, s)
		}
		e.playDay(v, r, rID)
	}
	if s := streakOf(e, v); s["days"] != 7.0 {
		t.Fatalf("day 7: %v", s)
	}
	// 6 first games of the day, plus the 7-day bonus (sending earns nothing).
	if got, want := e.credits(v)-before, 6*credits.FirstGame+streaks.Bonus; got != want {
		t.Fatalf("credits over the week: +%d, want +%d", got, want)
	}
	var bonuses int
	e.srv.DB.QueryRow(`SELECT COUNT(*) FROM credit_ledger WHERE reason = 'streak'`).Scan(&bonuses)
	if bonuses != 2 {
		t.Fatalf("bonus rows: %d, want 2 (one each)", bonuses)
	}
	_, feed := e.do(v, "GET", "/api/feed", nil)
	found := false
	for _, m := range feed["moments"].([]any) {
		if mm := m.(map[string]any); mm["kind"] == "streak_7" && mm["line"] != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no streak moment in feed")
	}
	// Playing again the same day pays no second bonus.
	e.playDay(v, r, rID)
	e.srv.DB.QueryRow(`SELECT COUNT(*) FROM credit_ledger WHERE reason = 'streak'`).Scan(&bonuses)
	if bonuses != 2 {
		t.Fatalf("bonus paid twice: %d", bonuses)
	}

	// Day 8: only Vaibhav plays. At 8 pm Rohan gets one reminder.
	f := &fakePush{sent: map[string][]notifier.Alert{}, gone: map[string]bool{}}
	e.srv.Notify = &notifier.Notifier{DB: e.srv.DB, Sender: f, Now: func() time.Time { return e.now }}
	for c, ep := range map[*http.Client]string{v: "https://push.example/v", r: "https://push.example/r"} {
		e.do(c, "POST", "/api/push/subscribe", map[string]any{"endpoint": ep, "keys": map[string]string{"p256dh": "k", "auth": "a"}})
	}
	e.now = time.Date(2026, 12, 21, 10, 0, 0, 0, notifier.IST)
	e.send(v, twoTruths(rID, 0))
	f.take("https://push.example/r")
	ctx := context.Background()
	e.now = time.Date(2026, 12, 21, 19, 50, 0, 0, notifier.IST)
	jobs.Streaks(ctx, e.srv.DB, e.srv.Notify, e.now)
	if n := len(f.take("https://push.example/r")); n != 0 {
		t.Fatalf("reminder before 8 pm")
	}
	e.now = time.Date(2026, 12, 21, 20, 5, 0, 0, notifier.IST)
	jobs.Streaks(ctx, e.srv.DB, e.srv.Notify, e.now)
	jobs.Streaks(ctx, e.srv.DB, e.srv.Notify, e.now.Add(15*time.Minute))
	got := f.take("https://push.example/r")
	if len(got) != 1 || got[0].Kind != "streak" || got[0].Title != "🔥 7 din ki streak with Vaibhav" {
		t.Fatalf("reminder: %+v", got)
	}
	if n := len(f.take("https://push.example/v")); n != 0 {
		t.Fatalf("player who played got a reminder")
	}

	// Rohan never plays: next day the streak is over and the feed says so, once.
	e.now = time.Date(2026, 12, 22, 9, 0, 0, 0, notifier.IST)
	jobs.Streaks(ctx, e.srv.DB, e.srv.Notify, e.now)
	jobs.Streaks(ctx, e.srv.DB, e.srv.Notify, e.now.Add(time.Hour))
	if s := streakOf(e, v); s["days"] != 0.0 {
		t.Fatalf("broken streak: %v", s)
	}
	var ended int
	e.srv.DB.QueryRow(`SELECT COUNT(*) FROM moments WHERE kind = 'streak_end'`).Scan(&ended)
	if ended != 1 {
		t.Fatalf("streak end lines: %d", ended)
	}
}

func TestCleanDrawings(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	_, unsent := e.upload(v, pngBytes)
	_, did := e.upload(v, pngBytes)
	id := e.send(v, map[string]any{"game": "scribble", "friend_id": rID, "payload": map[string]any{"prompt_id": firstPrompt(e, v, "scribble", rID), "drawing_id": did}})
	e.respond(r, id, 0)
	_, live := e.upload(v, pngBytes)
	files := func() int {
		entries, _ := os.ReadDir(e.srv.DrawingsDir)
		return len(entries)
	}
	ctx := context.Background()
	// Today nothing is old enough.
	if n, _ := jobs.CleanDrawings(ctx, e.srv.DB, e.srv.DrawingsDir, e.now); n != 0 || files() != 3 {
		t.Fatalf("cleaned %d too early", n)
	}
	// Two days on: only uploads never sent go (both unsent ones).
	if n, _ := jobs.CleanDrawings(ctx, e.srv.DB, e.srv.DrawingsDir, e.now.Add(48*time.Hour)); n != 2 || files() != 1 {
		t.Fatalf("unsent cleanup: %d, files %d", n, files())
	}
	_ = unsent
	_ = live
	// 31 days on: the finished game's drawing goes too, and its URL 404s.
	if n, _ := jobs.CleanDrawings(ctx, e.srv.DB, e.srv.DrawingsDir, e.now.Add(31*24*time.Hour)); n != 1 || files() != 0 {
		t.Fatalf("old cleanup: %d, files %d", n, files())
	}
	if st, _ := e.do(v, "GET", fmt.Sprintf("/api/drawings/%d", did), nil); st != 404 {
		t.Fatalf("cleared drawing: %d", st)
	}
}

func TestChangeAvatar(t *testing.T) {
	e := newEnv(t)
	v, _, _, _ := e.pair()
	if st, out := e.do(v, "PUT", "/api/me/avatar", map[string]any{"avatar": "🦁"}); st != 200 || out["avatar"] != "🦁" {
		t.Fatalf("change: %d %v", st, out)
	}
	if _, me := e.do(v, "GET", "/api/me", nil); me["avatar"] != "🦁" {
		t.Fatalf("not saved: %v", me["avatar"])
	}
	if st, _ := e.do(v, "PUT", "/api/me/avatar", map[string]any{"avatar": "<b>"}); st != 400 {
		t.Fatalf("bad avatar accepted: %d", st)
	}
	if st, out := e.do(v, "PUT", "/api/me/avatar", map[string]any{"avatar": ""}); st != 200 || out["avatar"] != "" {
		t.Fatalf("back to initials: %d %v", st, out)
	}
}
