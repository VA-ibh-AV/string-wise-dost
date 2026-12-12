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

// Outcome is how a one-step game ended.
type Outcome int

const (
	// Right: the friend guessed the hidden answer.
	Right Outcome = iota
	// Wrong: the friend guessed wrong.
	Wrong
	// SenderWins, ResponderWins and Tie are for head-to-head games.
	SenderWins
	ResponderWins
	Tie
)

// Mode says who wins a guessing game.
type Mode int

const (
	// Bluff: the friend wins on a right guess, the sender wins on a
	// wrong one (Two Truths and a Lie).
	Bluff Mode = iota
	// Together: both win on a right guess, both lose on a wrong one
	// (Would You Rather, How Well Do You Know Me).
	Together
	// HeadToHead: the outcome names the winner (Rock Paper Scissors).
	HeadToHead
)

// Game is a one-step game: the sender makes a challenge with a hidden
// answer, the friend responds once, and the server judges it.
type Game interface {
	Mode() Mode
	// Validate checks a new challenge and returns cleaned JSON for the
	// payload (shown to the friend) and the hidden answer.
	Validate(payload, answer json.RawMessage) (cleanPayload, cleanAnswer []byte, err error)
	// Judge checks the friend's response against the hidden answer.
	Judge(payload, answer, response json.RawMessage) (Outcome, []byte, error)
}

// Enabled lists the games that can be played now. Others join in later steps.
var Enabled = map[string]Game{
	"two_truths":       TwoTruths{},
	"would_you_rather": WouldYouRather{},
	"know_me":          KnowMe{},
	"rps":              RPS{},
}

// UsesPrompts lists games whose question can come from the prompts table.
var UsesPrompts = map[string]bool{"would_you_rather": true, "know_me": true}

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

// Result is the outcome from one player's side: "won", "lost" or "tie".
func Result(g Game, o Outcome, isSender bool) string {
	switch g.Mode() {
	case Together:
		if o == Right {
			return "won"
		}
		return "lost"
	case HeadToHead:
		switch {
		case o == Tie:
			return "tie"
		case (o == SenderWins) == isSender:
			return "won"
		}
		return "lost"
	}
	// Bluff
	if (o == Right) != isSender {
		return "won"
	}
	return "lost"
}

// Limits.
const (
	MaxStatement = 120 // one Two Truths statement
	MaxQuestion  = 80  // a Know Me question written by the player
	MaxOption    = 40  // one option of a written question
)

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

func pickIndex(raw json.RawMessage, n int) (int, error) {
	var i int
	if err := json.Unmarshal(raw, &i); err != nil || i < 0 || i >= n {
		return 0, ErrBadMove
	}
	return i, nil
}

// judgePick is the Judge for games where the friend picks one of n options.
func judgePick(answer, response json.RawMessage, n int) (Outcome, []byte, error) {
	want, err := pickIndex(answer, n)
	if err != nil {
		return 0, nil, err
	}
	pick, err := pickIndex(response, n)
	if err != nil {
		return 0, nil, err
	}
	cr, _ := json.Marshal(pick)
	if pick == want {
		return Right, cr, nil
	}
	return Wrong, cr, nil
}

// ---- Two Truths and a Lie ----

// TwoTruths: three statements, one of them a lie. The friend picks the lie.
type TwoTruths struct{}

type twoTruthsPayload struct {
	Statements []string `json:"statements"`
}

func (TwoTruths) Mode() Mode { return Bluff }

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
	lie, err := pickIndex(answer, 3)
	if err != nil {
		return nil, nil, err
	}
	cp, _ := json.Marshal(p)
	ca, _ := json.Marshal(lie)
	return cp, ca, nil
}

func (TwoTruths) Judge(_, answer, response json.RawMessage) (Outcome, []byte, error) {
	return judgePick(answer, response, 3)
}

// ---- question games ----

// Question is the payload of Would You Rather and Know Me. PromptID is
// set when the question came from the deck; the server then fills in
// the text and options itself.
type Question struct {
	PromptID int64    `json:"prompt_id,omitempty"`
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

func validateQuestion(payload, answer json.RawMessage, n int) ([]byte, []byte, error) {
	var q Question
	if err := json.Unmarshal(payload, &q); err != nil || len(q.Options) != n {
		return nil, nil, ErrBadMove
	}
	q.Question = clean(q.Question)
	if q.Question == "" || utf8.RuneCountInString(q.Question) > MaxQuestion {
		return nil, nil, ErrBadMove
	}
	seen := map[string]bool{}
	for i, o := range q.Options {
		o = clean(o)
		if o == "" || utf8.RuneCountInString(o) > MaxOption || seen[strings.ToLower(o)] {
			return nil, nil, ErrBadMove
		}
		seen[strings.ToLower(o)] = true
		q.Options[i] = o
	}
	pick, err := pickIndex(answer, n)
	if err != nil {
		return nil, nil, err
	}
	cp, _ := json.Marshal(q)
	ca, _ := json.Marshal(pick)
	return cp, ca, nil
}

// WouldYouRather: a question with 2 choices. The sender secretly picks
// one; the friend guesses which.
type WouldYouRather struct{}

func (WouldYouRather) Mode() Mode { return Together }
func (WouldYouRather) Validate(payload, answer json.RawMessage) ([]byte, []byte, error) {
	return validateQuestion(payload, answer, 2)
}
func (WouldYouRather) Judge(_, answer, response json.RawMessage) (Outcome, []byte, error) {
	return judgePick(answer, response, 2)
}

// KnowMe: a question about the sender with 4 options. The friend
// guesses the sender's real answer.
type KnowMe struct{}

func (KnowMe) Mode() Mode { return Together }
func (KnowMe) Validate(payload, answer json.RawMessage) ([]byte, []byte, error) {
	return validateQuestion(payload, answer, 4)
}
func (KnowMe) Judge(_, answer, response json.RawMessage) (Outcome, []byte, error) {
	return judgePick(answer, response, 4)
}

// ---- Rock Paper Scissors ----

// RPS: the sender's pick stays hidden until the friend picks.
type RPS struct{}

var beats = map[string]string{"rock": "scissors", "paper": "rock", "scissors": "paper"}

func rpsPick(raw json.RawMessage) (string, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", ErrBadMove
	}
	if _, ok := beats[s]; !ok {
		return "", ErrBadMove
	}
	return s, nil
}

func (RPS) Mode() Mode { return HeadToHead }

func (RPS) Validate(_, answer json.RawMessage) ([]byte, []byte, error) {
	pick, err := rpsPick(answer)
	if err != nil {
		return nil, nil, err
	}
	ca, _ := json.Marshal(pick)
	return []byte(`{}`), ca, nil
}

func (RPS) Judge(_, answer, response json.RawMessage) (Outcome, []byte, error) {
	mine, err := rpsPick(answer)
	if err != nil {
		return 0, nil, err
	}
	theirs, err := rpsPick(response)
	if err != nil {
		return 0, nil, err
	}
	cr, _ := json.Marshal(theirs)
	switch {
	case mine == theirs:
		return Tie, cr, nil
	case beats[mine] == theirs:
		return SenderWins, cr, nil
	}
	return ResponderWins, cr, nil
}
