package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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
// not played yet (the Classic deck). Once a pair has seen them all, the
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
	// Exclude the ones just shown, so "Shuffle" brings new questions.
	skip := r.URL.Query()["skip"]
	if skip == nil {
		skip = []string{} // json_each('null') would yield a NULL row
	}
	skipJSON, _ := json.Marshal(skip)
	rows, err := s.DB.QueryContext(ctx, `
		SELECT p.id, p.text, p.options FROM prompts p
		LEFT JOIN prompt_seen ps ON ps.prompt_id = p.id AND ps.user_a = ? AND ps.user_b = ?
		WHERE p.game = ? AND p.pack_id IS NULL
		  AND CAST(p.id AS TEXT) NOT IN (SELECT value FROM json_each(?))
		ORDER BY COALESCE(ps.seen_at, 0), RANDOM()
		LIMIT ?`, a, b, game, string(skipJSON), promptsPerAsk)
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
func resolvePrompt(ctx context.Context, q querier, game string, payload json.RawMessage) (int64, json.RawMessage, error) {
	if !games.UsesPrompts[game] {
		return 0, payload, nil
	}
	var p games.Question
	if err := json.Unmarshal(payload, &p); err != nil {
		return 0, nil, games.ErrBadMove
	}
	if p.PromptID == 0 {
		return 0, payload, nil
	}
	var opts string
	err := q.QueryRowContext(ctx,
		`SELECT text, options FROM prompts WHERE id = ? AND game = ?`, p.PromptID, game).Scan(&p.Question, &opts)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, games.ErrBadMove
	}
	if err != nil {
		return 0, nil, err
	}
	if err := json.Unmarshal([]byte(opts), &p.Options); err != nil {
		return 0, nil, err
	}
	out, _ := json.Marshal(p)
	return p.PromptID, out, nil
}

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
