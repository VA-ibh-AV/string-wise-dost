// Package content holds game content. For now: the dost voice lines
// and the moments that show them to both friends.
package content

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

// Querier is satisfied by *sql.DB and *sql.Tx.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Moment kinds the server creates.
const (
	KindCaughtLie   = "caught_lie"
	KindFooledYou   = "friend_fooled_you"
	KindExpired     = "expired"
	KindCouponOwed  = "coupon_owed"
	KindCouponDone  = "coupon_done"
	KindDareRequest = "dare_request"
	KindDareSkipped = "dare_skipped"
	KindRightAnswer = "right_answer"
	KindWrongAnswer = "wrong_answer"
	KindH2HLoss     = "h2h_loss"
	KindTie         = "tie"
	KindRejected    = "rejected"
	KindDrawingFail = "drawing_fail"
	KindNudge       = "nudge"
	KindStreak      = "streak_7"
	KindStreakEnd   = "streak_end"
	KindWeeklyWin   = "weekly_win"
	KindWeeklyTie   = "weekly_tie"
	KindWeeklyQuiet = "weekly_quiet"
)

// NewMoment describes a moment to record.
type NewMoment struct {
	UserA, UserB int64 // the pair, any order
	ChallengeID  int64
	CouponID     int64
	Kind         string
	SaidBy       int64 // 0: Dost itself
	Vars         map[string]any
}

func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// AddMoment picks a live line for the kind at random, preferring one
// this pair has not seen in its last 10 moments, and records it.
func AddMoment(ctx context.Context, q Querier, m NewMoment, now time.Time) (int64, error) {
	a, b := m.UserA, m.UserB
	if a > b {
		a, b = b, a
	}
	var lineID int64
	err := q.QueryRowContext(ctx, `
		SELECT id FROM voice_lines
		WHERE moment = ? AND status = 'live'
		ORDER BY id IN (
			SELECT line_id FROM (
				SELECT line_id FROM moments WHERE user_a = ? AND user_b = ? ORDER BY id DESC LIMIT 10
			)
		), RANDOM()
		LIMIT 1`, m.Kind, a, b).Scan(&lineID)
	if err != nil {
		return 0, err
	}
	vars := m.Vars
	if vars == nil {
		vars = map[string]any{}
	}
	vb, _ := json.Marshal(vars)
	res, err := q.ExecContext(ctx, `
		INSERT INTO moments (user_a, user_b, challenge_id, coupon_id, kind, line_id, said_by, vars, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a, b, nullID(m.ChallengeID), nullID(m.CouponID), m.Kind, lineID, nullID(m.SaidBy), string(vb), now.Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Fill replaces {name} blanks in a line with values from vars.
func Fill(text string, vars map[string]any) string {
	for k, v := range vars {
		if s, ok := v.(string); ok {
			text = strings.ReplaceAll(text, "{"+k+"}", s)
		}
	}
	return text
}

// React records a laugh or meh from a player, once per line shown, and
// retires a line that collects many mehs.
func React(ctx context.Context, q Querier, momentID, userID int64, kind string) error {
	if _, err := q.ExecContext(ctx,
		`INSERT INTO moment_reactions (moment_id, user_id, kind) VALUES (?, ?, ?)`,
		momentID, userID, kind); err != nil {
		return err
	}
	col := "laughs"
	if kind == "meh" {
		col = "mehs"
	}
	if _, err := q.ExecContext(ctx,
		`UPDATE voice_lines SET `+col+` = `+col+` + 1
		 WHERE id = (SELECT line_id FROM moments WHERE id = ?)`, momentID); err != nil {
		return err
	}
	// Weak lines retire on their own, but never the last live line of a moment.
	_, err := q.ExecContext(ctx, `
		UPDATE voice_lines SET status = 'retired'
		WHERE id = (SELECT line_id FROM moments WHERE id = ?)
		  AND mehs >= 5 AND mehs > 2 * laughs
		  AND (SELECT COUNT(*) FROM voice_lines v2
		       WHERE v2.moment = voice_lines.moment AND v2.status = 'live') > 1`, momentID)
	return err
}
