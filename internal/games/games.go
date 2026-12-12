// Package games holds the rules of each game: what a valid challenge
// looks like and how an answer is judged. The server applies these;
// the browser never sees a hidden answer before the game is finished.
package games

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

// ErrBadMove is returned for a payload, answer or response that breaks
// the game's rules.
var ErrBadMove = errors.New("bad_move")

// Game is a one-step game: the sender makes a challenge with a hidden
// answer, the friend responds once, and the server judges it.
type Game interface {
	// Validate checks a new challenge and returns cleaned JSON for the
	// payload (shown to the friend) and the hidden answer.
	Validate(payload, answer json.RawMessage) (cleanPayload, cleanAnswer []byte, err error)
	// Judge checks the friend's response against the hidden answer.
	// right means the friend guessed correctly.
	Judge(answer, response json.RawMessage) (right bool, cleanResponse []byte, err error)
}

// Enabled lists the games that can be played now. Others join in later steps.
var Enabled = map[string]Game{
	"two_truths": TwoTruths{},
}

// Names for captions and alerts.
var Names = map[string]string{
	"two_truths":       "Two Truths and a Lie",
	"scribble":         "Scribble",
	"emoji_guess":      "Emoji Guess",
	"would_you_rather": "Would You Rather",
	"know_me":          "How Well Do You Know Me",
	"rps":              "Rock Paper Scissors",
	"tic_tac_toe":      "Tic-tac-toe",
}

// MaxStatement is the character limit for one Two Truths statement.
const MaxStatement = 120

// TwoTruths: three statements, one of them a lie. The friend picks the lie.
type TwoTruths struct{}

type twoTruthsPayload struct {
	Statements []string `json:"statements"`
}

func pickIndex(raw json.RawMessage) (int, error) {
	var i int
	if err := json.Unmarshal(raw, &i); err != nil || i < 0 || i > 2 {
		return 0, ErrBadMove
	}
	return i, nil
}

func (TwoTruths) Validate(payload, answer json.RawMessage) ([]byte, []byte, error) {
	var p twoTruthsPayload
	if err := json.Unmarshal(payload, &p); err != nil || len(p.Statements) != 3 {
		return nil, nil, ErrBadMove
	}
	for i, st := range p.Statements {
		st = strings.TrimSpace(st)
		if st == "" || utf8.RuneCountInString(st) > MaxStatement {
			return nil, nil, ErrBadMove
		}
		p.Statements[i] = st
	}
	lie, err := pickIndex(answer)
	if err != nil {
		return nil, nil, err
	}
	cp, _ := json.Marshal(p)
	ca, _ := json.Marshal(lie)
	return cp, ca, nil
}

func (TwoTruths) Judge(answer, response json.RawMessage) (bool, []byte, error) {
	lie, err := pickIndex(answer)
	if err != nil {
		return false, nil, err
	}
	pick, err := pickIndex(response)
	if err != nil {
		return false, nil, err
	}
	cr, _ := json.Marshal(pick)
	return pick == lie, cr, nil
}
