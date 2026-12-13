package games

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

// Word Chain: players take turns adding an English word that starts
// with the last letter of the previous word. A word scores its length.
// After WCWords words the higher score wins; giving up hands the win to
// the other player. The sender (X) plays the first word.

const (
	WCWords  = 20 // words in a full game, 10 each
	WCMinLen = 3
	WCMaxLen = 15
)

// words.txt.gz: lowercase English words of 3 to 15 letters from SCOWL
// (see words-LICENSE.txt).
//
//go:embed words.txt.gz
var wordsGz []byte

var (
	wordsOnce sync.Once
	words     map[string]bool
)

// IsWord reports whether w is in the word list.
func IsWord(w string) bool {
	wordsOnce.Do(func() {
		words = map[string]bool{}
		zr, err := gzip.NewReader(bytes.NewReader(wordsGz))
		if err != nil {
			return
		}
		sc := bufio.NewScanner(zr)
		for sc.Scan() {
			words[sc.Text()] = true
		}
	})
	return words[w]
}

// WCWord is one played word.
type WCWord struct {
	Word string `json:"word"`
	By   string `json:"by"` // X (sender) or O (friend)
}

// WCBoard is the Word Chain payload.
type WCBoard struct {
	Words  []WCWord       `json:"words"`
	Scores map[string]int `json:"scores"`
	Moves  int            `json:"moves"`
	Next   string         `json:"next"` // the letter the next word starts with
}

// WCResult is stored when the game ends.
type WCResult struct {
	Winner string         `json:"winner"` // X, O or draw
	GaveUp string         `json:"gave_up,omitempty"`
	Scores map[string]int `json:"scores"`
}

type wcMove struct {
	Word   string `json:"word"`
	GiveUp bool   `json:"give_up"`
}

// WordChain is the game.
type WordChain struct{}

func (WordChain) Mode() Mode { return HeadToHead }

// play checks and adds a word for mark.
func (b *WCBoard) play(word, mark string) error {
	w := strings.ToLower(strings.TrimSpace(word))
	if len(w) < WCMinLen || len(w) > WCMaxLen || strings.Trim(w, "abcdefghijklmnopqrstuvwxyz") != "" {
		return MoveError("bad_word")
	}
	if b.Next != "" && !strings.HasPrefix(w, b.Next) {
		return MoveError("wrong_letter")
	}
	for _, x := range b.Words {
		if x.Word == w {
			return MoveError("used_word")
		}
	}
	if !IsWord(w) {
		return MoveError("not_a_word")
	}
	b.Words = append(b.Words, WCWord{Word: w, By: mark})
	b.Scores[mark] += len(w)
	b.Moves++
	b.Next = w[len(w)-1:]
	return nil
}

// Validate takes the sender's first word, {"word": "..."}.
func (WordChain) Validate(payload, _ json.RawMessage) ([]byte, []byte, error) {
	var m wcMove
	if err := json.Unmarshal(payload, &m); err != nil {
		return nil, nil, ErrBadMove
	}
	b := WCBoard{Words: []WCWord{}, Scores: map[string]int{"X": 0, "O": 0}}
	if err := b.play(m.Word, "X"); err != nil {
		return nil, nil, err
	}
	cp, _ := json.Marshal(b)
	return cp, []byte("null"), nil
}

// Move adds a word, or gives up with {"give_up": true}.
func (WordChain) Move(payload, _, move json.RawMessage, sender bool) ([]byte, bool, []byte, error) {
	var m wcMove
	if err := json.Unmarshal(move, &m); err != nil {
		return nil, false, nil, ErrBadMove
	}
	var b WCBoard
	if err := json.Unmarshal(payload, &b); err != nil || b.Scores == nil {
		return nil, false, nil, ErrBadMove
	}
	mark, other := "O", "X"
	if sender {
		mark, other = "X", "O"
	}
	if m.GiveUp {
		next, _ := json.Marshal(b)
		res, _ := json.Marshal(WCResult{Winner: other, GaveUp: mark, Scores: b.Scores})
		return next, true, res, nil
	}
	if err := b.play(m.Word, mark); err != nil {
		return nil, false, nil, err
	}
	next, _ := json.Marshal(b)
	if len(b.Words) >= WCWords {
		winner := "draw"
		switch {
		case b.Scores["X"] > b.Scores["O"]:
			winner = "X"
		case b.Scores["O"] > b.Scores["X"]:
			winner = "O"
		}
		res, _ := json.Marshal(WCResult{Winner: winner, Scores: b.Scores})
		return next, true, res, nil
	}
	return next, false, nil, nil
}

// Judge reads the stored winner.
func (WordChain) Judge(_, _, response json.RawMessage) (Outcome, []byte, error) {
	var r WCResult
	if err := json.Unmarshal(response, &r); err != nil {
		return 0, nil, ErrBadMove
	}
	switch r.Winner {
	case "X":
		return SenderWins, response, nil
	case "O":
		return ResponderWins, response, nil
	case "draw":
		return Tie, response, nil
	}
	return 0, nil, ErrBadMove
}
