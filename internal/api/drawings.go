package api

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

// MaxDrawing caps one uploaded drawing. The app aims for under 200 KB.
const MaxDrawing = 300 << 10

// sniffImage accepts only WebP and PNG, judged from the first bytes.
func sniffImage(b []byte) (mime, ext string, ok bool) {
	switch {
	case len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp", ".webp", true
	case len(b) >= 8 && bytes.Equal(b[:8], []byte("\x89PNG\r\n\x1a\n")):
		return "image/png", ".png", true
	}
	return "", "", false
}

// handleUploadDrawing saves a Scribble drawing (the raw image as the
// request body) and returns its id. It stays private to the player who
// drew it until it is sent in a challenge.
func (s *Server) handleUploadDrawing(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	if s.DrawingsDir == "" {
		writeError(w, http.StatusServiceUnavailable, "drawings_off")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxDrawing+1))
	if err != nil || len(body) > MaxDrawing {
		writeError(w, http.StatusRequestEntityTooLarge, "drawing_too_big")
		return
	}
	mime, ext, ok := sniffImage(body)
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_drawing")
		return
	}
	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		serverError(w, err)
		return
	}
	name := hex.EncodeToString(rnd[:]) + ext
	if err := os.MkdirAll(s.DrawingsDir, 0o755); err != nil {
		serverError(w, err)
		return
	}
	path := filepath.Join(s.DrawingsDir, name)
	if err := os.WriteFile(path, body, 0o644); err != nil {
		serverError(w, err)
		return
	}
	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO drawings (user_id, file, mime, bytes, created_at) VALUES (?, ?, ?, ?, ?)`,
		u.ID, name, mime, len(body), s.now().Unix())
	if err != nil {
		os.Remove(path)
		serverError(w, err)
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// handleGetDrawing serves a drawing to the player who drew it and to the
// two players of the challenge it was sent in.
func (s *Server) handleGetDrawing(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	var file, mime string
	err = s.DB.QueryRowContext(r.Context(), `
		SELECT d.file, d.mime FROM drawings d
		LEFT JOIN challenges c ON c.id = d.challenge_id
		WHERE d.id = ? AND (d.user_id = ? OR c.from_user = ? OR c.to_user = ?)`,
		id, u.ID, u.ID, u.ID).Scan(&file, &mime)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	f, err := os.Open(filepath.Join(s.DrawingsDir, filepath.Base(file)))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	io.Copy(w, f)
}
