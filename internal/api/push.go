package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"dost/internal/content"
	"dost/internal/notifier"
)

// handlePushKey returns the public VAPID key the browser needs to
// subscribe. Empty when alerts are not set up on this server.
func (s *Server) handlePushKey(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"key": s.VAPIDPublic})
}

type subscribeReq struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// handleSubscribe saves this browser's push subscription. The same
// endpoint moves to the current player if someone else used it before.
func (s *Server) handleSubscribe(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var req subscribeReq
	if !readJSON(w, r, &req) {
		return
	}
	if !strings.HasPrefix(req.Endpoint, "https://") || len(req.Endpoint) > 1000 ||
		req.Keys.P256dh == "" || req.Keys.Auth == "" || len(req.Keys.P256dh) > 200 || len(req.Keys.Auth) > 100 {
		writeError(w, http.StatusBadRequest, "bad_subscription")
		return
	}
	ua := r.UserAgent()
	if len(ua) > 200 {
		ua = ua[:200]
	}
	if _, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (endpoint) DO UPDATE SET user_id = excluded.user_id, p256dh = excluded.p256dh,
			auth = excluded.auth, user_agent = excluded.user_agent`,
		u.ID, req.Endpoint, req.Keys.P256dh, req.Keys.Auth, ua, s.now().Unix()); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleUnsubscribe(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var req subscribeReq
	if !readJSON(w, r, &req) {
		return
	}
	if _, err := s.DB.ExecContext(r.Context(),
		`DELETE FROM push_subscriptions WHERE user_id = ? AND endpoint = ?`, u.ID, req.Endpoint); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handlePushTest sends a test alert to all of this player's devices.
func (s *Server) handlePushTest(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	if s.Notify == nil {
		writeError(w, http.StatusServiceUnavailable, "alerts_off")
		return
	}
	n, err := s.Notify.Test(r.Context(), u.ID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "push_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": n})
}

type notifySettingsView struct {
	notifier.Settings
	Types    []string `json:"types"`
	Devices  int      `json:"devices"`
	Enabled  bool     `json:"enabled"`   // alerts are set up on this server
	QuietNow bool     `json:"quiet_now"` // alerts are being held right now
}

func (s *Server) handleGetNotifySettings(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var (
		raw     string
		devices int
	)
	if err := s.DB.QueryRowContext(r.Context(), `
		SELECT notify_settings, (SELECT COUNT(*) FROM push_subscriptions WHERE user_id = users.id)
		FROM users WHERE id = ?`, u.ID).Scan(&raw, &devices); err != nil {
		serverError(w, err)
		return
	}
	set := notifier.ParseSettings(raw)
	writeJSON(w, http.StatusOK, notifySettingsView{
		Settings: set, Types: notifier.Types, QuietNow: set.Quiet(s.now()),
		Devices: devices, Enabled: s.Notify != nil && s.VAPIDPublic != "",
	})
}

func (s *Server) handlePutNotifySettings(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var in notifier.Settings
	if !readJSON(w, r, &in) {
		return
	}
	if (in.QuietStart != "" && !notifier.ValidClock(in.QuietStart)) || (in.QuietEnd != "" && !notifier.ValidClock(in.QuietEnd)) {
		writeError(w, http.StatusBadRequest, "bad_time")
		return
	}
	clean := notifier.Settings{Off: map[string]bool{}, QuietStart: in.QuietStart, QuietEnd: in.QuietEnd, Weekends: in.Weekends}
	for _, t := range notifier.Types {
		if in.Off[t] {
			clean.Off[t] = true
		}
	}
	b, _ := json.Marshal(clean)
	if _, err := s.DB.ExecContext(r.Context(), `UPDATE users SET notify_settings = ? WHERE id = ?`, string(b), u.ID); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// NudgeGap is how long before the same challenge can be nudged again.
const NudgeGap = 6 * time.Hour

// handleNudge reminds the friend whose turn it is. Once per challenge
// every 6 hours.
func (s *Server) handleNudge(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	now := s.now()
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found")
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
	if c.Status != "waiting" || c.To == nil || !c.TurnUser.Valid || c.TurnUser.Int64 == u.ID {
		writeError(w, http.StatusConflict, "cannot_nudge")
		return
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE challenges SET nudged_at = ? WHERE id = ? AND (nudged_at IS NULL OR nudged_at <= ?)`,
		now.Unix(), id, now.Add(-NudgeGap).Unix())
	if err != nil {
		serverError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusTooManyRequests, "nudged_recently")
		return
	}
	friend := c.From
	if c.From.ID == u.ID {
		friend = *c.To
	}
	vars := map[string]any{"nudger_id": u.ID, "nudger": u.Name, "nudged_id": friend.ID, "nudged": friend.Name, "game": c.Game}
	mid, err := content.AddMoment(ctx, tx, content.NewMoment{
		UserA: u.ID, UserB: friend.ID, ChallengeID: c.ID, Kind: content.KindNudge, SaidBy: u.ID, Vars: vars,
	}, now)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	s.alertSimple(ctx, friend.ID, notifier.TypeNudge, u.Name+" nudged you", s.lineFor(ctx, mid), challengeURL(c.ID), challengeTag(c.ID))
	w.WriteHeader(http.StatusNoContent)
}
