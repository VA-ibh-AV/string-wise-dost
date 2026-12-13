package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"dost/internal/content"
	"dost/internal/credits"
	"dost/internal/games"
	"dost/internal/streaks"
)

// moveReq is one move: {"cell": n} for board games, or {"move": {...}}
// for Word Chain ({"word": ...} or {"give_up": true}) and Bulls and Cows
// ({"guess": "1234"}).
type moveReq struct {
	Cell *int            `json:"cell"`
	Move json.RawMessage `json:"move"`
}

// handleMove makes one move in a game with many turns. The game goes
// back and forth (or, in a solo game, stays with the friend); each move
// restarts the 24-hour timer.
func (s *Server) handleMove(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	now := s.now()
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	var req moveReq
	if !readJSON(w, r, &req) {
		return
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()

	c, err := loadChallenge(ctx, tx, id, u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	game, ok := games.Enabled[c.Game].(games.MultiTurn)
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_game")
		return
	}
	if c.Status == "waiting" && c.ExpiresAt.Valid && c.ExpiresAt.Int64 <= now.Unix() {
		writeError(w, http.StatusGone, "challenge_expired")
		return
	}
	if c.Status != "waiting" {
		writeError(w, http.StatusConflict, "already_finished")
		return
	}
	if !c.TurnUser.Valid || c.TurnUser.Int64 != u.ID || c.To == nil {
		writeError(w, http.StatusForbidden, "not_your_turn")
		return
	}
	isSender := u.ID == c.From.ID
	move := req.Move
	if req.Cell != nil {
		move, _ = json.Marshal(map[string]int{"cell": *req.Cell})
	}
	next, done, result, err := game.Move(json.RawMessage(c.Payload), json.RawMessage(c.Answer), move, isSender)
	var me games.MoveError
	if errors.As(err, &me) {
		writeError(w, http.StatusBadRequest, string(me))
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_move")
		return
	}

	// Playing counts for the first-game-of-the-day bonus (once a day).
	if !isSender {
		if err := credits.ForPlay(ctx, tx, u.ID, credits.ReasonAnswer, c.ID, now); err != nil {
			serverError(w, err)
			return
		}
	}

	other := c.From.ID
	if isSender {
		other = c.To.ID
	}
	nextTurn := other
	if solo, ok := game.(games.Solo); ok && solo.Solo() {
		nextTurn = u.ID // the friend keeps guessing
	}
	if _, err := streaks.Played(ctx, tx, u.ID, other, now); err != nil {
		serverError(w, err)
		return
	}
	var momentID int64
	if !done {
		if _, err := tx.ExecContext(ctx, `
			UPDATE challenges SET payload = ?, turn_user = ?, expires_at = ? WHERE id = ?`,
			string(next), nextTurn, now.Add(games.ChallengeLife).Unix(), c.ID); err != nil {
			serverError(w, err)
			return
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE challenges SET payload = ?, response = ?, status = 'finished', turn_user = NULL, finished_at = ?
			WHERE id = ?`, string(next), string(result), now.Unix(), c.ID); err != nil {
			serverError(w, err)
			return
		}
		outcome, _, err := game.Judge(nil, nil, result)
		if err != nil {
			serverError(w, err)
			return
		}
		friend := User{ID: c.To.ID, Name: c.To.Name, Avatar: c.To.Avatar}
		moment, err := settle(ctx, tx, c, friend, game.Mode(), outcome, now)
		if err != nil {
			serverError(w, err)
			return
		}
		if momentID, err = content.AddMoment(ctx, tx, moment, now); err != nil {
			serverError(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	if done {
		s.alertResult(ctx, c.ID, other, momentID)
	} else if nextTurn == other {
		s.alertYourTurn(ctx, c.ID, other)
	}

	c, err = loadChallenge(ctx, s.DB, id, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	v, err := s.challengeView(ctx, c, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
