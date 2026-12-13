// Package credits keeps the credit ledger. Every change writes a ledger
// row and updates users.credits in the same transaction; a balance can
// never go below 0.
package credits

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Earning amounts (docs/plan.md, Earning). Tune here. Credits come
// mostly from winning: a 20-credit reward takes about 6 wins.
const (
	Send       = 0
	Answer     = 0
	GuessRight = 3
	FooledYou  = 3
	Guessed    = 2 // Scribble or Emoji Guess guessed right: both players
	WinH2H     = 3 // win Rock Paper Scissors or Tic-tac-toe
	TieH2H     = 1 // tie or draw, each
	FirstGame  = 1
)

// MinCost is the lowest price of any reward or dare, the Cookie included.
const MinCost = 20

// Ledger reasons.
const (
	ReasonSend       = "send"
	ReasonAnswer     = "answer"
	ReasonGuessRight = "guess_right"
	ReasonFooled     = "fooled_friend"
	ReasonGuessed    = "guessed"
	ReasonWin        = "win"
	ReasonTie        = "tie"
	ReasonFirstGame  = "first_game"
	ReasonRedeem     = "redeem"
	ReasonSkipDare   = "skip_dare"
)

// ErrNotEnough means the change would take the balance below 0.
var ErrNotEnough = errors.New("not_enough_credits")

// IST is the day boundary for "first game of the day".
var IST = mustLoad("Asia/Kolkata")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Querier is satisfied by *sql.DB and *sql.Tx. Call Add inside a
// transaction so the ledger and the balance never disagree.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Refs links a ledger row to what caused it. Zero means none.
type Refs struct {
	ChallengeID int64
	CouponID    int64
}

func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// Add changes a balance by amount (negative to spend).
func Add(ctx context.Context, q Querier, userID, amount int64, reason string, refs Refs, now time.Time) error {
	res, err := q.ExecContext(ctx,
		`UPDATE users SET credits = credits + ? WHERE id = ? AND credits + ? >= 0`,
		amount, userID, amount)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrNotEnough
	}
	_, err = q.ExecContext(ctx, `
		INSERT INTO credit_ledger (user_id, amount, reason, challenge_id, coupon_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		userID, amount, reason, nullID(refs.ChallengeID), nullID(refs.CouponID), now.Unix())
	return err
}

func dayStart(now time.Time) time.Time {
	t := now.In(IST)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, IST)
}

// FirstGameToday reports whether the player has not yet had the
// first-game bonus today (India time).
func FirstGameToday(ctx context.Context, q Querier, userID int64, now time.Time) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM credit_ledger
		WHERE user_id = ? AND reason = ? AND created_at >= ?`,
		userID, ReasonFirstGame, dayStart(now).Unix()).Scan(&n)
	return n == 0, err
}

// Week returns the credits earned (not spent) in the last 7 days.
func Week(ctx context.Context, q Querier, userID int64, now time.Time) (int64, error) {
	var sum int64
	err := q.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0) FROM credit_ledger
		WHERE user_id = ? AND amount > 0 AND created_at >= ?`,
		userID, now.Add(-7*24*time.Hour).Unix()).Scan(&sum)
	return sum, err
}

// ForPlay adds the send or answer credit, plus the first-game bonus
// when it is the player's first game today.
func ForPlay(ctx context.Context, q Querier, userID int64, reason string, challengeID int64, now time.Time) error {
	first, err := FirstGameToday(ctx, q, userID, now)
	if err != nil {
		return err
	}
	amount := int64(Send)
	if reason == ReasonAnswer {
		amount = Answer
	}
	refs := Refs{ChallengeID: challengeID}
	if amount > 0 {
		if err := Add(ctx, q, userID, amount, reason, refs, now); err != nil {
			return err
		}
	}
	if first {
		return Add(ctx, q, userID, FirstGame, ReasonFirstGame, refs, now)
	}
	return nil
}

// DayStart is midnight India time on now's day.
func DayStart(now time.Time) time.Time { return dayStart(now) }
