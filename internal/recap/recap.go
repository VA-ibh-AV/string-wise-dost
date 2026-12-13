// Package recap sends each pair of friends a weekly summary on Sunday
// evening (India time): who won more games, credits earned and rewards
// redeemed, as a feed card and an alert.
package recap

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"dost/internal/content"
	"dost/internal/credits"
	"dost/internal/notifier"
)

// Hour is when, on Sunday in India time, recaps go out.
const Hour = 19

// Week is one pair's summary for a week. A is the lower user id.
type Week struct {
	A, B          int64
	AName, BName  string
	AWins, BWins  int
	Ties, Games   int
	ACredits      int64
	BCredits      int64
	Rewards       int
	PrevWeekGames int
}

// Monday is 00:00 India time on the Monday of now's week.
func Monday(now time.Time) time.Time {
	d := credits.DayStart(now)
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

// Due reports whether now is past the recap time of its week.
func Due(now time.Time) bool {
	t := now.In(credits.IST)
	return t.Weekday() == time.Sunday && t.Hour() >= Hour
}

// Summarize counts one pair's week from Monday to now.
func Summarize(ctx context.Context, db *sql.DB, a, b int64, now time.Time) (Week, error) {
	w := Week{A: a, B: b}
	from := Monday(now)
	if err := db.QueryRowContext(ctx, `SELECT (SELECT name FROM users WHERE id = ?), (SELECT name FROM users WHERE id = ?)`, a, b).
		Scan(&w.AName, &w.BName); err != nil {
		return w, err
	}
	rows, err := db.QueryContext(ctx, `
		SELECT user_id, result, COUNT(*) FROM game_results
		WHERE ((user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)) AND finished_at >= ?
		GROUP BY user_id, result`, a, b, b, a, from.Unix())
	if err != nil {
		return w, err
	}
	for rows.Next() {
		var (
			user int64
			res  string
			n    int
		)
		if err := rows.Scan(&user, &res, &n); err != nil {
			rows.Close()
			return w, err
		}
		if user == a {
			w.Games += n
			if res == "tie" {
				w.Ties += n
			}
		}
		if res == "won" {
			if user == a {
				w.AWins += n
			} else {
				w.BWins += n
			}
		}
	}
	rows.Close()
	creditsFor := func(user int64) (int64, error) {
		var sum int64
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(l.amount), 0) FROM credit_ledger l JOIN challenges c ON c.id = l.challenge_id
			WHERE l.user_id = ? AND l.amount > 0 AND l.created_at >= ?
			  AND ((c.from_user = ? AND c.to_user = ?) OR (c.from_user = ? AND c.to_user = ?))`,
			user, from.Unix(), a, b, b, a).Scan(&sum)
		return sum, err
	}
	if w.ACredits, err = creditsFor(a); err != nil {
		return w, err
	}
	if w.BCredits, err = creditsFor(b); err != nil {
		return w, err
	}
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM coupons WHERE created_at >= ? AND ((from_user = ? AND to_user = ?) OR (from_user = ? AND to_user = ?))`,
		from.Unix(), a, b, b, a).Scan(&w.Rewards); err != nil {
		return w, err
	}
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM game_results WHERE user_id = ? AND friend_id = ? AND finished_at >= ? AND finished_at < ?`,
		a, b, from.AddDate(0, 0, -7).Unix(), from.Unix()).Scan(&w.PrevWeekGames)
	return w, err
}

// Kind is the feed moment for the week: a winner, a tie, or a quiet week.
func (w Week) Kind() string {
	switch {
	case w.Games == 0:
		return content.KindWeeklyQuiet
	case w.AWins == w.BWins:
		return content.KindWeeklyTie
	}
	return content.KindWeeklyWin
}

// Vars are the moment's blanks and the numbers its caption shows.
func (w Week) Vars() map[string]any {
	winner, winnerID := w.AName, w.A
	if w.BWins > w.AWins {
		winner, winnerID = w.BName, w.B
	}
	return map[string]any{
		"a_id": w.A, "a": w.AName, "a_wins": w.AWins, "a_credits": w.ACredits,
		"b_id": w.B, "b": w.BName, "b_wins": w.BWins, "b_credits": w.BCredits,
		"ties": w.Ties, "games": strconv.Itoa(w.Games), "rewards": w.Rewards,
		"winner": winner, "winner_id": winnerID,
	}
}

// Score is the week's score from one player's side, like "5 – 3".
func (w Week) Score(viewer int64) (mine, theirs int, friend string) {
	if viewer == w.A {
		return w.AWins, w.BWins, w.BName
	}
	return w.BWins, w.AWins, w.AName
}

// Send posts this week's recap for every pair, once. Quiet weeks get
// only a soft feed line, and only after a week with games. It reports
// how many recaps it posted.
func Send(ctx context.Context, db *sql.DB, notify *notifier.Notifier, now time.Time) (int, error) {
	if !Due(now) {
		return 0, nil
	}
	week := Monday(now).Format("2006-01-02")
	rows, err := db.QueryContext(ctx, `
		SELECT f.user_a, f.user_b FROM friendships f
		WHERE NOT EXISTS (SELECT 1 FROM recaps r WHERE r.user_a = f.user_a AND r.user_b = f.user_b AND r.week = ?)`, week)
	if err != nil {
		return 0, err
	}
	var pairs [][2]int64
	for rows.Next() {
		var a, b int64
		if err := rows.Scan(&a, &b); err != nil {
			rows.Close()
			return 0, err
		}
		pairs = append(pairs, [2]int64{a, b})
	}
	rows.Close()
	sent := 0
	for _, p := range pairs {
		w, err := Summarize(ctx, db, p[0], p[1], now)
		if err != nil {
			return sent, err
		}
		res, err := db.ExecContext(ctx, `INSERT INTO recaps (user_a, user_b, week) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`, p[0], p[1], week)
		if err != nil {
			return sent, err
		}
		if k, _ := res.RowsAffected(); k == 0 {
			continue
		}
		if w.Games == 0 && w.PrevWeekGames == 0 {
			continue // nothing to say
		}
		if _, err := content.AddMoment(ctx, db, content.NewMoment{UserA: w.A, UserB: w.B, Kind: w.Kind(), Vars: w.Vars()}, now); err != nil {
			return sent, err
		}
		sent++
		if w.Games == 0 || notify == nil {
			continue
		}
		for _, u := range []int64{w.A, w.B} {
			mine, theirs, friend := w.Score(u)
			friendID := w.B
			if u == w.B {
				friendID = w.A
			}
			notify.Notify(ctx, u, notifier.Alert{
				Kind:  notifier.TypeRecap,
				Title: "📅 Hafte ka hisaab aa gaya!",
				Body:  fmt.Sprintf("Aap %d – %d %s · %d games. Dekhiye kaun aage raha!", mine, theirs, friend, w.Games),
				URL:   fmt.Sprintf("/dost/%d", friendID),
				Tag:   "recap",
			})
		}
	}
	return sent, nil
}
