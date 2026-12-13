package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"dost/internal/content"
	"dost/internal/games"
)

type person struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

type momentView struct {
	ID          int64   `json:"id"`
	Kind        string  `json:"kind"`
	Line        string  `json:"line"`
	Caption     string  `json:"caption"`
	SaidBy      *person `json:"said_by"` // null: Dost itself
	MyReaction  string  `json:"my_reaction,omitempty"`
	ChallengeID *int64  `json:"challenge_id,omitempty"`
	CreatedAt   int64   `json:"created_at"`
}

// loadMoments runs a moments query. where is appended after
// "WHERE (m.user_a = viewer OR m.user_b = viewer)".
func loadMoments(ctx context.Context, q querier2, viewer int64, where string, args ...any) ([]momentView, error) {
	all := append([]any{viewer, viewer, viewer}, args...)
	rows, err := q.QueryContext(ctx, `
		SELECT m.id, m.kind, v.text, m.vars, m.challenge_id, m.created_at,
		       u.id, u.name, u.avatar, COALESCE(r.kind, '')
		FROM moments m
		JOIN voice_lines v ON v.id = m.line_id
		LEFT JOIN users u ON u.id = m.said_by
		LEFT JOIN moment_reactions r ON r.moment_id = m.id AND r.user_id = ?
		WHERE (m.user_a = ? OR m.user_b = ?) `+where, all...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []momentView{}
	for rows.Next() {
		var (
			mv       momentView
			varsJSON string
			chID     sql.NullInt64
			sid      sql.NullInt64
			sname    sql.NullString
			savatar  sql.NullString
		)
		if err := rows.Scan(&mv.ID, &mv.Kind, &mv.Line, &varsJSON, &chID, &mv.CreatedAt,
			&sid, &sname, &savatar, &mv.MyReaction); err != nil {
			return nil, err
		}
		vars := map[string]any{}
		_ = json.Unmarshal([]byte(varsJSON), &vars)
		mv.Line = content.Fill(mv.Line, vars)
		mv.Caption = caption(mv.Kind, vars, viewer)
		if sid.Valid {
			mv.SaidBy = &person{ID: sid.Int64, Name: sname.String, Avatar: savatar.String}
		}
		if chID.Valid {
			id := chID.Int64
			mv.ChallengeID = &id
		}
		out = append(out, mv)
	}
	return out, rows.Err()
}

// querier2 adds QueryContext to querier.
type querier2 interface {
	querier
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// who returns "You" for the viewer, else the stored name.
func who(vars map[string]any, key string, viewer int64) string {
	if id, ok := vars[key+"_id"].(float64); ok && int64(id) == viewer {
		return "You"
	}
	s, _ := vars[key].(string)
	return s
}

// whose returns "your" for the viewer, else "Name's".
func whose(vars map[string]any, key string, viewer int64) string {
	w := who(vars, key, viewer)
	if w == "You" {
		return "your"
	}
	return w + "'s"
}

// caption explains a moment from the viewer's side, for example
// "Rohan fooled you" or "You owe Vaibhav a cookie".
func caption(kind string, vars map[string]any, viewer int64) string {
	game, _ := vars["game"].(string)
	gameName := games.Names[game]
	reward, _ := vars["reward"].(string)
	verb := func(key, you, other string) string {
		if who(vars, key, viewer) == "You" {
			return you
		}
		return other
	}
	lower := func(s string) string {
		if s == "You" {
			return "you"
		}
		return s
	}
	switch kind {
	case content.KindCaughtLie:
		return fmt.Sprintf("%s caught %s lie", who(vars, "responder", viewer), whose(vars, "sender", viewer))
	case content.KindFooledYou:
		return fmt.Sprintf("%s fooled %s in %s", who(vars, "sender", viewer), lower(who(vars, "responder", viewer)), gameName)
	case content.KindExpired:
		return fmt.Sprintf("%s left %s %s unanswered", who(vars, "responder", viewer), whose(vars, "sender", viewer), gameName)
	case content.KindCouponOwed:
		return fmt.Sprintf("%s %s %s a %s", who(vars, "debtor", viewer), verb("debtor", "owe", "owes"), lower(who(vars, "owed_to", viewer)), reward)
	case content.KindCouponDone:
		return fmt.Sprintf("%s settled the %s for %s", who(vars, "debtor", viewer), reward, lower(who(vars, "owed_to", viewer)))
	case content.KindDareRequest:
		dare, _ := vars["dare"].(string)
		return fmt.Sprintf("%s dared %s: %s", who(vars, "owed_to", viewer), lower(who(vars, "debtor", viewer)), dare)
	case content.KindRightAnswer:
		if game == "bulls_cows" {
			return fmt.Sprintf("%s cracked %s number in Bulls and Cows", who(vars, "responder", viewer), whose(vars, "sender", viewer))
		}
		return fmt.Sprintf("%s knew %s answer in %s", who(vars, "responder", viewer), whose(vars, "sender", viewer), gameName)
	case content.KindWrongAnswer:
		if game == "bulls_cows" {
			return fmt.Sprintf("%s couldn't crack %s number in Bulls and Cows", who(vars, "responder", viewer), whose(vars, "sender", viewer))
		}
		return fmt.Sprintf("%s missed %s answer in %s", who(vars, "responder", viewer), whose(vars, "sender", viewer), gameName)
	case content.KindH2HLoss:
		return fmt.Sprintf("%s lost %s", who(vars, "loser", viewer), gameName)
	case content.KindTie:
		return fmt.Sprintf("%s and %s tied in %s", who(vars, "sender", viewer), lower(who(vars, "responder", viewer)), gameName)
	case content.KindNudge:
		return fmt.Sprintf("%s nudged %s", who(vars, "nudger", viewer), lower(who(vars, "nudged", viewer)))
	case content.KindDrawingFail:
		return fmt.Sprintf("%s couldn't guess %s drawing", who(vars, "responder", viewer), whose(vars, "sender", viewer))
	case content.KindRejected:
		return fmt.Sprintf("%s turned down %s reward: %s", who(vars, "rejecter", viewer), whose(vars, "asker", viewer), reward)
	case content.KindDareSkipped:
		return fmt.Sprintf("%s skipped a dare", who(vars, "debtor", viewer))
	case content.KindStreak:
		days, _ := vars["days"].(string)
		return fmt.Sprintf("🔥 %s-day streak: +5 credits each", days)
	case content.KindStreakEnd:
		days, _ := vars["days"].(string)
		return fmt.Sprintf("Your %s-day streak ended", days)
	case content.KindWeeklyWin, content.KindWeeklyTie, content.KindWeeklyQuiet:
		return recapCaption(vars, viewer)
	}
	return ""
}

// handleFeed: the latest dost lines between me and my friends.
func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	list, err := loadMoments(r.Context(), s.DB, u.ID, `ORDER BY m.id DESC LIMIT 10`)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"moments": list})
}

type reactReq struct {
	Kind string `json:"kind"`
}

func (s *Server) handleReact(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	var req reactReq
	if !readJSON(w, r, &req) {
		return
	}
	if req.Kind != "laugh" && req.Kind != "meh" {
		writeError(w, http.StatusBadRequest, "bad_request")
		return
	}
	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()

	var n int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM moments WHERE id = ? AND (user_a = ? OR user_b = ?)`, id, u.ID, u.ID).Scan(&n); err != nil {
		serverError(w, err)
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err := content.React(ctx, tx, id, u.ID, req.Kind); err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") || strings.Contains(err.Error(), "PRIMARY KEY") {
			writeError(w, http.StatusConflict, "already_reacted")
			return
		}
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// areFriends reports whether two players are friends.
func areFriends(ctx context.Context, q querier, a, b int64) (bool, error) {
	if a > b {
		a, b = b, a
	}
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM friendships WHERE user_a = ? AND user_b = ?`, a, b).Scan(&n)
	return n > 0, err
}

// loadPerson fetches one player's public card.
func loadPerson(ctx context.Context, q querier, id int64) (person, error) {
	p := person{ID: id}
	err := q.QueryRowContext(ctx, `SELECT name, avatar FROM users WHERE id = ?`, id).Scan(&p.Name, &p.Avatar)
	return p, err
}

// recapCaption is the weekly recap from the viewer's side, like
// "This week: You 5 – 3 Rohan · 8 games · 1 reward".
func recapCaption(vars map[string]any, viewer int64) string {
	num := func(k string) int {
		f, _ := vars[k].(float64)
		return int(f)
	}
	games, _ := vars["games"].(string)
	if games == "0" || games == "" {
		return "This week: no games"
	}
	mine, theirs, friend := num("a_wins"), num("b_wins"), vars["b"]
	if aID, _ := vars["a_id"].(float64); int64(aID) != viewer {
		mine, theirs, friend = theirs, mine, vars["a"]
	}
	out := fmt.Sprintf("📅 This week: You %d – %d %v · %s games", mine, theirs, friend, games)
	if n := num("rewards"); n == 1 {
		out += " · 1 reward"
	} else if n > 1 {
		out += fmt.Sprintf(" · %d rewards", n)
	}
	return out
}
