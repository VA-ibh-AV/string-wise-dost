package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"dost/internal/credits"
	"dost/internal/streaks"
)

// OtherSeen are the one-time hints that are not a game's guide.
var OtherSeen = []string{"pack_tip", "tour_turn", "tour_result", "tour_home"}

// Games lists the slug of every game. Guides are tracked per slug.
var Games = []string{
	"two_truths",
	"scribble",
	"emoji_guess",
	"would_you_rather",
	"know_me",
	"rps",
	"tic_tac_toe",
	"connect_four",
	"bulls_cows",
	"word_chain",
	"trivia",
	"dialogue",
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var (
		balance      int64
		tutorialDone bool
		guidesJSON   string
	)
	if err := s.DB.QueryRowContext(r.Context(),
		`SELECT credits, tutorial_done, guides_seen FROM users WHERE id = ?`, u.ID).
		Scan(&balance, &tutorialDone, &guidesJSON); err != nil {
		serverError(w, err)
		return
	}
	guides := []string{}
	_ = json.Unmarshal([]byte(guidesJSON), &guides)
	week, err := credits.Week(r.Context(), s.DB, u.ID, s.now())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"credits_week":  week,
		"id":            u.ID,
		"name":          u.Name,
		"avatar":        u.Avatar,
		"credits":       balance,
		"tutorial_done": tutorialDone,
		"guides_seen":   guides,
	})
}

type seenReq struct {
	Tutorial bool   `json:"tutorial"`
	Guide    string `json:"guide"`
}

// handleSeen marks the tutorial, or one game's how-to-play guide, as seen.
func (s *Server) handleSeen(w http.ResponseWriter, r *http.Request) {
	var req seenReq
	if !readJSON(w, r, &req) {
		return
	}
	u := currentUser(r)
	ctx := r.Context()

	// Besides each game's guide: "pack_tip" is the one-time theme pack
	// hint, and the tour_* keys are the three walkthroughs.
	if req.Guide != "" && !slices.Contains(Games, req.Guide) && !slices.Contains(OtherSeen, req.Guide) {
		writeError(w, http.StatusBadRequest, "bad_game")
		return
	}
	if !req.Tutorial && req.Guide == "" {
		writeError(w, http.StatusBadRequest, "bad_request")
		return
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()

	if req.Tutorial {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET tutorial_done = 1 WHERE id = ?`, u.ID); err != nil {
			serverError(w, err)
			return
		}
	}
	if req.Guide != "" {
		var guidesJSON string
		if err := tx.QueryRowContext(ctx, `SELECT guides_seen FROM users WHERE id = ?`, u.ID).Scan(&guidesJSON); err != nil {
			serverError(w, err)
			return
		}
		guides := []string{}
		_ = json.Unmarshal([]byte(guidesJSON), &guides)
		if !slices.Contains(guides, req.Guide) {
			guides = append(guides, req.Guide)
			b, _ := json.Marshal(guides)
			if _, err := tx.ExecContext(ctx, `UPDATE users SET guides_seen = ? WHERE id = ?`, string(b), u.ID); err != nil {
				serverError(w, err)
				return
			}
		}
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type friend struct {
	ID     int64          `json:"id"`
	Name   string         `json:"name"`
	Avatar string         `json:"avatar"`
	Streak streaks.Status `json:"streak"`
}

func (s *Server) handleFriends(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT u.id, u.name, u.avatar
		FROM friendships f
		JOIN users u ON u.id = CASE WHEN f.user_a = ? THEN f.user_b ELSE f.user_a END
		WHERE f.user_a = ? OR f.user_b = ?
		ORDER BY u.name COLLATE NOCASE`, u.ID, u.ID, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	friends := []friend{}
	for rows.Next() {
		var f friend
		if err := rows.Scan(&f.ID, &f.Name, &f.Avatar); err != nil {
			serverError(w, err)
			return
		}
		friends = append(friends, f)
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	rows.Close()
	for i := range friends {
		if friends[i].Streak, err = streaks.For(r.Context(), s.DB, u.ID, friends[i].ID, s.now()); err != nil {
			serverError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"friends": friends})
}

// handleAvatar changes the player's emoji avatar. An empty avatar means
// initials.
func (s *Server) handleAvatar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Avatar string `json:"avatar"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := ValidAvatar(req.Avatar); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	u := currentUser(r)
	if _, err := s.DB.ExecContext(r.Context(), `UPDATE users SET avatar = ? WHERE id = ?`, req.Avatar, u.ID); err != nil {
		serverError(w, err)
		return
	}
	u.Avatar = req.Avatar
	s.handleMe(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
}
