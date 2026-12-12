package api

import (
	"fmt"
	"net/http"
	"testing"
)

func TestOurQuestions(t *testing.T) {
	e := newEnv(t)
	v, r, vID, rID := e.pair()
	wyr := func(c *http.Client, friend int64, q string, save any) int64 {
		body := map[string]any{"game": "would_you_rather", "friend_id": friend, "answer": 1,
			"payload": map[string]any{"question": q, "options": []string{"Pahad", "Beach"}}}
		if save != nil {
			body["save"] = save
		}
		return e.send(c, body)
	}
	packs := func(c *http.Client, friend int64) []any {
		_, out := e.do(c, "GET", fmt.Sprintf("/api/friends/%d/packs?game=would_you_rather", friend), nil)
		return out["packs"].([]any)
	}

	// Not saved when the player says no.
	wyr(v, rID, "Pahadon ki trip ya beach ki trip?", false)
	if n := len(packs(v, rID)); n != 0 {
		t.Fatalf("saved without asking: %d packs", n)
	}
	// Saved by default, into one "Our questions" deck; the same text twice is one item.
	id := wyr(v, rID, "Pahadon ki trip ya beach ki trip?", nil)
	wyr(v, rID, "pahadon ki trip ya beach ki trip?", nil)
	list := packs(r, vID)
	if len(list) != 1 {
		t.Fatalf("packs: %v", list)
	}
	p := list[0].(map[string]any)
	if p["theme"] != "Our questions" || p["custom"] != true || p["status"] != "approved" || p["count"] != 1.0 {
		t.Fatalf("deck: %v", p)
	}
	pid := int64(p["id"].(float64))
	// The challenge points at the deck, so Rematch keeps it.
	_, ch := e.do(v, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if ch["pack_id"] != float64(pid) {
		t.Fatalf("challenge pack: %v", ch["pack_id"])
	}
	// Rohan can play it back from the deck.
	_, pr := e.do(r, "GET", fmt.Sprintf("/api/prompts?game=would_you_rather&friend=%d&pack=%d", vID, pid), nil)
	items := pr["prompts"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["question"] != "Pahadon ki trip ya beach ki trip?" {
		t.Fatalf("deck prompts: %v", items)
	}
	qid := items[0].(map[string]any)["id"]
	e.send(r, map[string]any{"game": "would_you_rather", "friend_id": vID, "answer": 0, "payload": map[string]any{"prompt_id": qid}})

	// Our questions do not use up the daily theme packs.
	_, all := e.do(v, "GET", fmt.Sprintf("/api/friends/%d/packs", rID), nil)
	if all["left_today"] != float64(PacksPerDay) {
		t.Fatalf("left today: %v", all["left_today"])
	}
	// Either friend can remove a question, even the last one.
	if st, out := e.do(r, "POST", fmt.Sprintf("/api/packs/%d/items/%v/remove", pid, qid), nil); st != 200 || out["count"] != 0.0 {
		t.Fatalf("remove: %d %v", st, out)
	}
	// Someone outside the pair cannot use the deck.
	if st, _ := e.do(v, "GET", fmt.Sprintf("/api/prompts?game=would_you_rather&friend=%d&pack=%d", rID, pid+100), nil); st != 400 {
		t.Fatalf("wrong deck: %d", st)
	}
	// Know Me questions get their own deck.
	e.send(v, map[string]any{"game": "know_me", "friend_id": rID, "answer": 2,
		"payload": map[string]any{"question": "Canteen mein main kya order karta hoon?", "options": []string{"Chai", "Maggi", "Samosa", "Coffee"}}})
	_, km := e.do(v, "GET", fmt.Sprintf("/api/friends/%d/packs?game=know_me", rID), nil)
	if l := km["packs"].([]any); len(l) != 1 || l[0].(map[string]any)["count"] != 1.0 {
		t.Fatalf("know me deck: %v", l)
	}
}
