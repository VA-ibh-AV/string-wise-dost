package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"dost/internal/notifier"
)

// fakePush records alerts by endpoint instead of sending them.
type fakePush struct {
	mu   sync.Mutex
	sent map[string][]notifier.Alert
	gone map[string]bool
}

func (f *fakePush) Send(_ context.Context, s notifier.Subscription, payload []byte) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone[s.Endpoint] {
		return true, nil
	}
	var a notifier.Alert
	json.Unmarshal(payload, &a)
	f.sent[s.Endpoint] = append(f.sent[s.Endpoint], a)
	return false, nil
}

func (f *fakePush) take(endpoint string) []notifier.Alert {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sent[endpoint]
	f.sent[endpoint] = nil
	return out
}

// pushEnv: two friends, each with one subscribed phone. Time is a
// Monday at 11:00 IST (outside quiet hours).
func pushEnv(t *testing.T) (*env, *fakePush, *http.Client, *http.Client, int64, int64) {
	e := newEnv(t)
	e.now = time.Date(2026, 12, 14, 11, 0, 0, 0, notifier.IST)
	f := &fakePush{sent: map[string][]notifier.Alert{}, gone: map[string]bool{}}
	e.srv.Notify = &notifier.Notifier{DB: e.srv.DB, Sender: f, Now: func() time.Time { return e.now }}
	e.srv.VAPIDPublic = "test-key"
	v, r, vID, rID := e.pair()
	for c, ep := range map[*http.Client]string{v: "https://push.example/v", r: "https://push.example/r"} {
		sub := map[string]any{"endpoint": ep, "keys": map[string]string{"p256dh": "k", "auth": "a"}}
		if st, out := e.do(c, "POST", "/api/push/subscribe", sub); st != 204 {
			t.Fatalf("subscribe: %d %v", st, out)
		}
	}
	e.now = e.now.Add(time.Minute) // both have left the app
	return e, f, v, r, vID, rID
}

func TestAlertsForAGame(t *testing.T) {
	e, f, v, r, _, rID := pushEnv(t)
	id := e.send(v, twoTruths(rID, 2))
	got := f.take("https://push.example/r")
	if len(got) != 1 || got[0].Kind != "your_turn" || got[0].Title != "Vaibhav sent Two Truths and a Lie" || got[0].URL != fmt.Sprintf("/c/%d", id) {
		t.Fatalf("your turn alert: %+v", got)
	}
	if n := len(f.take("https://push.example/v")); n != 0 {
		t.Fatalf("sender alerted about own challenge")
	}
	e.now = e.now.Add(time.Minute) // Vaibhav closed the app
	e.respond(r, id, 1)            // Rohan is fooled
	got = f.take("https://push.example/v")
	if len(got) != 1 || got[0].Kind != "result" || got[0].Title != "Two Truths and a Lie with Rohan: you won" || got[0].Body == "" {
		t.Fatalf("result alert: %+v", got)
	}
}

// A player with the app open sees the change there: no push.
func TestNoAlertWhileInApp(t *testing.T) {
	e, f, v, r, _, rID := pushEnv(t)
	e.do(r, "GET", "/api/inbox", nil) // Rohan's app polls
	e.send(v, twoTruths(rID, 0))
	if n := len(f.take("https://push.example/r")); n != 0 {
		t.Fatalf("alerted a player who is in the app")
	}
	e.now = e.now.Add(notifier.ActiveWindow)
	e.send(v, twoTruths(rID, 0))
	if n := len(f.take("https://push.example/r")); n != 1 {
		t.Fatalf("no alert after the player left: %d", n)
	}
}

func TestWouldYouRatherAnswerButtons(t *testing.T) {
	e, f, v, _, _, rID := pushEnv(t)
	pid := firstPrompt(e, v, "would_you_rather", rID)
	id := e.send(v, map[string]any{"game": "would_you_rather", "friend_id": rID, "answer": 0, "payload": map[string]any{"prompt_id": pid}})
	a := f.take("https://push.example/r")[0]
	if a.Answer == nil || a.Answer.ChallengeID != id || len(a.Actions) != 2 || a.Actions[1].Action != "1" {
		t.Fatalf("buttons: %+v", a)
	}
}

func TestQuietHoursAndLimit(t *testing.T) {
	e, f, v, r, _, rID := pushEnv(t)
	// No quiet hours by default; Rohan sets them (hidden in the app for now).
	e.do(r, "PUT", "/api/me/notifications", map[string]any{"quiet_start": "22:00", "quiet_end": "08:00"})
	e.now = e.now.Add(time.Minute)
	// Turning an alert type off drops it.
	e.do(v, "PUT", "/api/me/notifications", map[string]any{"off": map[string]bool{"approval": true}, "quiet_start": "22:00", "quiet_end": "08:00", "weekends": true})
	_, set := e.do(v, "GET", "/api/me/notifications", nil)
	if set["off"].(map[string]any)["approval"] != true || set["devices"] != 1.0 || set["enabled"] != true {
		t.Fatalf("settings: %v", set)
	}
	if st, _ := e.do(v, "PUT", "/api/me/notifications", map[string]any{"quiet_start": "25:00"}); st != 400 {
		t.Fatalf("bad time accepted")
	}

	// One more challenge than the limit: the last one waits.
	for i := 0; i < notifier.MaxPerHour+1; i++ {
		e.send(v, twoTruths(rID, 0))
	}
	if n := len(f.take("https://push.example/r")); n != notifier.MaxPerHour {
		t.Fatalf("sent %d alerts, want %d", n, notifier.MaxPerHour)
	}
	// At night everything waits.
	e.now = time.Date(2026, 12, 14, 23, 0, 0, 0, notifier.IST)
	e.send(v, twoTruths(rID, 0))
	e.srv.Notify.Flush(context.Background())
	if n := len(f.take("https://push.example/r")); n != 0 {
		t.Fatalf("alert during quiet hours")
	}
	// Morning: one summary of the 2 waiting.
	e.now = time.Date(2026, 12, 15, 8, 30, 0, 0, notifier.IST)
	e.srv.Notify.Flush(context.Background())
	got := f.take("https://push.example/r")
	if len(got) != 1 || got[0].Title != "2 things waiting on Dost" {
		t.Fatalf("summary: %+v", got)
	}
}

func TestDeadSubscriptionDeleted(t *testing.T) {
	e, f, v, _, _, rID := pushEnv(t)
	f.gone["https://push.example/r"] = true
	e.send(v, twoTruths(rID, 0))
	var n int
	e.srv.DB.QueryRow(`SELECT COUNT(*) FROM push_subscriptions WHERE endpoint = 'https://push.example/r'`).Scan(&n)
	if n != 0 {
		t.Fatalf("dead subscription kept")
	}
}

func TestNudge(t *testing.T) {
	e, f, v, r, _, rID := pushEnv(t)
	id := e.send(v, twoTruths(rID, 0))
	f.take("https://push.example/r")
	path := fmt.Sprintf("/api/challenges/%d/nudge", id)
	if st, _ := e.do(r, "POST", path, nil); st != 409 {
		t.Fatalf("nudged on own turn: %d", st)
	}
	if st, _ := e.do(v, "POST", path, nil); st != 204 {
		t.Fatalf("nudge: %d", st)
	}
	got := f.take("https://push.example/r")
	if len(got) != 1 || got[0].Kind != "nudge" || got[0].Title != "Vaibhav nudged you" || got[0].Body == "" {
		t.Fatalf("nudge alert: %+v", got)
	}
	if st, _ := e.do(v, "POST", path, nil); st != 429 {
		t.Fatalf("second nudge: %d", st)
	}
	e.now = e.now.Add(NudgeGap)
	if st, _ := e.do(v, "POST", path, nil); st != 204 {
		t.Fatalf("nudge after 6 hours: %d", st)
	}
}

func TestRewardAndCouponAlerts(t *testing.T) {
	e, f, v, r, vID, rID := pushEnv(t)
	e.do(v, "POST", fmt.Sprintf("/api/friends/%d/rewards", rID), map[string]any{"name": "Samosa run", "cost": 25})
	if st, _ := e.do(v, "POST", fmt.Sprintf("/api/friends/%d/rewards", rID), map[string]any{"name": "Chai", "cost": 10}); st != 400 {
		t.Fatalf("reward under 20 accepted: %d", st)
	}
	if got := f.take("https://push.example/r"); len(got) != 1 || got[0].Kind != "approval" {
		t.Fatalf("approval alert: %+v", got)
	}
	// Rohan earns credits, then redeems a cookie: Vaibhav owes it.
	id := e.send(v, twoTruths(rID, 2))
	e.respond(r, id, 2)
	e.srv.DB.Exec(`UPDATE users SET credits = 30`)
	f.take("https://push.example/v")
	if st, out := e.do(r, "POST", "/api/coupons", map[string]any{"friend_id": vID, "reward_id": 1}); st != 201 {
		t.Fatalf("redeem: %d %v", st, out)
	}
	got := f.take("https://push.example/v")
	if len(got) != 1 || got[0].Kind != "coupon" || got[0].Title != "You owe Rohan a cookie" {
		t.Fatalf("coupon alert: %+v", got)
	}
}
