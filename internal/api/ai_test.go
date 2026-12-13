package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"dost/internal/ai"
	"dost/internal/content"
	"dost/internal/jobs"
)

// fakeAI replies with canned items. It reads the requested count and
// the theme out of the prompt, and can be told to fail.
type fakeAI struct {
	mu      sync.Mutex
	calls   int
	fail    int // fail this many calls first
	prompts []string
	reply   func(prompt string) any
}

func (f *fakeAI) Generate(_ context.Context, prompt string, _ map[string]any) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.prompts = append(f.prompts, prompt)
	if f.fail > 0 {
		f.fail--
		return nil, ai.ErrAI
	}
	return json.Marshal(f.reply(prompt))
}

// items makes n distinct items in the right shape for the prompt's game.
func items(prompt string, n int, prefix string) map[string]any {
	var out []map[string]any
	for i := 0; i < n; i++ {
		text := fmt.Sprintf("%s thing q%c%c", prefix, 'a'+i/26, 'a'+i%26)
		it := map[string]any{"text": text}
		switch {
		case strings.Contains(prompt, "would you rather"):
			it["text"] = text + " or not?"
			it["options"] = []string{"Yes " + text, "No " + text}
		case strings.Contains(prompt, "how well do you know me"):
			it["text"] = text + " for me?"
			it["options"] = []string{"A", "B", "C", "D"}
		}
		out = append(out, it)
	}
	return map[string]any{"items": out}
}

func TestCheckItems(t *testing.T) {
	s, _ := content.SpecFor("would_you_rather", "")
	seen := map[string]bool{content.Norm("Chai or coffee?"): true}
	got := content.CheckItems(s, []content.Item{
		{Text: "Chai or coffee?", Options: []string{"Chai", "Coffee"}},              // already saved
		{Text: "  Mountains   or beach? ", Options: []string{"Mountains", "Beach"}}, // kept, spaces cleaned
		{Text: "MOUNTAINS or beach!", Options: []string{"M", "B"}},                  // repeat after normalising
		{Text: "Rain or sun?", Options: []string{"Rain"}},                           // wrong option count
		{Text: "Dogs or cats?", Options: []string{"Same", "same"}},                  // duplicate options
		{Text: "Get drunk or sleep?", Options: []string{"Drunk", "Sleep"}},          // blocked word
		{Text: "Tea?", Options: []string{"Yes", "No"}},                              // too short
	}, seen)
	if len(got) != 1 || got[0].Text != "Mountains or beach?" {
		t.Fatalf("checked: %+v", got)
	}
	w, _ := content.SpecFor("scribble", "")
	if got := content.CheckItems(w, []content.Item{{Text: "Kite"}, {Text: "7 wonders"}, {Text: "Mango", Options: []string{"x"}}}, map[string]bool{}); len(got) != 1 {
		t.Fatalf("scribble checks: %+v", got)
	}
}

func TestRefill(t *testing.T) {
	e := newEnv(t)
	e.pair()
	f := &fakeAI{reply: func(p string) any { return items(p, 50, "ai") }}
	ctx := context.Background()
	// Every starter list but Scribble (63 words), the two movie lists
	// (97 and 80 titles) and the quiz decks (64 and 56) is under 50 items.
	if err := jobs.AIContent(ctx, e.srv.DB, f, e.now); err != nil {
		t.Fatal(err)
	}
	// The refills plus the weekly lines.
	if f.calls != len(content.Specs)-4 {
		t.Fatalf("AI calls: %d", f.calls)
	}
	var n int
	e.srv.DB.QueryRow(`SELECT COUNT(*) FROM prompts WHERE game = 'emoji_guess' AND group_tag = 'song' AND source = 'ai'`).Scan(&n)
	if n != 50 {
		t.Fatalf("songs saved: %d", n)
	}
	// Now every list has 50+ unseen items and lines are fresh: no calls.
	f.calls = 0
	jobs.AIContent(ctx, e.srv.DB, f, e.now.Add(time.Hour))
	if f.calls != 0 {
		t.Fatalf("refilled again: %d calls", f.calls)
	}
	// The same batch again is all repeats: nothing new is saved.
	s, _ := content.SpecFor("emoji_guess", "song")
	if got, _ := content.RefillSpec(ctx, e.srv.DB, f, s, e.now); got != 0 {
		t.Fatalf("saved repeats: %d", got)
	}
}

func TestRefillBudget(t *testing.T) {
	e := newEnv(t)
	f := &fakeAI{fail: 100, reply: func(p string) any { return nil }}
	for i := 0; i < 30; i++ {
		jobs.AIContent(context.Background(), e.srv.DB, f, e.now)
	}
	if f.calls != content.DailyAICalls {
		t.Fatalf("AI calls in a day: %d, want %d", f.calls, content.DailyAICalls)
	}
}

func TestFreshLines(t *testing.T) {
	e := newEnv(t)
	f := &fakeAI{reply: func(string) any {
		return map[string]any{"lines": []map[string]string{
			{"moment": "drawing_fail", "text": "{sender} ne kya banaya, bhagwan jaane"}, // allowed blank
			{"moment": "drawing_fail", "text": "{friend} bhi confuse hai"},              // blank not used there
			{"moment": "tie", "text": "Barabar ki takkar, dost!"},
			{"moment": "tie", "text": "Barabar ki takkar, dost"},         // repeat
			{"moment": "tie", "text": strings.Repeat("Bahut lamba ", 6)}, // too long
			{"moment": "made_up", "text": "Who am I"},                    // unknown moment
		}}
	}}
	n, err := content.FreshLines(context.Background(), e.srv.DB, f, e.now)
	if err != nil || n != 2 {
		t.Fatalf("saved %d lines, err %v", n, err)
	}
	if !strings.Contains(f.prompts[0], "Aapki baari hai") {
		t.Fatalf("current lines not used as examples")
	}
	if due, _ := content.LinesDue(context.Background(), e.srv.DB, e.now.Add(6*24*time.Hour)); due {
		t.Fatalf("lines due again within a week")
	}
}

func TestThemePack(t *testing.T) {
	e := newEnv(t)
	v, r, vID, rID := e.pair()
	f := &fakeAI{reply: func(p string) any { return items(p, 30, "cricket") }}
	e.srv.AI, e.srv.SyncAI = f, true
	path := fmt.Sprintf("/api/friends/%d/packs", rID)

	if st, _ := e.do(v, "POST", path, map[string]any{"game": "two_truths", "theme": "90s cricket"}); st != 400 {
		t.Fatalf("pack for a game without decks: %d", st)
	}
	if st, _ := e.do(v, "POST", path, map[string]any{"game": "scribble", "theme": strings.Repeat("x", MaxTheme+1)}); st != 400 {
		t.Fatalf("long theme accepted: %d", st)
	}
	st, out := e.do(v, "POST", path, map[string]any{"game": "scribble", "theme": "90s cricket"})
	if st != 202 {
		t.Fatalf("create: %d %v", st, out)
	}
	id := int64(out["id"].(float64))
	if !strings.Contains(f.prompts[0], `"90s cricket"`) {
		t.Fatalf("theme not in prompt")
	}
	_, p := e.do(r, "GET", fmt.Sprintf("/api/packs/%d", id), nil)
	if p["status"] != "preview" || p["count"] != 30.0 || p["mine"] != false {
		t.Fatalf("pack: %v", p)
	}
	// The friend sees it in the Inbox.
	_, inbox := e.do(r, "GET", "/api/inbox", nil)
	if len(inbox["pack_requests"].([]any)) != 1 {
		t.Fatalf("inbox packs: %v", inbox["pack_requests"])
	}
	// Not usable before approval.
	if st, _ := e.do(v, "GET", fmt.Sprintf("/api/prompts?game=scribble&friend=%d&pack=%d", rID, id), nil); st != 400 {
		t.Fatalf("unapproved deck: %d", st)
	}
	// Remove an item, then the creator cannot approve their own pack.
	item := int64(p["items"].([]any)[0].(map[string]any)["id"].(float64))
	if st, out := e.do(v, "POST", fmt.Sprintf("/api/packs/%d/items/%d/remove", id, item), nil); st != 200 || out["count"] != 29.0 {
		t.Fatalf("remove: %d %v", st, out)
	}
	if st, _ := e.do(v, "POST", fmt.Sprintf("/api/packs/%d/approve", id), nil); st != 403 {
		t.Fatalf("self approve: %d", st)
	}
	if st, _ := e.do(r, "POST", fmt.Sprintf("/api/packs/%d/approve", id), nil); st != 200 {
		t.Fatalf("approve: %d", st)
	}
	// The deck gives pack words, and wrong options come from the pack.
	_, pr := e.do(v, "GET", fmt.Sprintf("/api/prompts?game=scribble&friend=%d&pack=%d", rID, id), nil)
	word := pr["prompts"].([]any)[0].(map[string]any)
	if !strings.HasPrefix(word["question"].(string), "cricket") {
		t.Fatalf("deck word: %v", word)
	}
	_, did := e.upload(v, pngBytes)
	cid := e.send(v, map[string]any{"game": "scribble", "friend_id": rID, "payload": map[string]any{"prompt_id": word["id"], "drawing_id": did}})
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", cid), nil)
	for _, o := range ch["payload"].(map[string]any)["options"].([]any) {
		if !strings.HasPrefix(o.(string), "cricket") {
			t.Fatalf("off-theme option %q", o)
		}
	}
	// Another pair cannot use this pack's words.
	c3 := e.client()
	st, s3 := e.do(c3, "POST", "/api/signup", signupReq{"Simran", "3333", "🌸", e.invite(v)})
	if st != 201 {
		t.Fatalf("signup: %d", st)
	}
	c3ID := int64(s3["id"].(float64))
	_, did = e.upload(v, pngBytes)
	if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "scribble", "friend_id": c3ID, "payload": map[string]any{"prompt_id": word["id"], "drawing_id": did}}); st != 400 {
		t.Fatalf("pack word used by another pair: %d", st)
	}

	// Limit: 2 packs a day per pair (the first counts).
	e.do(r, "POST", fmt.Sprintf("/api/friends/%d/packs", vID), map[string]any{"game": "emoji_guess", "theme": "Shah Rukh"})
	if st, _ := e.do(v, "POST", path, map[string]any{"game": "know_me", "theme": "Office"}); st != 429 {
		t.Fatalf("third pack today: %d", st)
	}
	e.now = e.now.Add(24 * time.Hour)
	_, list := e.do(v, "GET", path, nil)
	if list["left_today"] != 2.0 {
		t.Fatalf("left today: %v", list["left_today"])
	}
}

func TestThemePackFails(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	f := &fakeAI{fail: 2, reply: func(p string) any { return items(p, 30, "x") }}
	e.srv.AI, e.srv.SyncAI = f, true
	_, out := e.do(v, "POST", fmt.Sprintf("/api/friends/%d/packs", rID), map[string]any{"game": "would_you_rather", "theme": "Gibberish"})
	_, p := e.do(v, "GET", fmt.Sprintf("/api/packs/%v", out["id"]), nil)
	if p["status"] != "failed" || f.calls != 2 {
		t.Fatalf("failed pack: %v after %d calls", p["status"], f.calls)
	}
	// A failed pack does not use up the day's limit.
	_, list := e.do(r, "GET", fmt.Sprintf("/api/friends/%d/packs", rID), nil)
	_ = list
	_, list = e.do(v, "GET", fmt.Sprintf("/api/friends/%d/packs", rID), nil)
	if list["left_today"] != 2.0 {
		t.Fatalf("left today after failure: %v", list["left_today"])
	}
	// Too few good items also fails.
	f2 := &fakeAI{reply: func(p string) any { return items(p, 4, "y") }}
	e.srv.AI = f2
	_, out = e.do(v, "POST", fmt.Sprintf("/api/friends/%d/packs", rID), map[string]any{"game": "would_you_rather", "theme": "Tiny"})
	_, p = e.do(v, "GET", fmt.Sprintf("/api/packs/%v", out["id"]), nil)
	if p["status"] != "failed" {
		t.Fatalf("thin pack: %v", p["status"])
	}
}
