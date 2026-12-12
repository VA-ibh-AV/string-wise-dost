package api

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"
)

// inviteLife is how long an unused invite link works. Each link works once.
const inviteLife = 7 * 24 * time.Hour

func newInviteCode() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b) // 16 URL-safe characters
}

func (s *Server) handleCreateInvite(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	now := s.now()
	code := newInviteCode()
	expires := now.Add(inviteLife)
	if _, err := s.DB.ExecContext(r.Context(),
		`INSERT INTO invites (code, from_user, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		code, u.ID, expires.Unix(), now.Unix()); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"code":       code,
		"url":        strings.TrimRight(s.BaseURL, "/") + "/i/" + code,
		"expires_at": expires.Unix(),
	})
}

type inviter struct {
	ID     int64  `json:"-"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	Game   string `json:"game,omitempty"` // set when the invite carries a challenge
}

// checkInvite looks up a code. On failure it returns an HTTP status and
// an error code; on success code is "".
func checkInvite(ctx context.Context, q querier, code string, now time.Time) (inviter, int, string) {
	var (
		inv     inviter
		usedBy  sql.NullInt64
		expires int64
	)
	err := q.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.avatar, i.used_by, i.expires_at, COALESCE(c.game, '')
		FROM invites i JOIN users u ON u.id = i.from_user
		LEFT JOIN challenges c ON c.id = i.challenge_id
		WHERE i.code = ?`, code).Scan(&inv.ID, &inv.Name, &inv.Avatar, &usedBy, &expires, &inv.Game)
	if errors.Is(err, sql.ErrNoRows) {
		return inv, http.StatusNotFound, "invite_not_found"
	}
	if err != nil {
		return inv, http.StatusInternalServerError, "server_error"
	}
	if usedBy.Valid {
		return inv, http.StatusGone, "invite_used"
	}
	if expires <= now.Unix() {
		return inv, http.StatusGone, "invite_expired"
	}
	return inv, 0, ""
}

func (s *Server) handleCheckInvite(w http.ResponseWriter, r *http.Request) {
	inv, status, code := checkInvite(r.Context(), s.DB, r.PathValue("code"), s.now())
	if code != "" {
		writeError(w, status, code)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"from": inv})
}
