// Package games holds the rules of each game: what a valid challenge
// looks like and how an answer is judged. The server applies these;
// the browser never sees a hidden answer before the game is finished.
package games

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode"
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
	// HeadToHead: the outcome names the winner (Rock Paper Scissors,
	// Tic-tac-toe).
	HeadToHead
	// Shared: like Together, but both earn on a right guess (Scribble,
	// Emoji Guess: one for drawing well, one for guessing).
	Shared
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
	"scribble":         Scribble{},
	"emoji_guess":      EmojiGuess{},
	"tic_tac_toe":      TicTacToe{},
	"connect_four":     ConnectFour{},
	"bulls_cows":       BullsCows{},
	"word_chain":       WordChain{},
	"trivia":           Quiz{},
	"dialogue":         Quiz{},
}

// UsesPrompts lists games whose question can come from the prompts table.
var UsesPrompts = map[string]bool{"would_you_rather": true, "know_me": true, "scribble": true, "emoji_guess": true, "trivia": true, "dialogue": true}

// QuizGames ask the same 5 questions to both players; the higher score wins.
var QuizGames = map[string]bool{"trivia": true, "dialogue": true}

// Names for captions and alerts.
var Names = map[string]string{
	"two_truths":       "Two Truths and a Lie",
	"scribble":         "Scribble",
	"emoji_guess":      "Emoji Guess",
	"would_you_rather": "Would You Rather",
	"know_me":          "How Well Do You Know Me",
	"rps":              "Rock Paper Scissors",
	"tic_tac_toe":      "Tic-tac-toe",
	"connect_four":     "Connect Four",
	"bulls_cows":       "Bulls and Cows",
	"word_chain":       "Word Chain",
	"trivia":           "Trivia Duel",
	"dialogue":         "Dialogue Duel",
}

// Result is the outcome from one player's side: "won", "lost" or "tie".
func Result(g Game, o Outcome, isSender bool) string {
	switch g.Mode() {
	case Together, Shared:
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

// ---- Scribble and Emoji Guess ----

// Options is how many words or titles the friend picks from.
const Options = 4

// MaxEmoji caps the emoji clue, counted in code points.
const MaxEmoji = 48

// Clue is the payload of Scribble and Emoji Guess. The server fills in
// Options (1 real, 3 picked by the server) and the hidden answer.
type Clue struct {
	PromptID  int64    `json:"prompt_id"`
	DrawingID int64    `json:"drawing_id,omitempty"` // Scribble
	Emojis    string   `json:"emojis,omitempty"`     // Emoji Guess
	Options   []string `json:"options"`
}

// CluesFromServer lists games whose options and answer the server sets.
var CluesFromServer = map[string]bool{"scribble": true, "emoji_guess": true}

func validateClue(payload, answer json.RawMessage, drawing bool) ([]byte, []byte, error) {
	var c Clue
	if err := json.Unmarshal(payload, &c); err != nil || c.PromptID == 0 || len(c.Options) != Options {
		return nil, nil, ErrBadMove
	}
	if drawing {
		if c.DrawingID == 0 {
			return nil, nil, ErrBadMove
		}
		c.Emojis = ""
	} else {
		e, ok := CleanEmojis(c.Emojis)
		if !ok {
			return nil, nil, ErrBadMove
		}
		c.Emojis, c.DrawingID = e, 0
	}
	pick, err := pickIndex(answer, Options)
	if err != nil {
		return nil, nil, err
	}
	cp, _ := json.Marshal(c)
	ca, _ := json.Marshal(pick)
	return cp, ca, nil
}

// CleanEmojis checks an emoji-only clue: no letters, digits or ASCII
// punctuation, so nobody can type the title. Spaces are removed.
func CleanEmojis(s string) (string, bool) {
	var b strings.Builder
	n, pictures := 0, 0
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			continue
		case r < 0x80, unicode.IsLetter(r), unicode.IsDigit(r):
			return "", false
		}
		if unicode.Is(unicode.So, r) || r >= 0x1F000 {
			pictures++
		}
		n++
		b.WriteRune(r)
	}
	if pictures == 0 || n > MaxEmoji {
		return "", false
	}
	return b.String(), true
}

// Scribble: the sender draws a word; the friend picks it from 4.
type Scribble struct{}

func (Scribble) Mode() Mode { return Shared }
func (Scribble) Validate(payload, answer json.RawMessage) ([]byte, []byte, error) {
	return validateClue(payload, answer, true)
}
func (Scribble) Judge(_, answer, response json.RawMessage) (Outcome, []byte, error) {
	return judgePick(answer, response, Options)
}

// EmojiGuess: the sender writes a title in emojis; the friend picks it from 4.
type EmojiGuess struct{}

func (EmojiGuess) Mode() Mode { return Shared }
func (EmojiGuess) Validate(payload, answer json.RawMessage) ([]byte, []byte, error) {
	return validateClue(payload, answer, false)
}
func (EmojiGuess) Judge(_, answer, response json.RawMessage) (Outcome, []byte, error) {
	return judgePick(answer, response, Options)
}

// ---- Tic-tac-toe ----

// MultiTurn is a game played over many moves (Tic-tac-toe, Connect
// Four, Word chain, Bulls and Cows). Each move is checked by the server.
type MultiTurn interface {
	Game
	// Move applies one move by the sender or the friend, given the
	// hidden answer. done reports whether the game is over; result is
	// stored as the response.
	Move(payload, answer, move json.RawMessage, sender bool) (next []byte, done bool, result []byte, err error)
}

// Solo is a MultiTurn game where only the friend moves, many times in a
// row (Bulls and Cows): the turn never passes back to the sender.
type Solo interface {
	Solo() bool
}

// MoveError is a bad move with its own error code, so the app can say
// what was wrong (for example "not_a_word").
type MoveError string

func (e MoveError) Error() string { return string(e) }

// cellMove reads a {"cell": n} move.
func cellMove(raw json.RawMessage) (int, error) {
	var m firstMove
	if err := json.Unmarshal(raw, &m); err != nil || m.Cell == nil {
		return 0, ErrBadMove
	}
	return *m.Cell, nil
}

// Board is the Tic-tac-toe payload: 9 cells of "", "X" or "O".
type Board struct {
	Cells []string `json:"cells"`
	Moves int      `json:"moves"`
}

// TTTResult is stored as the response when a match ends.
type TTTResult struct {
	Winner string `json:"winner"`         // X, O or draw
	Line   []int  `json:"line,omitempty"` // the winning cells
}

var lines = [8][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}

// TicTacToe: the sender is X and moves first, when making the challenge.
type TicTacToe struct{}

func (TicTacToe) Mode() Mode { return HeadToHead }

type firstMove struct {
	Cell *int `json:"cell"`
}

// Validate takes the sender's first move {"cell": n}.
func (TicTacToe) Validate(payload, _ json.RawMessage) ([]byte, []byte, error) {
	var m firstMove
	if err := json.Unmarshal(payload, &m); err != nil || m.Cell == nil || *m.Cell < 0 || *m.Cell > 8 {
		return nil, nil, ErrBadMove
	}
	b := Board{Cells: make([]string, 9), Moves: 1}
	b.Cells[*m.Cell] = "X"
	cp, _ := json.Marshal(b)
	return cp, []byte("null"), nil
}

func (TicTacToe) Move(payload, _, move json.RawMessage, sender bool) ([]byte, bool, []byte, error) {
	cell, err := cellMove(move)
	if err != nil {
		return nil, false, nil, err
	}
	var b Board
	if err := json.Unmarshal(payload, &b); err != nil || len(b.Cells) != 9 {
		return nil, false, nil, ErrBadMove
	}
	if cell < 0 || cell > 8 || b.Cells[cell] != "" {
		return nil, false, nil, ErrBadMove
	}
	mark := "O"
	if sender {
		mark = "X"
	}
	b.Cells[cell] = mark
	b.Moves++
	next, _ := json.Marshal(b)
	for _, l := range lines {
		if b.Cells[l[0]] == mark && b.Cells[l[1]] == mark && b.Cells[l[2]] == mark {
			res, _ := json.Marshal(TTTResult{Winner: mark, Line: l[:]})
			return next, true, res, nil
		}
	}
	if b.Moves == 9 {
		res, _ := json.Marshal(TTTResult{Winner: "draw"})
		return next, true, res, nil
	}
	return next, false, nil, nil
}

// Judge reads the stored result of a finished match.
func (TicTacToe) Judge(_, _, response json.RawMessage) (Outcome, []byte, error) {
	var r TTTResult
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

// TurnGames go back and forth move by move, so lists show the move count.
var TurnGames = map[string]bool{"tic_tac_toe": true, "connect_four": true, "word_chain": true, "bulls_cows": true}
