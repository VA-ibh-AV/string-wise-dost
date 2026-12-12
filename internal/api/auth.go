package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	cookieName  = "dost_session"
	sessionLife = 30 * 24 * time.Hour
	maxBadPINs  = 5
	lockTime    = 10 * time.Minute
)

// bcryptCost is a variable so tests can lower it.
var bcryptCost = bcrypt.DefaultCost

// dummyHash is compared against when the name does not exist, so a
// wrong name takes as long as a wrong PIN.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("0000"), bcrypt.DefaultCost)

// Validation errors, also used as API error codes.
var (
	ErrBadName   = errors.New("bad_name")
	ErrBadPIN    = errors.New("bad_pin")
	ErrBadAvatar = errors.New("bad_avatar")
	ErrNameTaken = errors.New("name_taken")
)

// ValidName trims a player name and checks it: 2 to 20 characters,
// letters, digits, spaces, dot, dash and underscore.
func ValidName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	n := utf8.RuneCountInString(name)
	if n < 2 || n > 20 {
		return "", ErrBadName
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '.' || r == '-' || r == '_') {
			return "", ErrBadName
		}
	}
	return name, nil
}

// ValidPIN checks for exactly 4 ASCII digits.
func ValidPIN(pin string) error {
	if len(pin) != 4 {
		return ErrBadPIN
	}
	for i := 0; i < 4; i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return ErrBadPIN
		}
	}
	return nil
}

// ValidAvatar accepts one short emoji sequence (it may be several code
// points, such as a skin tone or a ZWJ sequence).
func ValidAvatar(a string) error {
	if a == "" {
		return nil // no emoji: the app shows initials
	}
	if len(a) > 32 || strings.ContainsAny(a, " \t\r\n") {
		return ErrBadAvatar
	}
	for _, r := range a {
		if r < 0x80 { // no plain ASCII letters, digits or symbols
			return ErrBadAvatar
		}
	}
	return nil
}

// querier is satisfied by *sql.DB and *sql.Tx.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// CreateUser validates and inserts a player. It is used by signup and
// by the `dost adduser` command that creates the first player.
func CreateUser(ctx context.Context, q querier, name, pin, avatar string, now time.Time) (int64, error) {
	name, err := ValidName(name)
	if err != nil {
		return 0, err
	}
	if err := ValidPIN(pin); err != nil {
		return 0, err
	}
	if err := ValidAvatar(avatar); err != nil {
		return 0, err
	}
	var exists int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE name = ?`, name).Scan(&exists); err != nil {
		return 0, err
	}
	if exists > 0 {
		return 0, ErrNameTaken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcryptCost)
	if err != nil {
		return 0, err
	}
	res, err := q.ExecContext(ctx,
		`INSERT INTO users (name, pin_hash, avatar, created_at) VALUES (?, ?, ?, ?)`,
		name, string(hash), avatar, now.Unix())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, ErrNameTaken
		}
		return 0, err
	}
	return res.LastInsertId()
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return hex.EncodeToString(b)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// newSession stores a session and returns the raw cookie value.
func (s *Server) newSession(ctx context.Context, q querier, userID int64) (string, error) {
	token := randomHex(32)
	_, err := q.ExecContext(ctx,
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		hashToken(token), userID, s.now().Add(sessionLife).Unix())
	return token, err
}

func (s *Server) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionLife / time.Second),
		HttpOnly: true,
		Secure:   s.SecureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.SecureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

// ---- handlers ----

type signupReq struct {
	Name   string `json:"name"`
	PIN    string `json:"pin"`
	Avatar string `json:"avatar"`
	Code   string `json:"code"`
}

// handleSignup creates a player from an invite, makes the inviter and
// the new player friends, and logs the new player in.
func (s *Server) handleSignup(w http.ResponseWriter, r *http.Request) {
	var req signupReq
	if !readJSON(w, r, &req) {
		return
	}
	ctx := r.Context()
	now := s.now()

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()

	inviter, status, code := checkInvite(ctx, tx, req.Code, now)
	if code != "" {
		writeError(w, status, code)
		return
	}

	userID, err := CreateUser(ctx, tx, req.Name, req.PIN, req.Avatar, now)
	switch {
	case errors.Is(err, ErrBadName), errors.Is(err, ErrBadPIN), errors.Is(err, ErrBadAvatar):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, ErrNameTaken):
		writeError(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		serverError(w, err)
		return
	}

	res, err := tx.ExecContext(ctx,
		`UPDATE invites SET used_by = ? WHERE code = ? AND used_by IS NULL AND expires_at > ?`,
		userID, req.Code, now.Unix())
	if err != nil {
		serverError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n != 1 {
		writeError(w, http.StatusGone, "invite_used")
		return
	}

	if err := addFriendship(ctx, tx, inviter.ID, userID, now); err != nil {
		serverError(w, err)
		return
	}

	challengeID, err := attachInviteChallenge(ctx, tx, req.Code, userID, now)
	if err != nil {
		serverError(w, err)
		return
	}

	token, err := s.newSession(ctx, tx, userID)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	s.setCookie(w, token)
	out := map[string]any{"id": userID}
	if challengeID != 0 {
		out["challenge_id"] = challengeID
	}
	writeJSON(w, http.StatusCreated, out)
}

func addFriendship(ctx context.Context, q querier, a, b int64, now time.Time) error {
	if a > b {
		a, b = b, a
	}
	_, err := q.ExecContext(ctx,
		`INSERT OR IGNORE INTO friendships (user_a, user_b, created_at) VALUES (?, ?, ?)`,
		a, b, now.Unix())
	return err
}

type loginReq struct {
	Name string `json:"name"`
	PIN  string `json:"pin"`
}

// handleLogin checks name and PIN. After maxBadPINs wrong PINs in a
// row the name is locked for lockTime.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if !readJSON(w, r, &req) {
		return
	}
	ctx := r.Context()
	now := s.now()
	name := strings.Join(strings.Fields(req.Name), " ")

	var (
		id          int64
		hash        string
		failed      int
		lockedUntil int64
	)
	err := s.DB.QueryRowContext(ctx,
		`SELECT id, pin_hash, failed_pins, locked_until FROM users WHERE name = ?`, name).
		Scan(&id, &hash, &failed, &lockedUntil)
	if errors.Is(err, sql.ErrNoRows) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(req.PIN))
		writeError(w, http.StatusUnauthorized, "wrong_pin")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	if lockedUntil > now.Unix() {
		writeJSON(w, http.StatusLocked, map[string]any{"error": "locked", "retry_after": lockedUntil - now.Unix()})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.PIN)) != nil {
		failed++
		if failed >= maxBadPINs {
			until := now.Add(lockTime).Unix()
			if _, err := s.DB.ExecContext(ctx,
				`UPDATE users SET failed_pins = 0, locked_until = ? WHERE id = ?`, until, id); err != nil {
				serverError(w, err)
				return
			}
			writeJSON(w, http.StatusLocked, map[string]any{"error": "locked", "retry_after": until - now.Unix()})
			return
		}
		if _, err := s.DB.ExecContext(ctx, `UPDATE users SET failed_pins = ? WHERE id = ?`, failed, id); err != nil {
			serverError(w, err)
			return
		}
		writeError(w, http.StatusUnauthorized, "wrong_pin")
		return
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET failed_pins = 0, locked_until = 0 WHERE id = ?`, id); err != nil {
		serverError(w, err)
		return
	}
	// Housekeeping: drop expired sessions of every player.
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		serverError(w, err)
		return
	}
	token, err := s.newSession(ctx, tx, id)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	s.setCookie(w, token)
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if _, err := s.DB.ExecContext(r.Context(), `DELETE FROM sessions WHERE token = ?`, hashToken(c.Value)); err != nil {
			serverError(w, err)
			return
		}
	}
	s.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
