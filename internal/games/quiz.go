package games

import "encoding/json"

// Trivia Duel and Dialogue Duel: both players answer the same QuizSize
// questions, each with 4 options. The server knows the right options;
// nobody sees them until the game ends. The higher score wins.

// QuizSize is how many questions one game has.
const QuizSize = 5

// QuizQuestion is one question as both players see it.
type QuizQuestion struct {
	PromptID int64    `json:"prompt_id"`
	Text     string   `json:"text"`
	Options  []string `json:"options"`
}

// QuizPayload is the challenge payload: the questions, in order.
type QuizPayload struct {
	Questions []QuizQuestion `json:"questions"`
}

// QuizAnswer is hidden until the end: the right options and the
// sender's picks.
type QuizAnswer struct {
	Key   []int `json:"key"`
	Picks []int `json:"picks"`
}

// QuizResult is stored as the response: the friend's picks and scores.
type QuizResult struct {
	Picks     []int `json:"picks"`
	Sender    int   `json:"sender"`
	Responder int   `json:"responder"`
}

// Quiz is the game for both quiz decks.
type Quiz struct{}

func (Quiz) Mode() Mode { return HeadToHead }

func quizPicks(raw json.RawMessage) ([]int, error) {
	var p []int
	if err := json.Unmarshal(raw, &p); err != nil || len(p) != QuizSize {
		return nil, ErrBadMove
	}
	for _, i := range p {
		if i < 0 || i >= Options {
			return nil, ErrBadMove
		}
	}
	return p, nil
}

// Validate expects the payload filled in by the server (questions and
// options) and an answer {"key": [...], "picks": [...]} it built.
func (Quiz) Validate(payload, answer json.RawMessage) ([]byte, []byte, error) {
	var p QuizPayload
	if err := json.Unmarshal(payload, &p); err != nil || len(p.Questions) != QuizSize {
		return nil, nil, ErrBadMove
	}
	for _, q := range p.Questions {
		if q.PromptID == 0 || q.Text == "" || len(q.Options) != Options {
			return nil, nil, ErrBadMove
		}
	}
	var a QuizAnswer
	if err := json.Unmarshal(answer, &a); err != nil || len(a.Key) != QuizSize || len(a.Picks) != QuizSize {
		return nil, nil, ErrBadMove
	}
	cp, _ := json.Marshal(p)
	ca, _ := json.Marshal(a)
	return cp, ca, nil
}

// Judge scores both players.
func (Quiz) Judge(_, answer, response json.RawMessage) (Outcome, []byte, error) {
	var a QuizAnswer
	if err := json.Unmarshal(answer, &a); err != nil || len(a.Key) != QuizSize {
		return 0, nil, ErrBadMove
	}
	picks, err := quizPicks(response)
	if err != nil {
		// A stored result (judging a finished game again).
		var r QuizResult
		if json.Unmarshal(response, &r) != nil || len(r.Picks) != QuizSize {
			return 0, nil, ErrBadMove
		}
		picks = r.Picks
	}
	r := QuizResult{Picks: picks}
	for i := range a.Key {
		if a.Picks[i] == a.Key[i] {
			r.Sender++
		}
		if picks[i] == a.Key[i] {
			r.Responder++
		}
	}
	cr, _ := json.Marshal(r)
	switch {
	case r.Sender > r.Responder:
		return SenderWins, cr, nil
	case r.Responder > r.Sender:
		return ResponderWins, cr, nil
	}
	return Tie, cr, nil
}

// QuizPicks checks the sender's picks.
func QuizPicks(raw json.RawMessage) ([]int, error) { return quizPicks(raw) }
