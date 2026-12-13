package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"dost/internal/content"
	"dost/internal/credits"
	"dost/internal/games"
	"dost/internal/notifier"
)

// PacksPerDay is how many theme packs a pair can make per India day.
const PacksPerDay = 2

// MaxTheme is the longest theme a player can type.
const MaxTheme = 150

// PackGames are the games that can have theme packs.
var PackGames = map[string]bool{"scribble": true, "emoji_guess": true, "would_you_rather": true, "know_me": true, "trivia": true, "dialogue": true}

type packView struct {
	ID        int64        `json:"id"`
	Game      string       `json:"game"`
	Theme     string       `json:"theme"`
	Status    string       `json:"status"`
	Mine      bool         `json:"mine"` // I made it
	Friend    person       `json:"friend"`
	CreatedAt int64        `json:"created_at"`
	Items     []promptView `json:"items,omitempty"`
	Count     int          `json:"count"`
	Custom    bool         `json:"custom,omitempty"` // the pair's "Our questions" deck
}

type packRow struct {
	ID           int64
	UserA, UserB int64
	Game, Theme  string
	Status       string
	CreatedBy    int64
	CreatedAt    int64
	Custom       bool
}

func loadPack(ctx context.Context, q querier, id, viewer int64) (packRow, error) {
	var p packRow
	err := q.QueryRowContext(ctx, `
		SELECT id, user_a, user_b, game, theme, status, created_by, created_at, custom FROM packs
		WHERE id = ? AND (user_a = ? OR user_b = ?)`, id, viewer, viewer).
		Scan(&p.ID, &p.UserA, &p.UserB, &p.Game, &p.Theme, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.Custom)
	return p, err
}

func (p packRow) other(viewer int64) int64 {
	if p.UserA == viewer {
		return p.UserB
	}
	return p.UserA
}

func (s *Server) packView(ctx context.Context, p packRow, viewer int64, withItems bool) (packView, error) {
	friend, err := loadPerson(ctx, s.DB, p.other(viewer))
	if err != nil {
		return packView{}, err
	}
	v := packView{ID: p.ID, Game: p.Game, Theme: p.Theme, Status: p.Status, Mine: p.CreatedBy == viewer, Friend: friend, CreatedAt: p.CreatedAt, Custom: p.Custom}
	rows, err := s.DB.QueryContext(ctx, `SELECT id, text, COALESCE(options, '[]') FROM prompts WHERE pack_id = ? ORDER BY id`, p.ID)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			pv   promptView
			opts string
		)
		if err := rows.Scan(&pv.ID, &pv.Question, &opts); err != nil {
			return v, err
		}
		_ = json.Unmarshal([]byte(opts), &pv.Options)
		if games.QuizGames[p.Game] {
			// The right option is stored first: do not give it away.
			rand.Shuffle(len(pv.Options), func(i, j int) { pv.Options[i], pv.Options[j] = pv.Options[j], pv.Options[i] })
		}
		v.Count++
		if withItems {
			v.Items = append(v.Items, pv)
		}
	}
	return v, rows.Err()
}

// handlePacks lists a pair's packs (not rejected or failed ones older
// than a day), optionally for one game, and how many can still be made today.
func (s *Server) handlePacks(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	friendID, ok := s.friendFromPath(w, r)
	if !ok {
		return
	}
	a, b := pair(u.ID, friendID)
	game := r.URL.Query().Get("game")
	now := s.now()
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, user_a, user_b, game, theme, status, created_by, created_at, custom FROM packs
		WHERE user_a = ? AND user_b = ? AND (? = '' OR game = ?)
		  AND (status NOT IN ('rejected', 'failed') OR created_at > ?)
		ORDER BY custom DESC, id DESC`, a, b, game, game, now.Add(-24*time.Hour).Unix())
	if err != nil {
		serverError(w, err)
		return
	}
	var list []packRow
	for rows.Next() {
		var p packRow
		if err := rows.Scan(&p.ID, &p.UserA, &p.UserB, &p.Game, &p.Theme, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.Custom); err != nil {
			rows.Close()
			serverError(w, err)
			return
		}
		list = append(list, p)
	}
	rows.Close()
	out := []packView{}
	for _, p := range list {
		v, err := s.packView(ctx, p, u.ID, false)
		if err != nil {
			serverError(w, err)
			return
		}
		out = append(out, v)
	}
	used, err := packsToday(ctx, s.DB, a, b, now)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"packs": out, "left_today": max(0, PacksPerDay-used), "enabled": s.AI != nil,
	})
}

func packsToday(ctx context.Context, q querier, a, b int64, now time.Time) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM packs WHERE user_a = ? AND user_b = ? AND created_at >= ? AND status != 'failed' AND custom = 0`,
		a, b, credits.DayStart(now).Unix()).Scan(&n)
	return n, err
}

// handleCreatePack starts cooking a theme pack. The AI works in the
// background; the app polls GET /api/packs/{id}.
func (s *Server) handleCreatePack(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	friendID, ok := s.friendFromPath(w, r)
	if !ok {
		return
	}
	if s.AI == nil {
		writeError(w, http.StatusServiceUnavailable, "ai_off")
		return
	}
	var req struct {
		Game  string `json:"game"`
		Theme string `json:"theme"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Theme = strings.Join(strings.Fields(req.Theme), " ")
	if !PackGames[req.Game] {
		writeError(w, http.StatusBadRequest, "bad_game")
		return
	}
	if n := utf8.RuneCountInString(req.Theme); n < 2 || n > MaxTheme {
		writeError(w, http.StatusBadRequest, "bad_theme")
		return
	}
	now := s.now()
	a, b := pair(u.ID, friendID)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	if used, err := packsToday(ctx, tx, a, b, now); err != nil {
		serverError(w, err)
		return
	} else if used >= PacksPerDay {
		writeError(w, http.StatusTooManyRequests, "too_many_packs")
		return
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO packs (user_a, user_b, game, theme, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		a, b, req.Game, req.Theme, u.ID, now.Unix())
	if err != nil {
		serverError(w, err)
		return
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	cook := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		s.cookPack(ctx, id, u.ID, friendID)
	}
	if s.SyncAI {
		cook()
	} else {
		go cook()
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"id": id})
}

// cookPack runs the AI for a pack and tells both friends when it is ready.
func (s *Server) cookPack(ctx context.Context, id, creator, friend int64) {
	err := content.CookPack(ctx, s.DB, s.AI, id, s.now)
	if err != nil {
		log.Printf("pack %d: %v", id, err)
	}
	p, lerr := loadPack(ctx, s.DB, id, creator)
	if lerr != nil {
		return
	}
	name := games.Names[p.Game]
	url := fmt.Sprintf("/packs/%d", id)
	switch p.Status {
	case "preview":
		var creatorName string
		_ = s.DB.QueryRowContext(ctx, `SELECT name FROM users WHERE id = ?`, creator).Scan(&creatorName)
		s.alertSimple(ctx, friend, notifier.TypeApproval, fmt.Sprintf("%s made a %s pack: %s", creatorName, name, p.Theme),
			"Take a look and approve it, or reject it.", url, fmt.Sprintf("pack%d", id))
	case "failed":
		s.alertSimple(ctx, creator, notifier.TypeApproval, "Couldn't make your pack",
			fmt.Sprintf("%q didn't work out. Try another theme.", p.Theme), url, fmt.Sprintf("pack%d", id))
	}
}

func (s *Server) packFromPath(w http.ResponseWriter, r *http.Request) (packRow, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return packRow{}, false
	}
	p, err := loadPack(r.Context(), s.DB, id, currentUser(r).ID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return p, false
	}
	if err != nil {
		serverError(w, err)
		return p, false
	}
	return p, true
}

func (s *Server) writePack(w http.ResponseWriter, r *http.Request, id int64, status int) {
	u := currentUser(r)
	p, err := loadPack(r.Context(), s.DB, id, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	v, err := s.packView(r.Context(), p, u.ID, true)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, status, v)
}

func (s *Server) handleGetPack(w http.ResponseWriter, r *http.Request) {
	p, ok := s.packFromPath(w, r)
	if !ok {
		return
	}
	s.writePack(w, r, p.ID, http.StatusOK)
}

// handleRemovePackItem drops an item during the preview. Either friend
// can remove items; a pack keeps at least content.PackMin.
func (s *Server) handleRemovePackItem(w http.ResponseWriter, r *http.Request) {
	p, ok := s.packFromPath(w, r)
	if !ok {
		return
	}
	if p.Status != "preview" && !p.Custom {
		writeError(w, http.StatusConflict, "pack_not_in_preview")
		return
	}
	itemID, err := strconv.ParseInt(r.PathValue("item"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	ctx := r.Context()
	var n int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM prompts WHERE pack_id = ?`, p.ID).Scan(&n); err != nil {
		serverError(w, err)
		return
	}
	if n <= content.PackMin && !p.Custom {
		writeError(w, http.StatusConflict, "pack_too_small")
		return
	}
	res, err := s.DB.ExecContext(ctx, `DELETE FROM prompts WHERE id = ? AND pack_id = ?`, itemID, p.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	if k, _ := res.RowsAffected(); k == 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	s.writePack(w, r, p.ID, http.StatusOK)
}

// answerPack approves or rejects a pack. Making the pack counts as the
// creator's approval, so only the friend answers.
func (s *Server) answerPack(w http.ResponseWriter, r *http.Request, approve bool) {
	u := currentUser(r)
	p, ok := s.packFromPath(w, r)
	if !ok {
		return
	}
	if p.Status != "preview" {
		writeError(w, http.StatusConflict, "pack_not_in_preview")
		return
	}
	if p.CreatedBy == u.ID {
		writeError(w, http.StatusForbidden, "not_your_turn")
		return
	}
	ctx := r.Context()
	status := "approved"
	if !approve {
		status = "rejected"
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE packs SET status = ? WHERE id = ? AND status = 'preview'`, status, p.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusConflict, "pack_not_in_preview")
		return
	}
	if !approve {
		if _, err := s.DB.ExecContext(ctx, `DELETE FROM prompts WHERE pack_id = ?`, p.ID); err != nil {
			serverError(w, err)
			return
		}
	}
	title := fmt.Sprintf("%s approved your %s pack", u.Name, p.Theme)
	body := "It's a new deck in " + games.Names[p.Game] + ". Chaliye, ek game ho jaaye!"
	if !approve {
		title, body = fmt.Sprintf("%s rejected your %s pack", u.Name, p.Theme), "Try another theme."
	}
	s.alertSimple(ctx, p.CreatedBy, notifier.TypeApproval, title, body, fmt.Sprintf("/packs/%d", p.ID), fmt.Sprintf("pack%d", p.ID))
	s.writePack(w, r, p.ID, http.StatusOK)
}

func (s *Server) handleApprovePack(w http.ResponseWriter, r *http.Request) { s.answerPack(w, r, true) }
func (s *Server) handleRejectPack(w http.ResponseWriter, r *http.Request)  { s.answerPack(w, r, false) }

// packsWaiting lists packs that need the viewer: previews made by a
// friend, for the Inbox.
func (s *Server) packsWaiting(ctx context.Context, viewer int64) ([]packView, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, user_a, user_b, game, theme, status, created_by, created_at, custom FROM packs
		WHERE (user_a = ? OR user_b = ?) AND status = 'preview' AND created_by != ?
		ORDER BY id DESC`, viewer, viewer, viewer)
	if err != nil {
		return nil, err
	}
	var list []packRow
	for rows.Next() {
		var p packRow
		if err := rows.Scan(&p.ID, &p.UserA, &p.UserB, &p.Game, &p.Theme, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.Custom); err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, p)
	}
	rows.Close()
	out := []packView{}
	for _, p := range list {
		v, err := s.packView(ctx, p, viewer, false)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// packForPrompts checks a deck a player picked: an approved pack of
// this pair and game. It returns 0 for the Classic deck.
func packForPrompts(ctx context.Context, q querier, raw string, game string, a, b int64) (int64, error) {
	if raw == "" || raw == "0" {
		return 0, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, games.ErrBadMove
	}
	var n int
	if err := q.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM packs WHERE id = ? AND game = ? AND user_a = ? AND user_b = ? AND status = 'approved'`,
		id, game, a, b).Scan(&n); err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, games.ErrBadMove
	}
	return id, nil
}
