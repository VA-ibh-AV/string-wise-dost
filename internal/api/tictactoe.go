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

type moveReq struct {
	Cell int `json:"cell"`
}

// handleMove makes one move in a game with many turns (Tic-tac-toe).
// The board goes back and forth; each move restarts the 24-hour timer.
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
	next, done, result, err := game.Move(json.RawMessage(c.Payload), req.Cell, isSender)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_move")
		return
	}

	// The friend's first move counts as answering the challenge.
	var b games.Board
	_ = json.Unmarshal(next, &b)
	if !isSender && b.Moves == 2 {
		if err := credits.ForPlay(ctx, tx, u.ID, credits.ReasonAnswer, c.ID, now); err != nil {
			serverError(w, err)
			return
		}
	}

	other := c.From.ID
	if isSender {
		other = c.To.ID
	}
	if _, err := streaks.Played(ctx, tx, u.ID, other, now); err != nil {
		serverError(w, err)
		return
	}
	var momentID int64
	if !done {
		if _, err := tx.ExecContext(ctx, `
			UPDATE challenges SET payload = ?, turn_user = ?, expires_at = ? WHERE id = ?`,
			string(next), other, now.Add(games.ChallengeLife).Unix(), c.ID); err != nil {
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
	} else {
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
