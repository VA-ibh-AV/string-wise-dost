package games

import (
	"encoding/json"
	"strings"
)

// Bulls and Cows: the sender picks a secret of 4 different digits. The
// friend guesses; each guess shows bulls (right digit, right place) and
// cows (right digit, wrong place). Cracking it within Par guesses wins
// for the friend; otherwise the sender wins. MaxGuesses ends the game.

const (
	BCDigits     = 4
	BCPar        = 7
	BCMaxGuesses = 10
)

// BCGuess is one guess and its score.
type BCGuess struct {
	Guess string `json:"guess"`
	Bulls int    `json:"bulls"`
	Cows  int    `json:"cows"`
}

// BCBoard is the Bulls and Cows payload: the guesses so far.
type BCBoard struct {
	Guesses []BCGuess `json:"guesses"`
	Moves   int       `json:"moves"`
}

// BCResult is stored when the game ends.
type BCResult struct {
	Solved  bool   `json:"solved"`
	Guesses int    `json:"guesses"`
	Secret  string `json:"secret"`
}

// BullsCows is the game.
type BullsCows struct{}

func (BullsCows) Mode() Mode { return Bluff }
func (BullsCows) Solo() bool { return true }

// bcNumber checks a 4-digit number with no repeated digit.
func bcNumber(raw json.RawMessage) (string, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		var m struct {
			Guess string `json:"guess"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return "", ErrBadMove
		}
		s = m.Guess
	}
	s = strings.TrimSpace(s)
	if len(s) != BCDigits {
		return "", MoveError("bad_number")
	}
	seen := map[rune]bool{}
	for _, r := range s {
		if r < '0' || r > '9' || seen[r] {
			return "", MoveError("bad_number")
		}
		seen[r] = true
	}
	return s, nil
}

// Score counts bulls and cows of a guess against the secret.
func Score(secret, guess string) (bulls, cows int) {
	for i := range guess {
		switch {
		case guess[i] == secret[i]:
			bulls++
		case strings.IndexByte(secret, guess[i]) >= 0:
			cows++
		}
	}
	return
}

// Validate takes the secret as the hidden answer.
func (BullsCows) Validate(_, answer json.RawMessage) ([]byte, []byte, error) {
	secret, err := bcNumber(answer)
	if err != nil {
		return nil, nil, err
	}
	ca, _ := json.Marshal(secret)
	cp, _ := json.Marshal(BCBoard{Guesses: []BCGuess{}})
	return cp, ca, nil
}

// Move is one guess by the friend, {"guess": "1234"}.
func (BullsCows) Move(payload, answer, move json.RawMessage, sender bool) ([]byte, bool, []byte, error) {
	if sender {
		return nil, false, nil, ErrBadMove
	}
	var secret string
	if err := json.Unmarshal(answer, &secret); err != nil {
		return nil, false, nil, ErrBadMove
	}
	guess, err := bcNumber(move)
	if err != nil {
		return nil, false, nil, err
	}
	var b BCBoard
	if err := json.Unmarshal(payload, &b); err != nil {
		return nil, false, nil, ErrBadMove
	}
	for _, g := range b.Guesses {
		if g.Guess == guess {
			return nil, false, nil, MoveError("already_guessed")
		}
	}
	bulls, cows := Score(secret, guess)
	b.Guesses = append(b.Guesses, BCGuess{Guess: guess, Bulls: bulls, Cows: cows})
	b.Moves++
	next, _ := json.Marshal(b)
	if bulls == BCDigits || len(b.Guesses) >= BCMaxGuesses {
		res, _ := json.Marshal(BCResult{Solved: bulls == BCDigits, Guesses: len(b.Guesses), Secret: secret})
		return next, true, res, nil
	}
	return next, false, nil, nil
}

// Judge: Right (friend wins) when cracked within par.
func (BullsCows) Judge(_, _, response json.RawMessage) (Outcome, []byte, error) {
	var r BCResult
	if err := json.Unmarshal(response, &r); err != nil {
		return 0, nil, ErrBadMove
	}
	if r.Solved && r.Guesses <= BCPar {
		return Right, response, nil
	}
	return Wrong, response, nil
}
