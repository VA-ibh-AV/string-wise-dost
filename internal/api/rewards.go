package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"dost/internal/content"
	"dost/internal/credits"
	"dost/internal/notifier"
)

type rewardView struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Cost      *int64 `json:"cost"` // null: the dare writer sets it
	BuiltIn   bool   `json:"built_in"`
	AddedByMe bool   `json:"added_by_me,omitempty"`
	// Pending is "change" or "remove" while one friend has asked and the
	// other has not answered yet.
	Pending string `json:"pending,omitempty"`
}

// rewardRequest is a new reward, cost change or removal waiting for
// one friend's answer.
type rewardRequest struct {
	ID      int64  `json:"id"`   // approve or reject this id
	Type    string `json:"type"` // new, change or remove
	Name    string `json:"name"`
	Cost    int64  `json:"cost"`
	OldCost int64  `json:"old_cost,omitempty"`
	Mine    bool   `json:"mine"` // I asked; waiting for my friend
	Friend  person `json:"friend"`
}

// Custom reward limits. The plan sets no lowest or highest cost; the cap
// only keeps the numbers sane.
const (
	maxRewardName = 30
	maxRewardCost = 1000000
)

// friendFromPath reads {id} as a friend of the current user.
func (s *Server) friendFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	friendID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return 0, false
	}
	ok, err := areFriends(r.Context(), s.DB, currentUser(r).ID, friendID)
	if err != nil {
		serverError(w, err)
		return 0, false
	}
	if !ok {
		writeError(w, http.StatusForbidden, "not_friends")
		return 0, false
	}
	return friendID, true
}

// handleRewards lists a pair's rewards: the built-in ones, the custom
// ones both friends approved, and requests waiting for an answer.
func (s *Server) handleRewards(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	friendID, ok := s.friendFromPath(w, r)
	if !ok {
		return
	}
	a, b := pair(u.ID, friendID)
	rows, err := s.DB.QueryContext(ctx, `
		SELECT r.id, r.kind, r.name, r.cost, r.user_a IS NULL, COALESCE(r.created_by, 0) = ?,
		       CASE WHEN r.status = 'removal_requested' THEN 'remove'
		            WHEN EXISTS (SELECT 1 FROM rewards n WHERE n.replaces = r.id AND n.status = 'proposed') THEN 'change'
		            ELSE '' END
		FROM rewards r
		WHERE r.status IN ('approved', 'removal_requested')
		  AND ((r.user_a IS NULL AND r.user_b IS NULL) OR (r.user_a = ? AND r.user_b = ?))
		ORDER BY r.user_a IS NOT NULL, r.id`, u.ID, a, b)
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
		if err := rows.Scan(&rv.ID, &rv.Kind, &rv.Name, &cost, &rv.BuiltIn, &rv.AddedByMe, &rv.Pending); err != nil {
			serverError(w, err)
			return
		}
		rv.Cost = ptr(cost)
		if rv.BuiltIn {
			rv.AddedByMe = false
		}
		list = append(list, rv)
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	reqs, err := loadRewardRequests(ctx, s.DB, u.ID, friendID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rewards": list, "requests": reqs})
}

// loadRewardRequests lists open reward requests between the viewer and
// one friend, or all friends when friendID is 0.
func loadRewardRequests(ctx context.Context, q querier2, viewer, friendID int64) ([]rewardRequest, error) {
	where, args := `(r.user_a = ? OR r.user_b = ?)`, []any{viewer, viewer}
	if friendID != 0 {
		a, b := pair(viewer, friendID)
		where, args = `r.user_a = ? AND r.user_b = ?`, []any{a, b}
	}
	rows, err := q.QueryContext(ctx, `
		SELECT r.id, r.status, r.name, r.cost, COALESCE(o.cost, 0), r.replaces IS NOT NULL,
		       CASE WHEN r.status = 'proposed' THEN r.created_by ELSE r.asked_by END,
		       f.id, f.name, f.avatar
		FROM rewards r
		LEFT JOIN rewards o ON o.id = r.replaces
		JOIN users f ON f.id = CASE WHEN r.user_a = ? THEN r.user_b ELSE r.user_a END
		WHERE r.status IN ('proposed', 'removal_requested') AND `+where+`
		ORDER BY r.id`, append([]any{viewer}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []rewardRequest{}
	for rows.Next() {
		var (
			rq       rewardRequest
			status   string
			isChange bool
			askedBy  sql.NullInt64
		)
		if err := rows.Scan(&rq.ID, &status, &rq.Name, &rq.Cost, &rq.OldCost, &isChange, &askedBy,
			&rq.Friend.ID, &rq.Friend.Name, &rq.Friend.Avatar); err != nil {
			return nil, err
		}
		switch {
		case status == "removal_requested":
			rq.Type, rq.OldCost = "remove", 0
		case isChange:
			rq.Type = "change"
		default:
			rq.Type, rq.OldCost = "new", 0
		}
		rq.Mine = askedBy.Valid && askedBy.Int64 == viewer
		out = append(out, rq)
	}
	return out, rows.Err()
}

type proposeReq struct {
	Name string `json:"name"`
	Cost int64  `json:"cost"`
}

func validCost(c int64) bool { return c >= credits.MinCost && c <= maxRewardCost }

// handleProposeReward adds a custom reward. Proposing counts as the
// proposer's approval; the friend approves or rejects it.
func (s *Server) handleProposeReward(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	friendID, ok := s.friendFromPath(w, r)
	if !ok {
		return
	}
	var req proposeReq
	if !readJSON(w, r, &req) {
		return
	}
	name := strings.Join(strings.Fields(req.Name), " ")
	if name == "" || utf8.RuneCountInString(name) > maxRewardName {
		writeError(w, http.StatusBadRequest, "bad_name")
		return
	}
	if !validCost(req.Cost) {
		writeError(w, http.StatusBadRequest, "bad_cost")
		return
	}
	a, b := pair(u.ID, friendID)
	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO rewards (kind, user_a, user_b, name, cost, created_by, status, created_at)
		VALUES ('custom', ?, ?, ?, ?, ?, 'proposed', ?)`, a, b, name, req.Cost, u.ID, s.now().Unix())
	if err != nil {
		serverError(w, err)
		return
	}
	id, _ := res.LastInsertId()
	s.alertSimple(r.Context(), friendID, notifier.TypeApproval, fmt.Sprintf("%s wants to add a reward", u.Name),
		fmt.Sprintf("%s · %d credits. Approve or reject?", name, req.Cost), "/rewards", "approval")
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// customReward loads an approved custom reward of the viewer's pair.
func customReward(ctx context.Context, q querier, id, viewer int64) (name string, cost int64, status string, err error) {
	err = q.QueryRowContext(ctx, `
		SELECT name, cost, status FROM rewards
		WHERE id = ? AND kind = 'custom' AND (user_a = ? OR user_b = ?)`, id, viewer, viewer).Scan(&name, &cost, &status)
	return
}

// hasOpenRequest reports whether a reward already has a change or
// removal waiting for an answer.
func hasOpenRequest(ctx context.Context, q querier, id int64, status string) (bool, error) {
	if status == "removal_requested" {
		return true, nil
	}
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM rewards WHERE replaces = ? AND status = 'proposed'`, id).Scan(&n)
	return n > 0, err
}

// handleChangeReward asks for a new cost. It is saved as a new proposed
// reward that replaces the old one once the friend approves.
func (s *Server) handleChangeReward(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	var req proposeReq
	if !readJSON(w, r, &req) {
		return
	}
	if !validCost(req.Cost) {
		writeError(w, http.StatusBadRequest, "bad_cost")
		return
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	name, cost, status, err := customReward(ctx, tx, id, u.ID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && status != "approved" && status != "removal_requested") {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if open, err := hasOpenRequest(ctx, tx, id, status); err != nil {
		serverError(w, err)
		return
	} else if open {
		writeError(w, http.StatusConflict, "request_pending")
		return
	}
	if req.Cost == cost {
		writeError(w, http.StatusBadRequest, "bad_cost")
		return
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO rewards (kind, user_a, user_b, name, cost, created_by, status, created_at, replaces)
		SELECT 'custom', user_a, user_b, name, ?, ?, 'proposed', ?, id FROM rewards WHERE id = ?`,
		req.Cost, u.ID, s.now().Unix(), id)
	if err != nil {
		serverError(w, err)
		return
	}
	newID, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	s.alertRewardFriend(r, id, fmt.Sprintf("%s wants to change a reward's cost", u.Name),
		fmt.Sprintf("%s: %d to %d credits. Approve or reject?", name, cost, req.Cost))
	writeJSON(w, http.StatusCreated, map[string]any{"id": newID})
}

// handleRemoveReward asks to remove a custom reward.
func (s *Server) handleRemoveReward(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	ctx := r.Context()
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
	name, _, status, err := customReward(ctx, tx, id, u.ID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && status != "approved" && status != "removal_requested") {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if open, err := hasOpenRequest(ctx, tx, id, status); err != nil {
		serverError(w, err)
		return
	} else if open {
		writeError(w, http.StatusConflict, "request_pending")
		return
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE rewards SET status = 'removal_requested', asked_by = ? WHERE id = ?`, u.ID, id); err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	s.alertRewardFriend(r, id, fmt.Sprintf("%s wants to remove a reward", u.Name), name+". Approve or reject?")
	w.WriteHeader(http.StatusNoContent)
}

// answerReward approves or rejects a new reward, cost change or
// removal. Only the friend who did not ask can answer.
func (s *Server) answerReward(w http.ResponseWriter, r *http.Request, approve bool) {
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
		name, status     string
		cost             int64
		createdBy, asked sql.NullInt64
		replaces         sql.NullInt64
	)
	err = tx.QueryRowContext(ctx, `
		SELECT name, cost, status, created_by, asked_by, replaces FROM rewards
		WHERE id = ? AND kind = 'custom' AND (user_a = ? OR user_b = ?)`, id, u.ID, u.ID).
		Scan(&name, &cost, &status, &createdBy, &asked, &replaces)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && status != "proposed" && status != "removal_requested") {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	asker := createdBy
	if status == "removal_requested" {
		asker = asked
	}
	if asker.Valid && asker.Int64 == u.ID {
		writeError(w, http.StatusForbidden, "not_your_turn")
		return
	}

	set := func(q string, args ...any) bool {
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			serverError(w, err)
			return false
		}
		return true
	}
	switch {
	case status == "proposed" && approve:
		if !set(`UPDATE rewards SET status = 'approved' WHERE id = ?`, id) {
			return
		}
		if replaces.Valid && !set(`UPDATE rewards SET status = 'removed' WHERE id = ?`, replaces.Int64) {
			return
		}
	case status == "proposed":
		if !set(`UPDATE rewards SET status = 'rejected' WHERE id = ?`, id) {
			return
		}
	case approve: // removal approved
		if !set(`UPDATE rewards SET status = 'removed' WHERE id = ?`, id) {
			return
		}
	default: // removal rejected: the reward stays
		if !set(`UPDATE rewards SET status = 'approved', asked_by = NULL WHERE id = ?`, id) {
			return
		}
	}

	// A turned-down new reward gets the "Itna bhi nahi kar sakte mere
	// liye?" line, said by the friend who asked for it.
	if !approve && status == "proposed" && !replaces.Valid && asker.Valid {
		askerP, err := loadPerson(ctx, tx, asker.Int64)
		if err != nil {
			serverError(w, err)
			return
		}
		vars := map[string]any{
			"asker_id": askerP.ID, "asker": askerP.Name,
			"rejecter_id": u.ID, "rejecter": u.Name,
			"reward": name,
		}
		m := content.NewMoment{UserA: u.ID, UserB: askerP.ID, Kind: content.KindRejected, SaidBy: askerP.ID, Vars: vars}
		if _, err := content.AddMoment(ctx, tx, m, now); err != nil {
			serverError(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleApproveReward(w http.ResponseWriter, r *http.Request) {
	s.answerReward(w, r, true)
}
func (s *Server) handleRejectReward(w http.ResponseWriter, r *http.Request) {
	s.answerReward(w, r, false)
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
		if req.Cost < credits.MinCost || req.Cost > maxDareCost {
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
	momentID, err := content.AddMoment(ctx, tx, m, now)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	if kind == "dare" {
		s.alertSimple(ctx, friend.ID, notifier.TypeDare, u.Name+" dared you", note, "/rewards", "dare")
	} else {
		s.alertSimple(ctx, friend.ID, notifier.TypeCoupon, fmt.Sprintf("You owe %s a %s", u.Name, strings.ToLower(name)),
			s.lineFor(ctx, momentID), "/rewards", "coupon")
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

// alertRewardFriend sends an approval alert to the other friend of a
// reward's pair.
func (s *Server) alertRewardFriend(r *http.Request, rewardID int64, title, body string) {
	u := currentUser(r)
	var a, b int64
	if err := s.DB.QueryRowContext(r.Context(), `SELECT user_a, user_b FROM rewards WHERE id = ?`, rewardID).Scan(&a, &b); err != nil {
		return
	}
	friend := a
	if a == u.ID {
		friend = b
	}
	s.alertSimple(r.Context(), friend, notifier.TypeApproval, title, body, "/rewards", "approval")
}
