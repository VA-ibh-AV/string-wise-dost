package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"dost/internal/games"
)

type promptView struct {
	ID       int64    `json:"id"`
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

// promptsPerAsk is how many questions the picker shows at once.
const promptsPerAsk = 3

// handlePrompts returns a few questions for a game that this pair has
// not played yet, from the Classic deck or an approved theme pack (?pack=). Once a pair has seen them all, the
// ones seen longest ago come back first.
func (s *Server) handlePrompts(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	game := r.URL.Query().Get("game")
	if !games.UsesPrompts[game] {
		writeError(w, http.StatusBadRequest, "bad_game")
		return
	}
	friendID, _ := strconv.ParseInt(r.URL.Query().Get("friend"), 10, 64)
	a, b := pair(u.ID, friendID)
	if friendID != 0 {
		if ok, err := areFriends(ctx, s.DB, u.ID, friendID); err != nil {
			serverError(w, err)
			return
		} else if !ok {
			writeError(w, http.StatusForbidden, "not_friends")
			return
		}
	}
	packID, err := packForPrompts(ctx, s.DB, r.URL.Query().Get("pack"), game, a, b)
	if errors.Is(err, games.ErrBadMove) || (err == nil && packID != 0 && friendID == 0) {
		writeError(w, http.StatusBadRequest, "bad_pack")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	// Exclude the ones just shown, so "Shuffle" brings new questions.
	skip := r.URL.Query()["skip"]
	if skip == nil {
		skip = []string{} // json_each('null') would yield a NULL row
	}
	skipJSON, _ := json.Marshal(skip)
	rows, err := s.DB.QueryContext(ctx, `
		SELECT p.id, p.text, COALESCE(p.options, '[]') FROM prompts p
		LEFT JOIN prompt_seen ps ON ps.prompt_id = p.id AND ps.user_a = ? AND ps.user_b = ?
		WHERE p.game = ? AND p.pack_id IS ?
		  AND CAST(p.id AS TEXT) NOT IN (SELECT value FROM json_each(?))
		ORDER BY COALESCE(ps.seen_at, 0), RANDOM()
		LIMIT ?`, a, b, game, nullInt(packID), string(skipJSON), perAsk(game))
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	list := []promptView{}
	for rows.Next() {
		var (
			pv   promptView
			opts string
		)
		if err := rows.Scan(&pv.ID, &pv.Question, &opts); err != nil {
			serverError(w, err)
			return
		}
		_ = json.Unmarshal([]byte(opts), &pv.Options)
		if games.QuizGames[game] {
			// The right option is stored first: shuffle so it does not show.
			rand.Shuffle(len(pv.Options), func(i, j int) { pv.Options[i], pv.Options[j] = pv.Options[j], pv.Options[i] })
		}
		list = append(list, pv)
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"prompts": list})
}

// resolvePrompt fills in a question from the deck when the payload names
// a prompt_id, so the sender cannot change a deck question's text. A
// payload without prompt_id (a question the player wrote) passes as is.
// For Scribble and Emoji Guess it also picks the 3 wrong options and
// returns the hidden answer (the real option's index) to use instead of
// the sender's.
func resolvePrompt(ctx context.Context, q querier2, game string, payload, answer json.RawMessage, a, b int64) (int64, json.RawMessage, json.RawMessage, error) {
	if games.CluesFromServer[game] {
		return resolveClue(ctx, q, game, payload, a, b)
	}
	if games.QuizGames[game] {
		return resolveQuiz(ctx, q, game, payload, answer, a, b)
	}
	if !games.UsesPrompts[game] {
		return 0, payload, nil, nil
	}
	var p games.Question
	if err := json.Unmarshal(payload, &p); err != nil {
		return 0, nil, nil, games.ErrBadMove
	}
	if p.PromptID == 0 {
		return 0, payload, nil, nil
	}
	var opts string
	err := q.QueryRowContext(ctx,
		`SELECT text, options FROM prompts WHERE id = ? AND game = ? AND `+usablePrompt, p.PromptID, game, a, b).Scan(&p.Question, &opts)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, nil, games.ErrBadMove
	}
	if err != nil {
		return 0, nil, nil, err
	}
	if err := json.Unmarshal([]byte(opts), &p.Options); err != nil {
		return 0, nil, nil, err
	}
	out, _ := json.Marshal(p)
	return p.PromptID, out, nil, nil
}

// resolveClue builds the 4 options for Scribble or Emoji Guess: the real
// word or title plus 3 others of the same kind, in random order.
func resolveClue(ctx context.Context, q querier2, game string, payload json.RawMessage, a, b int64) (int64, json.RawMessage, json.RawMessage, error) {
	var c games.Clue
	if err := json.Unmarshal(payload, &c); err != nil || c.PromptID == 0 {
		return 0, nil, nil, games.ErrBadMove
	}
	var (
		real string
		tag  sql.NullString
		pack sql.NullInt64
	)
	err := q.QueryRowContext(ctx, `SELECT text, group_tag, pack_id FROM prompts WHERE id = ? AND game = ? AND `+usablePrompt,
		c.PromptID, game, a, b).Scan(&real, &tag, &pack)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, nil, games.ErrBadMove
	}
	if err != nil {
		return 0, nil, nil, err
	}
	// Wrong options come from the same deck, so a theme pack stays on theme.
	rows, err := q.QueryContext(ctx, `
		SELECT text FROM prompts
		WHERE game = ? AND id != ? AND pack_id IS ? AND text != ? AND (? IS NULL OR group_tag = ?)
		GROUP BY text ORDER BY RANDOM() LIMIT ?`, game, c.PromptID, pack, real, tag, tag, games.Options-1)
	if err != nil {
		return 0, nil, nil, err
	}
	defer rows.Close()
	opts := []string{real}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return 0, nil, nil, err
		}
		opts = append(opts, t)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, nil, err
	}
	if len(opts) != games.Options {
		return 0, nil, nil, errors.New("not enough prompts for " + game)
	}
	rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	answer := 0
	for i, o := range opts {
		if o == real {
			answer = i
		}
	}
	c.Options = opts
	out, _ := json.Marshal(c)
	ans, _ := json.Marshal(answer)
	return c.PromptID, out, ans, nil
}

// usablePrompt limits prompts to the Classic deck or an approved theme
// pack of the pair (user_a, user_b given as the next two arguments).
const usablePrompt = `(pack_id IS NULL OR pack_id IN (
	SELECT id FROM packs WHERE status = 'approved' AND user_a = ? AND user_b = ?))`

// markPromptSeen records that a pair has played a prompt.
func markPromptSeen(ctx context.Context, q querier, userA, userB, promptID int64, now time.Time) error {
	a, b := pair(userA, userB)
	_, err := q.ExecContext(ctx, `
		INSERT INTO prompt_seen (user_a, user_b, prompt_id, seen_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_a, user_b, prompt_id) DO UPDATE SET seen_at = excluded.seen_at`,
		a, b, promptID, now.Unix())
	return err
}

// pair orders two user ids the way pair tables store them.
func pair(x, y int64) (int64, int64) {
	if x > y {
		return y, x
	}
	return x, y
}

func nullInt(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// perAsk is how many prompts one request returns: a quiz needs a full set.
func perAsk(game string) int {
	if games.QuizGames[game] {
		return games.QuizSize
	}
	return promptsPerAsk
}

// resolveQuiz checks a quiz the sender answered: the questions must be
// usable prompts shown with their own options (in any order). It fills
// in the question text and builds the hidden answer: the right option
// of each question (stored first in the prompt) and the sender's picks.
func resolveQuiz(ctx context.Context, q querier2, game string, payload, answer json.RawMessage, a, b int64) (int64, json.RawMessage, json.RawMessage, error) {
	var p games.QuizPayload
	if err := json.Unmarshal(payload, &p); err != nil || len(p.Questions) != games.QuizSize {
		return 0, nil, nil, games.ErrBadMove
	}
	picks, err := games.QuizPicks(answer)
	if err != nil {
		return 0, nil, nil, err
	}
	key := make([]int, games.QuizSize)
	seen := map[int64]bool{}
	for i, qq := range p.Questions {
		if seen[qq.PromptID] || len(qq.Options) != games.Options {
			return 0, nil, nil, games.ErrBadMove
		}
		seen[qq.PromptID] = true
		var text, opts string
		err := q.QueryRowContext(ctx, `SELECT text, options FROM prompts WHERE id = ? AND game = ? AND `+usablePrompt,
			qq.PromptID, game, a, b).Scan(&text, &opts)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil, nil, games.ErrBadMove
		}
		if err != nil {
			return 0, nil, nil, err
		}
		var stored []string
		if err := json.Unmarshal([]byte(opts), &stored); err != nil || len(stored) != games.Options {
			return 0, nil, nil, games.ErrBadMove
		}
		key[i] = -1
		left := map[string]int{}
		for _, o := range stored {
			left[o]++
		}
		for j, o := range qq.Options {
			if left[o] == 0 {
				return 0, nil, nil, games.ErrBadMove // not this prompt's options
			}
			left[o]--
			if o == stored[0] {
				key[i] = j
			}
		}
		p.Questions[i].Text = text
	}
	cp, _ := json.Marshal(p)
	ca, _ := json.Marshal(games.QuizAnswer{Key: key, Picks: picks})
	return 0, cp, ca, nil
}
