package api

import (
	"fmt"
	"net/http"
	"testing"

	"dost/internal/credits"
	"dost/internal/games"
)

func (e *env) moveRaw(c *http.Client, id int64, body map[string]any) (int, map[string]any) {
	e.t.Helper()
	return e.do(c, "POST", fmt.Sprintf("/api/challenges/%d/move", id), body)
}

func TestConnectFour(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "connect_four", "friend_id": rID, "payload": map[string]any{"cell": 7}}); st != 400 {
		t.Fatalf("column 7 accepted: %d", st)
	}
	id := e.send(v, map[string]any{"game": "connect_four", "friend_id": rID, "payload": map[string]any{"cell": 3}})
	// Rohan stacks column 3 too; Vaibhav plays column 0 and stacks it.
	moves := []struct {
		c   *http.Client
		col int
	}{{r, 3}, {v, 0}, {r, 3}, {v, 0}, {r, 3}, {v, 0}, {r, 3}}
	for i, m := range moves {
		st, out := e.moveRaw(m.c, id, map[string]any{"cell": m.col})
		if st != 200 {
			t.Fatalf("move %d: %d %v", i, st, out)
		}
		if i < len(moves)-1 && out["status"] != "waiting" {
			t.Fatalf("ended early at %d", i)
		}
		if i == len(moves)-1 {
			// Column 3: X at the bottom, then four O on top. Rohan sees his win.
			if out["status"] != "finished" || out["result"] != "won" {
				t.Fatalf("final: %v %v", out["status"], out["result"])
			}
		}
	}
	// Column full is its own error.
	id = e.send(v, map[string]any{"game": "connect_four", "friend_id": rID, "payload": map[string]any{"cell": 5}})
	turns := []*http.Client{r, v, r, v, r}
	for _, c := range turns {
		e.moveRaw(c, id, map[string]any{"cell": 5})
	}
	if st, out := e.moveRaw(v, id, map[string]any{"cell": 5}); st != 400 || out["error"] != "column_full" {
		t.Fatalf("full column: %d %v", st, out)
	}
}

func TestBullsAndCows(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	for _, bad := range []string{"1123", "12a4", "123"} {
		if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "bulls_cows", "friend_id": rID, "payload": map[string]any{}, "answer": bad}); st != 400 {
			t.Fatalf("secret %q accepted", bad)
		}
	}
	id := e.send(v, map[string]any{"game": "bulls_cows", "friend_id": rID, "payload": map[string]any{}, "answer": "4271"})
	_, ch := e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if _, leaked := ch["answer"]; leaked {
		t.Fatalf("secret leaked")
	}
	// The sender cannot guess.
	if st, _ := e.moveRaw(v, id, map[string]any{"move": map[string]any{"guess": "1234"}}); st != 403 {
		t.Fatalf("sender guessed: %d", st)
	}
	st, out := e.moveRaw(r, id, map[string]any{"move": map[string]any{"guess": "1274"}})
	g := out["payload"].(map[string]any)["guesses"].([]any)[0].(map[string]any)
	if st != 200 || g["bulls"] != 2.0 || g["cows"] != 2.0 || out["your_turn"] != true {
		t.Fatalf("first guess: %d %v", st, out)
	}
	if st, out := e.moveRaw(r, id, map[string]any{"move": map[string]any{"guess": "1274"}}); st != 400 || out["error"] != "already_guessed" {
		t.Fatalf("repeat guess: %d %v", st, out)
	}
	if st, out := e.moveRaw(r, id, map[string]any{"move": map[string]any{"guess": "1224"}}); st != 400 || out["error"] != "bad_number" {
		t.Fatalf("bad guess: %d %v", st, out)
	}
	before := e.credits(r)
	_, out = e.moveRaw(r, id, map[string]any{"move": map[string]any{"guess": "4271"}})
	if out["status"] != "finished" || out["result"] != "won" {
		t.Fatalf("cracked in 2: %v %v", out["status"], out["result"])
	}
	if got := e.credits(r) - before; got != credits.GuessRight {
		t.Fatalf("guesser earned %d", got)
	}
	// Ten wrong guesses: the sender wins.
	id = e.send(v, map[string]any{"game": "bulls_cows", "friend_id": rID, "payload": map[string]any{}, "answer": "9876"})
	wrong := []string{"0123", "0124", "0125", "0134", "0135", "0145", "0234", "0235", "0245", "0345"}
	for _, guess := range wrong[:games.BCMaxGuesses] {
		_, out = e.moveRaw(r, id, map[string]any{"move": map[string]any{"guess": guess}})
	}
	if out["status"] != "finished" || out["result"] != "lost" {
		t.Fatalf("not cracked: %v %v %v", out["status"], out["result"], out["error"])
	}
}

func TestWordChain(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	if st, out := e.do(v, "POST", "/api/challenges", map[string]any{"game": "word_chain", "friend_id": rID, "payload": map[string]any{"word": "qzxv"}}); st != 400 || out["error"] != "not_a_word" {
		t.Fatalf("made-up word: %d %v", st, out)
	}
	id := e.send(v, map[string]any{"game": "word_chain", "friend_id": rID, "payload": map[string]any{"word": "Mango"}})
	cases := []struct {
		word, err string
	}{{"apple", "wrong_letter"}, {"ox", "bad_word"}, {"mango", "wrong_letter"}, {"orbitzz", "not_a_word"}}
	for _, c := range cases {
		if st, out := e.moveRaw(r, id, map[string]any{"move": map[string]any{"word": c.word}}); st != 400 || out["error"] != c.err {
			t.Fatalf("%s: %d %v", c.word, st, out)
		}
	}
	st, out := e.moveRaw(r, id, map[string]any{"move": map[string]any{"word": "orange"}})
	p := out["payload"].(map[string]any)
	if st != 200 || p["next"] != "e" || p["scores"].(map[string]any)["O"] != 6.0 {
		t.Fatalf("orange: %d %v", st, out)
	}
	// Vaibhav cannot think of one: Rohan wins.
	_, out = e.moveRaw(v, id, map[string]any{"move": map[string]any{"give_up": true}})
	if out["status"] != "finished" || out["result"] != "lost" {
		t.Fatalf("give up: %v %v", out["status"], out["result"])
	}
	if !games.IsWord("chai") && !games.IsWord("tea") {
		t.Fatalf("word list missing")
	}
}

func TestQuiz(t *testing.T) {
	e := newEnv(t)
	v, r, _, rID := e.pair()
	_, out := e.do(v, "GET", fmt.Sprintf("/api/prompts?game=trivia&friend=%d", rID), nil)
	ps := out["prompts"].([]any)
	if len(ps) != games.QuizSize {
		t.Fatalf("quiz prompts: %d", len(ps))
	}
	var qs []map[string]any
	for _, p := range ps {
		m := p.(map[string]any)
		qs = append(qs, map[string]any{"prompt_id": m["id"], "options": m["options"]})
	}
	// Changed options are refused.
	bad := []map[string]any{}
	for _, q := range qs {
		bad = append(bad, map[string]any{"prompt_id": q["prompt_id"], "options": []string{"a", "b", "c", "d"}})
	}
	if st, _ := e.do(v, "POST", "/api/challenges", map[string]any{"game": "trivia", "friend_id": rID, "payload": map[string]any{"questions": bad}, "answer": []int{0, 0, 0, 0, 0}}); st != 400 {
		t.Fatalf("made-up options accepted: %d", st)
	}
	id := e.send(v, map[string]any{"game": "trivia", "friend_id": rID, "payload": map[string]any{"questions": qs}, "answer": []int{0, 0, 0, 0, 0}})
	// While waiting nobody sees the right answers; the sender sees only their picks.
	_, ch := e.do(v, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if a := ch["answer"].(map[string]any); a["key"] != nil || len(a["picks"].([]any)) != 5 {
		t.Fatalf("sender sees: %v", a)
	}
	_, ch = e.do(r, "GET", fmt.Sprintf("/api/challenges/%d", id), nil)
	if _, leaked := ch["answer"]; leaked {
		t.Fatalf("key leaked to the friend")
	}
	if q := ch["payload"].(map[string]any)["questions"].([]any)[0].(map[string]any); q["text"] == "" {
		t.Fatalf("question text missing")
	}
	// Rohan answers with the right key read from the database.
	var key []int
	for _, q := range qs {
		var right string
		e.srv.DB.QueryRow(`SELECT json_extract(options, '$[0]') FROM prompts WHERE id = ?`, q["prompt_id"]).Scan(&right)
		for j, o := range q["options"].([]any) {
			if o == right {
				key = append(key, j)
			}
		}
	}
	st, res := e.respond(r, id, key)
	if st != 200 {
		t.Fatalf("respond: %d %v", st, res)
	}
	resp := res["response"].(map[string]any)
	if resp["responder"] != 5.0 || res["answer"].(map[string]any)["key"] == nil {
		t.Fatalf("result: %v", res)
	}
	want := "won"
	if resp["sender"] == 5.0 {
		want = "tie"
	}
	if res["result"] != want {
		t.Fatalf("result %v, want %s", res["result"], want)
	}
}
