// Package api holds the JSON REST API.
package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dost/internal/ai"
	"dost/internal/notifier"
)

// Server holds what the handlers need.
type Server struct {
	DB *sql.DB
	// BaseURL is the public site address, used to build invite links.
	BaseURL string
	// SecureCookie marks the session cookie Secure. Turn off only for local http dev.
	SecureCookie bool
	// AI writes theme packs; nil turns packs off.
	AI ai.Generator
	// SyncAI cooks packs inside the request (tests) instead of in the background.
	SyncAI bool
	// Notify sends push alerts; nil turns alerts off.
	Notify *notifier.Notifier
	// VAPIDPublic is the public push key handed to browsers.
	VAPIDPublic string
	// DrawingsDir is the folder for Scribble drawings.
	DrawingsDir string
	// Now returns the current time; tests replace it.
	Now func() time.Time
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Handler returns the router for every /api/ route.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Open routes.
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/invites/{code}", s.handleCheckInvite)
	mux.HandleFunc("POST /api/signup", s.handleSignup)
	mux.HandleFunc("POST /api/login", s.handleLogin)

	// Routes that need a session.
	mux.Handle("POST /api/invites", s.auth(s.handleCreateInvite))
	mux.Handle("POST /api/logout", s.auth(s.handleLogout))
	mux.Handle("GET /api/me", s.auth(s.handleMe))
	mux.Handle("POST /api/me/seen", s.auth(s.handleSeen))
	mux.Handle("PUT /api/me/avatar", s.auth(s.handleAvatar))
	mux.Handle("GET /api/friends", s.auth(s.handleFriends))

	mux.Handle("POST /api/challenges", s.auth(s.handleCreateChallenge))
	mux.Handle("GET /api/inbox", s.auth(s.handleInbox))
	mux.Handle("GET /api/challenges/{id}", s.auth(s.handleGetChallenge))
	mux.Handle("POST /api/challenges/{id}/respond", s.auth(s.handleRespond))
	mux.Handle("POST /api/challenges/{id}/move", s.auth(s.handleMove))
	mux.Handle("POST /api/challenges/{id}/react", s.auth(s.handleGameReact))
	mux.Handle("POST /api/challenges/{id}/replies", s.auth(s.handleReply))
	mux.Handle("DELETE /api/challenges/{id}/replies/{rid}", s.auth(s.handleDeleteReply))
	mux.Handle("POST /api/drawings", s.auth(s.handleUploadDrawing))
	mux.Handle("POST /api/challenges/{id}/nudge", s.auth(s.handleNudge))
	mux.Handle("GET /api/friends/{id}/stats", s.auth(s.handleStats))
	mux.Handle("GET /api/friends/{id}/packs", s.auth(s.handlePacks))
	mux.Handle("POST /api/friends/{id}/packs", s.auth(s.handleCreatePack))
	mux.Handle("GET /api/packs/{id}", s.auth(s.handleGetPack))
	mux.Handle("POST /api/packs/{id}/items/{item}/remove", s.auth(s.handleRemovePackItem))
	mux.Handle("POST /api/packs/{id}/approve", s.auth(s.handleApprovePack))
	mux.Handle("POST /api/packs/{id}/reject", s.auth(s.handleRejectPack))
	mux.Handle("GET /api/push/key", s.auth(s.handlePushKey))
	mux.Handle("POST /api/push/subscribe", s.auth(s.handleSubscribe))
	mux.Handle("DELETE /api/push/subscribe", s.auth(s.handleUnsubscribe))
	mux.Handle("POST /api/push/test", s.auth(s.handlePushTest))
	mux.Handle("GET /api/me/notifications", s.auth(s.handleGetNotifySettings))
	mux.Handle("PUT /api/me/notifications", s.auth(s.handlePutNotifySettings))
	mux.Handle("GET /api/drawings/{id}", s.auth(s.handleGetDrawing))
	mux.Handle("GET /api/feed", s.auth(s.handleFeed))
	mux.Handle("GET /api/prompts", s.auth(s.handlePrompts))
	mux.Handle("POST /api/moments/{id}/react", s.auth(s.handleReact))

	mux.Handle("GET /api/credits/history", s.auth(s.handleCreditHistory))
	mux.Handle("GET /api/friends/{id}/rewards", s.auth(s.handleRewards))
	mux.Handle("POST /api/friends/{id}/rewards", s.auth(s.handleProposeReward))
	mux.Handle("POST /api/rewards/{id}/change", s.auth(s.handleChangeReward))
	mux.Handle("POST /api/rewards/{id}/remove", s.auth(s.handleRemoveReward))
	mux.Handle("POST /api/rewards/{id}/approve", s.auth(s.handleApproveReward))
	mux.Handle("POST /api/rewards/{id}/reject", s.auth(s.handleRejectReward))
	mux.Handle("POST /api/coupons", s.auth(s.handleRedeem))
	mux.Handle("GET /api/coupons", s.auth(s.handleCoupons))
	mux.Handle("POST /api/coupons/{id}/done", s.auth(s.handleCouponDone))
	mux.Handle("POST /api/coupons/{id}/skip", s.auth(s.handleCouponSkip))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found")
	})

	return sameOriginOnly(mux)
}

// sameOriginOnly refuses state-changing requests sent from other sites.
// The session cookie is SameSite=Lax, and this check covers the rest.
func sameOriginOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		switch r.Header.Get("Sec-Fetch-Site") {
		case "", "same-origin", "none":
		default:
			writeError(w, http.StatusForbidden, "cross_site")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(u.Host, r.Host) {
				writeError(w, http.StatusForbidden, "cross_site")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// ---- JSON helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

// writeError sends {"error": code}. The frontend turns each code into
// a friendly line, so codes are stable identifiers, not messages.
func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "server_error")
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}

// ---- session context ----

type ctxKey struct{}

// User is the logged-in player attached to a request.
type User struct {
	ID     int64
	Name   string
	Avatar string
}

func currentUser(r *http.Request) User {
	return r.Context().Value(ctxKey{}).(User)
}

// auth loads the player from the session cookie or answers 401.
func (s *Server) auth(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "not_logged_in")
			return
		}
		var u User
		err = s.DB.QueryRowContext(r.Context(), `
			SELECT u.id, u.name, u.avatar
			FROM sessions s JOIN users u ON u.id = s.user_id
			WHERE s.token = ? AND s.expires_at > ?`,
			hashToken(c.Value), s.now().Unix()).Scan(&u.ID, &u.Name, &u.Avatar)
		if errors.Is(err, sql.ErrNoRows) {
			s.clearCookie(w)
			writeError(w, http.StatusUnauthorized, "not_logged_in")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		s.Notify.Seen(u.ID)
		h(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}
