package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dost/internal/content"
	"dost/internal/credits"
	"dost/internal/games"
	"dost/internal/streaks"
)

type createChallengeReq struct {
	Game     string          `json:"game"`
	FriendID int64           `json:"friend_id"`
	Invite   bool            `json:"invite"` // friend not on Dost yet: send with a new invite link
	Payload  json.RawMessage `json:"payload"`
	Answer   json.RawMessage `json:"answer"`
	// Save, for a question the player wrote, adds it to the pair's "Our
	// questions" deck. Missing means yes.
	Save *bool `json:"save"`
}

// handleCreateChallenge sends a challenge to a friend, or creates it with
// an invite link for a friend who is not on Dost yet. The 24-hour timer
// for an invite challenge starts when the friend joins.
func (s *Server) handleCreateChallenge(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var req createChallengeReq
	if !readJSON(w, r, &req) {
		return
	}
	game, ok := games.Enabled[req.Game]
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_game")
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

	// Theme pack items can only be used by the pair that owns the pack.
	var pa, pb int64
	if !req.Invite {
		pa, pb = pair(u.ID, req.FriendID)
	}
	promptID, rawPayload, serverAnswer, err := resolvePrompt(ctx, tx, req.Game, req.Payload, req.Answer, pa, pb)
	if err != nil {
		if errors.Is(err, games.ErrBadMove) {
			writeError(w, http.StatusBadRequest, "bad_move")
		} else {
			serverError(w, err)
		}
		return
	}
	rawAnswer := req.Answer
	if serverAnswer != nil {
		rawAnswer = serverAnswer
	}
	payload, answer, err := game.Validate(rawPayload, rawAnswer)
	var me games.MoveError
	if errors.As(err, &me) {
		writeError(w, http.StatusBadRequest, string(me))
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_move")
		return
	}
	// A Scribble drawing must be the sender's own, and not sent before.
	var clue games.Clue
	if req.Game == "scribble" {
		_ = json.Unmarshal(payload, &clue)
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM drawings WHERE id = ? AND user_id = ? AND challenge_id IS NULL`,
			clue.DrawingID, u.ID).Scan(&n); err != nil {
			serverError(w, err)
			return
		}
		if n == 0 {
			writeError(w, http.StatusBadRequest, "bad_move")
			return
		}
	}

	var (
		toUser, expires any
		code            string
	)
	if req.Invite {
		code = newInviteCode()
	} else {
		ok, err := areFriends(ctx, tx, u.ID, req.FriendID)
		if err != nil {
			serverError(w, err)
			return
		}
		if !ok || req.FriendID == u.ID {
			writeError(w, http.StatusForbidden, "not_friends")
			return
		}
		toUser = req.FriendID
		expires = now.Add(games.ChallengeLife).Unix()
	}
	if CustomGames[req.Game] && promptID == 0 && !req.Invite && (req.Save == nil || *req.Save) {
		var q games.Question
		_ = json.Unmarshal(payload, &q)
		if promptID, err = saveOwnQuestion(ctx, tx, req.Game, u.ID, req.FriendID, q, now); err != nil {
			serverError(w, err)
			return
		}
		q.PromptID = promptID
		payload, _ = json.Marshal(q)
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO challenges (game, from_user, to_user, turn_user, payload, answer, created_at, expires_at, invite_code)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Game, u.ID, toUser, toUser, string(payload), string(answer), now.Unix(), expires, nullStr(code))
	if err != nil {
		serverError(w, err)
		return
	}
	id, _ := res.LastInsertId()

	if clue.DrawingID != 0 {
		if _, err := tx.ExecContext(ctx, `UPDATE drawings SET challenge_id = ? WHERE id = ?`, id, clue.DrawingID); err != nil {
			serverError(w, err)
			return
		}
	}
	if promptID != 0 && !req.Invite {
		if err := markPromptSeen(ctx, tx, u.ID, req.FriendID, promptID, now); err != nil {
			serverError(w, err)
			return
		}
	}
	if games.QuizGames[req.Game] && !req.Invite {
		var qp games.QuizPayload
		_ = json.Unmarshal(payload, &qp)
		for _, q := range qp.Questions {
			if err := markPromptSeen(ctx, tx, u.ID, req.FriendID, q.PromptID, now); err != nil {
				serverError(w, err)
				return
			}
		}
	}

	out := map[string]any{"id": id}
	if req.Invite {
		expiresInvite := now.Add(inviteLife)
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO invites (code, from_user, expires_at, created_at, challenge_id) VALUES (?, ?, ?, ?, ?)`,
			code, u.ID, expiresInvite.Unix(), now.Unix(), id); err != nil {
			serverError(w, err)
			return
		}
		out["invite_url"] = strings.TrimRight(s.BaseURL, "/") + "/i/" + code
		out["invite_expires_at"] = expiresInvite.Unix()
	}

	if err := credits.ForPlay(ctx, tx, u.ID, credits.ReasonSend, id, now); err != nil {
		serverError(w, err)
		return
	}
	if !req.Invite {
		if _, err := streaks.Played(ctx, tx, u.ID, req.FriendID, now); err != nil {
			serverError(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	if !req.Invite {
		s.alertYourTurn(ctx, id, req.FriendID)
	}
	writeJSON(w, http.StatusCreated, out)
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ---- views ----

type challengeRow struct {
	ID         int64
	Game       string
	From       person
	To         *person
	TurnUser   sql.NullInt64
	Payload    string
	Answer     string
	Response   sql.NullString
	Status     string
	CreatedAt  int64
	ExpiresAt  sql.NullInt64
	FinishedAt sql.NullInt64
	InviteCode sql.NullString
	PackID     sql.NullInt64 // theme pack the prompt came from, if any
}

const challengeSelect = `
	SELECT c.id, c.game, c.from_user, fu.name, fu.avatar,
	       c.to_user, COALESCE(tu.name, ''), COALESCE(tu.avatar, ''),
	       c.turn_user, c.payload, c.answer, c.response, c.status,
	       c.created_at, c.expires_at, c.finished_at, c.invite_code,
	       (SELECT p.pack_id FROM prompts p WHERE p.id = json_extract(c.payload, '$.prompt_id'))
	FROM challenges c
	JOIN users fu ON fu.id = c.from_user
	LEFT JOIN users tu ON tu.id = c.to_user `

func scanChallenge(sc interface{ Scan(...any) error }) (challengeRow, error) {
	var (
		c      challengeRow
		toID   sql.NullInt64
		toName string
		toAv   string
	)
	err := sc.Scan(&c.ID, &c.Game, &c.From.ID, &c.From.Name, &c.From.Avatar,
		&toID, &toName, &toAv, &c.TurnUser, &c.Payload, &c.Answer, &c.Response, &c.Status,
		&c.CreatedAt, &c.ExpiresAt, &c.FinishedAt, &c.InviteCode, &c.PackID)
	if toID.Valid {
		c.To = &person{ID: toID.Int64, Name: toName, Avatar: toAv}
	}
	return c, err
}

// summary is one row in the inbox.
type summary struct {
	ID         int64   `json:"id"`
	Game       string  `json:"game"`
	Status     string  `json:"status"`
	Mine       bool    `json:"mine"` // I sent it
	Friend     *person `json:"friend"`
	YourTurn   bool    `json:"your_turn"`
	Won        *bool   `json:"won,omitempty"`    // finished: did I win
	Result     string  `json:"result,omitempty"` // finished: won, lost or tie
	Moves      int     `json:"moves,omitempty"`  // Tic-tac-toe: moves made
	CreatedAt  int64   `json:"created_at"`
	ExpiresAt  *int64  `json:"expires_at"`
	FinishedAt *int64  `json:"finished_at"`
	PackID     *int64  `json:"pack_id,omitempty"` // for a rematch with the same deck
}

func ptr(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

// outcome judges a finished challenge again from its stored answer and
// response. ok is false when there is nothing to judge.
func (c challengeRow) outcome() (games.Game, games.Outcome, bool) {
	g, found := games.Enabled[c.Game]
	if c.Status != "finished" || !c.Response.Valid || !found {
		return nil, 0, false
	}
	o, _, err := g.Judge(json.RawMessage(c.Payload), json.RawMessage(c.Answer), json.RawMessage(c.Response.String))
	return g, o, err == nil
}

// result is "won", "lost" or "tie" from the viewer's side, or "".
func (c challengeRow) result(viewer int64) string {
	g, o, ok := c.outcome()
	if !ok {
		return ""
	}
	return games.Result(g, o, viewer == c.From.ID)
}

func (c challengeRow) summary(viewer int64) summary {
	s := summary{
		ID: c.ID, Game: c.Game, Status: c.Status, Mine: c.From.ID == viewer,
		YourTurn:  c.Status == "waiting" && c.TurnUser.Valid && c.TurnUser.Int64 == viewer,
		CreatedAt: c.CreatedAt, ExpiresAt: ptr(c.ExpiresAt), FinishedAt: ptr(c.FinishedAt),
		Result: c.result(viewer), PackID: ptr(c.PackID),
	}
	if games.TurnGames[c.Game] {
		var b games.Board
		_ = json.Unmarshal([]byte(c.Payload), &b)
		s.Moves = b.Moves
	}
	if s.Result != "" {
		w := s.Result == "won"
		s.Won = &w
	}
	if s.Mine {
		s.Friend = c.To
	} else {
		f := c.From
		s.Friend = &f
	}
	return s
}

func (s *Server) handleInbox(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	if err := games.ExpireOverdue(ctx, s.DB, s.now()); err != nil {
		serverError(w, err)
		return
	}
	rows, err := s.DB.QueryContext(ctx, challengeSelect+`
		WHERE c.from_user = ? OR c.to_user = ?
		ORDER BY COALESCE(c.finished_at, c.created_at) DESC
		LIMIT 100`, u.ID, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	yourTurn, waiting, done := []summary{}, []summary{}, []summary{}
	for rows.Next() {
		c, err := scanChallenge(rows)
		if err != nil {
			serverError(w, err)
			return
		}
		sm := c.summary(u.ID)
		switch {
		case sm.YourTurn:
			yourTurn = append(yourTurn, sm)
		case c.Status == "waiting":
			waiting = append(waiting, sm)
		case len(done) < 20:
			done = append(done, sm)
		}
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	reqs, err := loadRewardRequests(ctx, s.DB, u.ID, 0)
	if err != nil {
		serverError(w, err)
		return
	}
	packs, err := s.packsWaiting(ctx, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"your_turn":       yourTurn,
		"waiting":         waiting,
		"done":            done,
		"reward_requests": reqs,
		"pack_requests":   packs,
	})
}

// loadChallenge fetches a challenge the viewer takes part in.
func loadChallenge(ctx context.Context, q querier, id, viewer int64) (challengeRow, error) {
	c, err := scanChallenge(q.QueryRowContext(ctx, challengeSelect+`WHERE c.id = ?`, id))
	if err != nil {
		return c, err
	}
	if c.From.ID != viewer && (c.To == nil || c.To.ID != viewer) {
		return c, sql.ErrNoRows
	}
	return c, nil
}

// creditsFor sums what each player earned from one challenge.
func creditsFor(ctx context.Context, q querier, challengeID, userID int64) (int64, error) {
	var sum int64
	err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM credit_ledger WHERE challenge_id = ? AND user_id = ?`,
		challengeID, userID).Scan(&sum)
	return sum, err
}

// challengeView is the full challenge. The hidden answer is included
// only for the sender, or for anyone once the game is over.
func (s *Server) challengeView(ctx context.Context, c challengeRow, viewer int64) (map[string]any, error) {
	sm := c.summary(viewer)
	v := map[string]any{
		"id": c.ID, "game": c.Game, "status": c.Status, "mine": sm.Mine,
		"from": c.From, "to": c.To, "friend": sm.Friend, "your_turn": sm.YourTurn,
		"created_at": c.CreatedAt, "expires_at": sm.ExpiresAt, "finished_at": sm.FinishedAt,
		"payload": json.RawMessage(c.Payload), "pack_id": ptr(c.PackID),
	}
	if sm.Mine || c.Status != "waiting" {
		v["answer"] = json.RawMessage(c.Answer)
		if games.QuizGames[c.Game] && c.Status == "waiting" {
			// The sender sees their own picks, not the right answers yet.
			var a games.QuizAnswer
			_ = json.Unmarshal([]byte(c.Answer), &a)
			v["answer"] = map[string]any{"picks": a.Picks}
		}
	}
	if c.Response.Valid {
		v["response"] = json.RawMessage(c.Response.String)
	}
	if sm.Mine && c.To == nil && c.InviteCode.Valid {
		// Friend not on Dost yet: the sender can share the link again.
		v["invite_url"] = strings.TrimRight(s.BaseURL, "/") + "/i/" + c.InviteCode.String
	}
	if c.Status == "finished" {
		v["won"] = sm.Won
		v["result"] = sm.Result
		mine, err := creditsFor(ctx, s.DB, c.ID, viewer)
		if err != nil {
			return nil, err
		}
		friendCredits := int64(0)
		if sm.Friend != nil {
			if friendCredits, err = creditsFor(ctx, s.DB, c.ID, sm.Friend.ID); err != nil {
				return nil, err
			}
		}
		v["credits"] = map[string]int64{"me": mine, "friend": friendCredits}
	}
	if c.Status != "waiting" {
		reacts, replies, err := loadTalk(ctx, s.DB, c.ID, viewer)
		if err != nil {
			return nil, err
		}
		v["reactions"], v["replies"] = reacts, replies
	}
	if sm.Friend != nil {
		st, err := streaks.For(ctx, s.DB, viewer, sm.Friend.ID, s.now())
		if err != nil {
			return nil, err
		}
		v["streak"] = st
	}
	if c.Status != "waiting" {
		ms, err := loadMoments(ctx, s.DB, viewer, `AND m.challenge_id = ? ORDER BY m.id DESC LIMIT 1`, c.ID)
		if err != nil {
			return nil, err
		}
		if len(ms) > 0 {
			v["moment"] = ms[0]
		}
	}
	return v, nil
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil
}

func (s *Server) handleGetChallenge(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err := games.ExpireOverdue(ctx, s.DB, s.now()); err != nil {
		serverError(w, err)
		return
	}
	c, err := loadChallenge(ctx, s.DB, id, u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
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

type respondReq struct {
	Response json.RawMessage `json:"response"`
}

// handleRespond answers a one-step game: the server judges it, adds the
// credits and records the dost line, all in one transaction.
func (s *Server) handleRespond(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	now := s.now()
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	var req respondReq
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
	if c.Status == "waiting" && c.ExpiresAt.Valid && c.ExpiresAt.Int64 <= now.Unix() {
		writeError(w, http.StatusGone, "challenge_expired")
		return
	}
	if c.Status != "waiting" {
		writeError(w, http.StatusConflict, "already_finished")
		return
	}
	if !c.TurnUser.Valid || c.TurnUser.Int64 != u.ID {
		writeError(w, http.StatusForbidden, "not_your_turn")
		return
	}
	game, ok := games.Enabled[c.Game]
	if _, multi := game.(games.MultiTurn); !ok || multi {
		writeError(w, http.StatusBadRequest, "bad_game")
		return
	}
	outcome, resp, err := game.Judge(json.RawMessage(c.Payload), json.RawMessage(c.Answer), req.Response)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_move")
		return
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE challenges SET status = 'finished', response = ?, turn_user = NULL, finished_at = ?
		WHERE id = ? AND status = 'waiting'`, string(resp), now.Unix(), c.ID); err != nil {
		serverError(w, err)
		return
	}
	if err := credits.ForPlay(ctx, tx, u.ID, credits.ReasonAnswer, c.ID, now); err != nil {
		serverError(w, err)
		return
	}
	if _, err := streaks.Played(ctx, tx, u.ID, c.From.ID, now); err != nil {
		serverError(w, err)
		return
	}
	moment, err := settle(ctx, tx, c, u, game.Mode(), outcome, now)
	if err != nil {
		serverError(w, err)
		return
	}
	momentID, err := content.AddMoment(ctx, tx, moment, now)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	s.alertResult(ctx, c.ID, c.From.ID, momentID)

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

// settle adds the credits for a judged challenge and picks its dost
// moment: who earns what depends on the game's mode and the outcome.
func settle(ctx context.Context, tx *sql.Tx, c challengeRow, responder User, mode games.Mode, o games.Outcome, now time.Time) (content.NewMoment, error) {
	vars := map[string]any{
		"sender_id": c.From.ID, "sender": c.From.Name,
		"responder_id": responder.ID, "responder": responder.Name,
		"game": c.Game,
	}
	m := content.NewMoment{UserA: c.From.ID, UserB: responder.ID, ChallengeID: c.ID, Vars: vars}
	refs := credits.Refs{ChallengeID: c.ID}
	add := func(user, amount int64, reason string) error {
		return credits.Add(ctx, tx, user, amount, reason, refs, now)
	}
	if err := saveResults(ctx, tx, c, responder.ID, mode, o, now); err != nil {
		return m, err
	}
	var err error
	switch mode {
	case games.Bluff:
		if o == games.Right {
			err = add(responder.ID, credits.GuessRight, credits.ReasonGuessRight)
			m.Kind, m.SaidBy = content.KindCaughtLie, c.From.ID
		} else {
			err = add(c.From.ID, credits.FooledYou, credits.ReasonFooled)
			m.Kind, m.SaidBy = content.KindFooledYou, responder.ID
		}
		if c.Game == "bulls_cows" { // a secret number, not a lie
			if o == games.Right {
				m.Kind, m.SaidBy = content.KindRightAnswer, c.From.ID
			} else {
				m.Kind, m.SaidBy = content.KindWrongAnswer, 0
			}
		}
	case games.Together:
		if o == games.Right {
			err = add(responder.ID, credits.GuessRight, credits.ReasonGuessRight)
			m.Kind, m.SaidBy = content.KindRightAnswer, c.From.ID
		} else {
			m.Kind = content.KindWrongAnswer // said by Dost
		}
	case games.Shared:
		if o == games.Right {
			if err = add(responder.ID, credits.Guessed, credits.ReasonGuessed); err == nil {
				err = add(c.From.ID, credits.Guessed, credits.ReasonGuessed)
			}
			m.Kind, m.SaidBy = content.KindRightAnswer, c.From.ID
		} else if c.Game == "scribble" {
			m.Kind, m.SaidBy = content.KindDrawingFail, responder.ID
		} else {
			m.Kind = content.KindWrongAnswer
		}
	case games.HeadToHead:
		switch o {
		case games.Tie:
			if err = add(c.From.ID, credits.TieH2H, credits.ReasonTie); err == nil {
				err = add(responder.ID, credits.TieH2H, credits.ReasonTie)
			}
			m.Kind = content.KindTie
		case games.SenderWins:
			err = add(c.From.ID, credits.WinH2H, credits.ReasonWin)
			m.Kind, m.SaidBy = content.KindH2HLoss, responder.ID
			vars["loser_id"], vars["loser"] = responder.ID, responder.Name
		default:
			err = add(responder.ID, credits.WinH2H, credits.ReasonWin)
			m.Kind, m.SaidBy = content.KindH2HLoss, c.From.ID
			vars["loser_id"], vars["loser"] = c.From.ID, c.From.Name
		}
	}
	return m, err
}

// attachInviteChallenge hands a pending invite challenge to the friend
// who just joined, and starts its 24-hour timer. Returns 0 if none.
func attachInviteChallenge(ctx context.Context, tx *sql.Tx, code string, userID int64, now time.Time) (int64, error) {
	var chID sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT challenge_id FROM invites WHERE code = ?`, code).Scan(&chID); err != nil {
		return 0, err
	}
	if !chID.Valid {
		return 0, nil
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE challenges SET to_user = ?, turn_user = ?, expires_at = ?
		WHERE id = ? AND to_user IS NULL AND status = 'waiting'`,
		userID, userID, now.Add(games.ChallengeLife).Unix(), chID.Int64)
	return chID.Int64, err
}
