package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"dost/internal/content"
	"dost/internal/credits"
)

type rewardView struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Cost    *int64 `json:"cost"` // null: the dare writer sets it
	BuiltIn bool   `json:"built_in"`
}

// handleRewards lists the rewards a pair can redeem. Custom rewards
// (both friends approve) arrive in step 5; for now the built-in ones.
func (s *Server) handleRewards(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	friendID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if ok, err := areFriends(ctx, s.DB, u.ID, friendID); err != nil {
		serverError(w, err)
		return
	} else if !ok {
		writeError(w, http.StatusForbidden, "not_friends")
		return
	}
	a, b := u.ID, friendID
	if a > b {
		a, b = b, a
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, kind, name, cost, user_a IS NULL FROM rewards
		WHERE status = 'approved' AND ((user_a IS NULL AND user_b IS NULL) OR (user_a = ? AND user_b = ?))
		ORDER BY user_a IS NOT NULL, id`, a, b)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	list := []rewardView{}
	for rows.Next() {
		var (
			rv   rewardView
			cost sql.NullInt64
		)
		if err := rows.Scan(&rv.ID, &rv.Kind, &rv.Name, &cost, &rv.BuiltIn); err != nil {
			serverError(w, err)
			return
		}
		rv.Cost = ptr(cost)
		list = append(list, rv)
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rewards": list})
}

type redeemReq struct {
	FriendID int64  `json:"friend_id"`
	RewardID int64  `json:"reward_id"`
	Note     string `json:"note"` // the dare text
	Cost     int64  `json:"cost"` // dares only: set by the writer
}

const (
	maxDare     = 140
	maxDareCost = 10000
)

// handleRedeem spends credits on a reward. The friend gets a coupon in
// their "I owe" list.
func (s *Server) handleRedeem(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	now := s.now()
	var req redeemReq
	if !readJSON(w, r, &req) {
		return
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()

	if ok, err := areFriends(ctx, tx, u.ID, req.FriendID); err != nil {
		serverError(w, err)
		return
	} else if !ok {
		writeError(w, http.StatusForbidden, "not_friends")
		return
	}
	a, b := u.ID, req.FriendID
	if a > b {
		a, b = b, a
	}
	var (
		kind, name string
		cost       sql.NullInt64
	)
	err = tx.QueryRowContext(ctx, `
		SELECT kind, name, cost FROM rewards
		WHERE id = ? AND status = 'approved'
		  AND ((user_a IS NULL AND user_b IS NULL) OR (user_a = ? AND user_b = ?))`,
		req.RewardID, a, b).Scan(&kind, &name, &cost)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	price := cost.Int64
	note := ""
	if kind == "dare" {
		note = strings.Join(strings.Fields(req.Note), " ")
		if note == "" || utf8.RuneCountInString(note) > maxDare {
			writeError(w, http.StatusBadRequest, "bad_dare")
			return
		}
		if req.Cost < 1 || req.Cost > maxDareCost {
			writeError(w, http.StatusBadRequest, "bad_cost")
			return
		}
		price = req.Cost
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO coupons (reward_id, from_user, to_user, cost, note, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, req.RewardID, u.ID, req.FriendID, price, nullStr(note), now.Unix())
	if err != nil {
		serverError(w, err)
		return
	}
	couponID, _ := res.LastInsertId()

	err = credits.Add(ctx, tx, u.ID, -price, credits.ReasonRedeem, credits.Refs{CouponID: couponID}, now)
	if errors.Is(err, credits.ErrNotEnough) {
		writeError(w, http.StatusConflict, "not_enough_credits")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	friend, err := loadPerson(ctx, tx, req.FriendID)
	if err != nil {
		serverError(w, err)
		return
	}
	vars := map[string]any{
		"owed_to_id": u.ID, "owed_to": u.Name,
		"debtor_id": friend.ID, "debtor": friend.Name,
		"reward": strings.ToLower(name),
	}
	m := content.NewMoment{UserA: u.ID, UserB: friend.ID, CouponID: couponID, Kind: content.KindCouponOwed, Vars: vars}
	if kind == "dare" {
		vars["reward"] = "dare"
		vars["dare"] = note
		m.Kind, m.SaidBy = content.KindDareRequest, friend.ID
	}
	if _, err := content.AddMoment(ctx, tx, m, now); err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": couponID})
}

type couponView struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Cost      int64  `json:"cost"`
	Note      string `json:"note,omitempty"`
	Status    string `json:"status"`
	Friend    person `json:"friend"`
	CreatedAt int64  `json:"created_at"`
}

func (s *Server) handleCoupons(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT c.id, rw.kind, rw.name, c.cost, COALESCE(c.note, ''), c.status, c.created_at,
		       c.from_user, c.to_user, fu.name, fu.avatar, tu.name, tu.avatar
		FROM coupons c
		JOIN rewards rw ON rw.id = c.reward_id
		JOIN users fu ON fu.id = c.from_user
		JOIN users tu ON tu.id = c.to_user
		WHERE c.status = 'owed' AND (c.from_user = ? OR c.to_user = ?)
		ORDER BY c.id DESC`, u.ID, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	iOwe, owedToMe := []couponView{}, []couponView{}
	for rows.Next() {
		var (
			cv       couponView
			from, to person
		)
		if err := rows.Scan(&cv.ID, &cv.Kind, &cv.Name, &cv.Cost, &cv.Note, &cv.Status, &cv.CreatedAt,
			&from.ID, &to.ID, &from.Name, &from.Avatar, &to.Name, &to.Avatar); err != nil {
			serverError(w, err)
			return
		}
		if to.ID == u.ID {
			cv.Friend = from
			iOwe = append(iOwe, cv)
		} else {
			cv.Friend = to
			owedToMe = append(owedToMe, cv)
		}
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"i_owe": iOwe, "owed_to_me": owedToMe})
}

// closeCoupon handles Done (any coupon) and Skip (dares only, costs half).
func (s *Server) closeCoupon(w http.ResponseWriter, r *http.Request, skip bool) {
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

	var (
		kind, name, status string
		cost, from         int64
		fromName           string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT rw.kind, rw.name, c.status, c.cost, c.from_user, fu.name
		FROM coupons c JOIN rewards rw ON rw.id = c.reward_id JOIN users fu ON fu.id = c.from_user
		WHERE c.id = ? AND c.to_user = ?`, id, u.ID).Scan(&kind, &name, &status, &cost, &from, &fromName)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if status != "owed" {
		writeError(w, http.StatusConflict, "already_closed")
		return
	}

	vars := map[string]any{
		"owed_to_id": from, "owed_to": fromName,
		"debtor_id": u.ID, "debtor": u.Name,
		"reward": strings.ToLower(name),
	}
	if kind == "dare" {
		vars["reward"] = "dare"
	}
	m := content.NewMoment{UserA: u.ID, UserB: from, CouponID: id, Kind: content.KindCouponDone, Vars: vars}
	newStatus := "done"

	if skip {
		if kind != "dare" {
			writeError(w, http.StatusBadRequest, "not_a_dare")
			return
		}
		half := (cost + 1) / 2
		err := credits.Add(ctx, tx, u.ID, -half, credits.ReasonSkipDare, credits.Refs{CouponID: id}, now)
		if errors.Is(err, credits.ErrNotEnough) {
			writeError(w, http.StatusConflict, "not_enough_credits")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		newStatus = "skipped"
		m.Kind, m.SaidBy = content.KindDareSkipped, from
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE coupons SET status = ?, closed_at = ? WHERE id = ?`, newStatus, now.Unix(), id); err != nil {
		serverError(w, err)
		return
	}
	if _, err := content.AddMoment(ctx, tx, m, now); err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCouponDone(w http.ResponseWriter, r *http.Request) { s.closeCoupon(w, r, false) }
func (s *Server) handleCouponSkip(w http.ResponseWriter, r *http.Request) { s.closeCoupon(w, r, true) }

type ledgerRow struct {
	ID          int64  `json:"id"`
	Amount      int64  `json:"amount"`
	Reason      string `json:"reason"`
	ChallengeID *int64 `json:"challenge_id,omitempty"`
	CreatedAt   int64  `json:"created_at"`
}

func (s *Server) handleCreditHistory(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT id, amount, reason, challenge_id, created_at FROM credit_ledger
		WHERE user_id = ? ORDER BY id DESC LIMIT 50`, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	list := []ledgerRow{}
	for rows.Next() {
		var (
			lr   ledgerRow
			chID sql.NullInt64
		)
		if err := rows.Scan(&lr.ID, &lr.Amount, &lr.Reason, &chID, &lr.CreatedAt); err != nil {
			serverError(w, err)
			return
		}
		lr.ChallengeID = ptr(chID)
		list = append(list, lr)
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"history": list})
}
