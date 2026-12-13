package api

import (
	"bytes"
	"dost/internal/credits"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"dost/internal/games"
)

var pngBytes = []byte("\x89PNG\r\n\x1a\n" + "fake image body")

func (e *env) upload(c *http.Client, body []byte) (int, int64) {
	e.t.Helper()
	req, _ := http.NewRequest("POST", e.ts.URL+"/api/drawings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "image/png")
	resp, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out.ID
}

func (e *env) getStatus(c *http.Client, path string) int {
	e.t.Helper()
	resp, err := c.Get(e.ts.URL + path)
	if err != nil {
		e.t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func firstPrompt(e *env, c *http.Client, game string, friend int64) int64 {
	_, out := e.do(c, "GET", fmt.Sprintf("/api/prompts?game=%s&friend=%d", game, friend), nil)
	return int64(out["prompts"].([]any)[0].(map[string]any)["id"].(float64))
}

func TestScribble(t *testing.T) {
	e := newEnv(t)
	v, r, vID, rID := e.pair()
	if st, _ := e.upload(v, []byte("GIF89a not allowed")); st != 400 {
		t.Fatalf("gif accepted: %d", st)
	}
	if st, _ := e.upload(v, append(append([]byte{}, pngBytes...), make([]byte, MaxDrawing)...)); st != 413 {
		t.Fatalf("huge drawing accepted: %d", st)
	}
	st, did := e.upload(v, pngBytes)
	if st != 201 || did == 0 {
		t.Fatalf("upload: %d %d", st, did)
	}
	// Before it is sent, only the drawer can see it.
	if st := e.getStatus(r, fmt.Sprintf("/api/drawings/%d", did)); st != 404 {
		t.Fatalf("friend saw an unsent drawing: %d", st)
	}
	// Rohan cannot send Vaibhav's drawing.
	pid := firstPrompt(e, v, "scribble", rID)
	if st, _ := e.do(r, "POST", "/api/challenges", map[string]any{"game": "scribble", "friend_id": vID, "payload": map[string]any{"prompt_id": pid, "drawing_id": did}}); st != 400 {
		t.Fatalf("sent someone else's drawing: %d", st)
	}

	id := e.send(v, map[string]any{"game": "scribble", "friend_id": rID, "answer": 0,
		"payload": map[string]any{"prompt_id": pid, "drawing_id": did, "options": []string{"x", "y", "z", "w"}}})
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if _, leaked := ch["answer"]; leaked {
		t.Fatalf("answer leaked")
	}
	opts := ch["payload"].(map[string]any)["options"].([]any)
	seen := map[any]bool{}
	for _, o := range opts {
		if seen[o] || o == "x" {
			t.Fatalf("bad options: %v", opts)
		}
		seen[o] = true
	}
	if len(opts) != 4 {
		t.Fatalf("options: %v", opts)
	}
	if st := e.getStatus(r, fmt.Sprintf("/api/drawings/%d", did)); st != 200 {
		t.Fatalf("friend cannot see sent drawing: %d", st)
	}
	// The drawing cannot be sent twice.
	if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "scribble", "friend_id": rID, "payload": map[string]any{"prompt_id": pid, "drawing_id": did}}); st != 400 {
		t.Fatalf("drawing reused: %d", st)
	}

	// Find the real word from the sender's view, then guess it: both +5.
	_, mine := e.do(v, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	ans := int(mine["answer"].(float64))
	vBefore := e.credits(v)
	st, res := e.respond(r, id, ans)
	if st != 200 || res["result"] != "won" {
		t.Fatalf("respond: %d %v", st, res)
	}
	if got := e.credits(v) - vBefore; got != credits.Guessed {
		t.Fatalf("drawer earned %d", got)
	}
}

func TestScribbleFail(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	_, did := e.upload(v, pngBytes)
	id := e.send(v, map[string]any{"game": "scribble", "friend_id": rID,
		"payload": map[string]any{"prompt_id": firstPrompt(e, v, "scribble", rID), "drawing_id": did}})
	_, mine := e.do(v, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	wrong := (int(mine["answer"].(float64)) + 1) % 4
	_, res := e.respond(r, id, wrong)
	m := res["moment"].(map[string]any)
	if m["kind"] != "drawing_fail" || m["caption"] != "You couldn't guess Vaibhav's drawing" {
		t.Fatalf("moment: %v", m)
	}
}

func TestEmojiGuess(t *testing.T) {
	for in, ok := range map[string]bool{"🔫🐴🏜️": true, "Sholay 🔫": false, "🎬 3": false, "": false, "!!": false, "🔥 🔥": true} {
		if _, got := games.CleanEmojis(in); got != ok {
			t.Errorf("CleanEmojis(%q) = %v, want %v", in, got, ok)
		}
	}
	e := newEnv(t)
	v, r, _, rID := e.pair()
	pid := firstPrompt(e, v, "emoji_guess", rID)
	if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "emoji_guess", "friend_id": rID, "payload": map[string]any{"prompt_id": pid, "emojis": "Sholay"}}); st != 400 {
		t.Fatalf("text clue accepted: %d", st)
	}
	id := e.send(v, map[string]any{"game": "emoji_guess", "friend_id": rID, "payload": map[string]any{"prompt_id": pid, "emojis": "🔫 🐴"}})
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if ch["payload"].(map[string]any)["emojis"] != "🔫🐴" {
		t.Fatalf("emojis: %v", ch["payload"])
	}
}

func TestTicTacToe(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	move := func(c *http.Client, id int64, cell int) (int, map[string]any) {
		return e.do(c, "POST", fmt.Sprintf("/api/challenges/%d/move", id), map[string]any{"cell": cell})
	}
	if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "tic_tac_toe", "friend_id": rID, "payload": map[string]any{"cell": 9}}); st != 400 {
		t.Fatalf("bad first move accepted")
	}
	id := e.send(v, map[string]any{"game": "tic_tac_toe", "friend_id": rID, "payload": map[string]any{"cell": 0}})
	if st, _ := e.respond(r, id, 1); st != 400 {
		t.Fatalf("respond on tic-tac-toe: %d", st)
	}
	if st, _ := move(v, id, 1); st != 403 {
		t.Fatalf("moved out of turn: %d", st)
	}
	if st, _ := move(r, id, 0); st != 400 {
		t.Fatalf("taken cell accepted: %d", st)
	}
	// Each move restarts the timer: wait 20 hours between moves.
	steps := []struct {
		c    *http.Client
		cell int
	}{{r, 3}, {v, 1}, {r, 4}}
	for _, s := range steps {
		e.now = e.now.Add(20 * 60 * 60 * 1e9)
		if st, out := move(s.c, id, s.cell); st != 200 {
			t.Fatalf("move %d: %d %v", s.cell, st, out)
		}
	}
	_, inbox := e.do(v, "GET", "/api/inbox", nil)
	turn := inbox["your_turn"].([]any)
	if len(turn) != 1 || turn[0].(map[string]any)["moves"] != 4.0 {
		t.Fatalf("inbox: %v", inbox)
	}
	vBefore := e.credits(v)
	st, res := move(v, id, 2) // X: 0, 1, 2
	if st != 200 || res["status"] != "finished" || res["result"] != "won" {
		t.Fatalf("winning move: %d %v", st, res)
	}
	if got := e.credits(v) - vBefore; got != credits.WinH2H {
		t.Fatalf("winner earned %d", got)
	}
	if st, _ := move(r, id, 5); st != 409 {
		t.Fatalf("move after the end: %d", st)
	}
	resp := res["response"].(map[string]any)
	if resp["winner"] != "X" || len(resp["line"].([]any)) != 3 {
		t.Fatalf("response: %v", resp)
	}
}

func TestTicTacToeDraw(t *testing.T) {
	b := []byte(`{"cells":["","","","","","","","",""],"moves":0}`)
	// X O X / X O O / O X X: a draw.
	order := []int{0, 1, 2, 4, 3, 5, 7, 6, 8}
	var (
		done bool
		res  []byte
		err  error
	)
	for i, cell := range order {
		b, done, res, err = games.TicTacToe{}.Move(b, nil, []byte(fmt.Sprintf(`{"cell":%d}`, cell)), i%2 == 0)
		if err != nil {
			t.Fatal(err)
		}
		if done && i != len(order)-1 {
			t.Fatalf("ended early at move %d: %s", i, res)
		}
	}
	if !done || string(res) != `{"winner":"draw"}` {
		t.Fatalf("draw: %v %s", done, res)
	}
}
