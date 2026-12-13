package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"dost/internal/games"
	"dost/internal/notifier"
)

// Reactions are the emoji players can put on a finished game.
var Reactions = []string{"😂", "🔥", "😤", "👏", "😭", "🤝"}

// Reply limits.
const (
	MaxReply        = 80
	RepliesPerGame  = 5 // per player
	reactAlertQuiet = 10 * time.Minute
)

type reaction struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Emoji  string `json:"emoji"`
	Mine   bool   `json:"mine"`
}

type reply struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	Text      string `json:"text"`
	Mine      bool   `json:"mine"`
	CreatedAt int64  `json:"created_at"`
}

// loadTalk returns a game's reactions and replies, seen by viewer.
func loadTalk(ctx context.Context, q querier2, challengeID, viewer int64) ([]reaction, []reply, error) {
	reacts := []reaction{}
	rows, err := q.QueryContext(ctx, `
		SELECT r.user_id, u.name, r.emoji FROM challenge_reactions r JOIN users u ON u.id = r.user_id
		WHERE r.challenge_id = ? ORDER BY r.created_at`, challengeID)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var x reaction
		if err := rows.Scan(&x.UserID, &x.Name, &x.Emoji); err != nil {
			rows.Close()
			return nil, nil, err
		}
		x.Mine = x.UserID == viewer
		reacts = append(reacts, x)
	}
	rows.Close()
	replies := []reply{}
	rows, err = q.QueryContext(ctx, `
		SELECT r.id, r.user_id, u.name, u.avatar, r.text, r.created_at FROM challenge_replies r JOIN users u ON u.id = r.user_id
		WHERE r.challenge_id = ? ORDER BY r.id`, challengeID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var x reply
		if err := rows.Scan(&x.ID, &x.UserID, &x.Name, &x.Avatar, &x.Text, &x.CreatedAt); err != nil {
			return nil, nil, err
		}
		x.Mine = x.UserID == viewer
		replies = append(replies, x)
	}
	return reacts, replies, rows.Err()
}

// talkChallenge loads a game the player can react to: one of theirs,
// finished or expired, with a friend in it.
func (s *Server) talkChallenge(w http.ResponseWriter, r *http.Request) (challengeRow, bool) {
	u := currentUser(r)
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found")
		return challengeRow{}, false
	}
	c, err := loadChallenge(r.Context(), s.DB, id, u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return c, false
	}
	if err != nil {
		serverError(w, err)
		return c, false
	}
	if c.Status == "waiting" || c.To == nil {
		writeError(w, http.StatusConflict, "not_finished")
		return c, false
	}
	return c, true
}

// lastTalk is when the player last reacted or replied on a game.
func (s *Server) lastTalk(ctx context.Context, challengeID, user int64) int64 {
	var t sql.NullInt64
	_ = s.DB.QueryRowContext(ctx, `
		SELECT MAX(t) FROM (
			SELECT created_at AS t FROM challenge_reactions WHERE challenge_id = ? AND user_id = ?
			UNION ALL SELECT created_at FROM challenge_replies WHERE challenge_id = ? AND user_id = ?)`,
		challengeID, user, challengeID, user).Scan(&t)
	return t.Int64
}

// alertTalk tells the friend about a reaction or reply, at most once per
// quiet period per game.
func (s *Server) alertTalk(ctx context.Context, c challengeRow, from User, before int64, body string) {
	if s.Notify == nil || (before > 0 && s.now().Unix()-before < int64(reactAlertQuiet/time.Second)) {
		return
	}
	to := c.From.ID
	if to == from.ID {
		to = c.To.ID
	}
	s.Notify.Notify(ctx, to, notifier.Alert{
		Kind:  notifier.TypeResult,
		Title: fmt.Sprintf("%s · %s", from.Name, games.Names[c.Game]),
		Body:  body,
		URL:   challengeURL(c.ID),
		Tag:   challengeTag(c.ID) + "-talk",
	})
}

func (s *Server) writeTalk(w http.ResponseWriter, r *http.Request, challengeID int64) {
	reacts, replies, err := loadTalk(r.Context(), s.DB, challengeID, currentUser(r).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reactions": reacts, "replies": replies})
}

// handleGameReact sets, changes or (with the same emoji again) removes the
// player's reaction on a finished game.
func (s *Server) handleGameReact(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var req struct {
		Emoji string `json:"emoji"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if !slices.Contains(Reactions, req.Emoji) {
		writeError(w, http.StatusBadRequest, "bad_reaction")
		return
	}
	c, ok := s.talkChallenge(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	before := s.lastTalk(ctx, c.ID, u.ID)
	var current string
	_ = s.DB.QueryRowContext(ctx, `SELECT emoji FROM challenge_reactions WHERE challenge_id = ? AND user_id = ?`, c.ID, u.ID).Scan(&current)
	var err error
	if current == req.Emoji {
		_, err = s.DB.ExecContext(ctx, `DELETE FROM challenge_reactions WHERE challenge_id = ? AND user_id = ?`, c.ID, u.ID)
	} else {
		_, err = s.DB.ExecContext(ctx, `
			INSERT INTO challenge_reactions (challenge_id, user_id, emoji, created_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (challenge_id, user_id) DO UPDATE SET emoji = excluded.emoji, created_at = excluded.created_at`,
			c.ID, u.ID, req.Emoji, s.now().Unix())
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if current != req.Emoji {
		s.alertTalk(ctx, c, u, before, fmt.Sprintf("Reacted %s to your game", req.Emoji))
	}
	s.writeTalk(w, r, c.ID)
}

// handleReply adds a short reply under a finished game.
func (s *Server) handleReply(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var req struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	text := strings.Join(strings.Fields(req.Text), " ")
	if text == "" || utf8.RuneCountInString(text) > MaxReply {
		writeError(w, http.StatusBadRequest, "bad_reply")
		return
	}
	c, ok := s.talkChallenge(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var n int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM challenge_replies WHERE challenge_id = ? AND user_id = ?`, c.ID, u.ID).Scan(&n); err != nil {
		serverError(w, err)
		return
	}
	if n >= RepliesPerGame {
		writeError(w, http.StatusConflict, "too_many_replies")
		return
	}
	before := s.lastTalk(ctx, c.ID, u.ID)
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO challenge_replies (challenge_id, user_id, text, created_at) VALUES (?, ?, ?, ?)`,
		c.ID, u.ID, text, s.now().Unix()); err != nil {
		serverError(w, err)
		return
	}
	s.alertTalk(ctx, c, u, before, "“"+text+"”")
	s.writeTalk(w, r, c.ID)
}

// handleDeleteReply removes one of the player's own replies.
func (s *Server) handleDeleteReply(w http.ResponseWriter, r *http.Request) {
	c, ok := s.talkChallenge(w, r)
	if !ok {
		return
	}
	rid, err := strconv.ParseInt(r.PathValue("rid"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	res, err := s.DB.ExecContext(r.Context(), `DELETE FROM challenge_replies WHERE id = ? AND challenge_id = ? AND user_id = ?`,
		rid, c.ID, currentUser(r).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	if k, _ := res.RowsAffected(); k == 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	s.writeTalk(w, r, c.ID)
}
