// Package streaks counts the days in a row that both friends of a pair
// played (sent, answered or made a move), in India time. Every 7th day
// pays both a small bonus; an 8 pm reminder warns a player whose streak
// is about to break.
package streaks

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"dost/internal/content"
	"dost/internal/credits"
)

// Bonus is what each friend earns on every 7th streak day.
const Bonus = 5

// Every is how often the bonus is paid (days 7, 14, 21...).
const Every = 7

// ReasonStreak is the credit history reason for the bonus.
const ReasonStreak = "streak"

// Querier is satisfied by *sql.DB and *sql.Tx.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Day is the India date of t, as stored in pair_days.
func Day(t time.Time) string { return t.In(credits.IST).Format("2006-01-02") }

func pair(x, y int64) (int64, int64) {
	if x > y {
		return y, x
	}
	return x, y
}

// Played records that user played with friend now. When this makes
// today count for the pair (both have played), it returns the new streak
// and pays the bonus on every 7th day. Otherwise it returns 0.
func Played(ctx context.Context, q Querier, user, friend int64, now time.Time) (int, error) {
	if friend == 0 || friend == user {
		return 0, nil
	}
	a, b := pair(user, friend)
	day := Day(now)
	var before int
	err := q.QueryRowContext(ctx, `SELECT a_played AND b_played FROM pair_days WHERE user_a = ? AND user_b = ? AND day = ?`,
		a, b, day).Scan(&before)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	col := "a_played"
	if user == b {
		col = "b_played"
	}
	if _, err := q.ExecContext(ctx, `
		INSERT INTO pair_days (user_a, user_b, day, `+col+`) VALUES (?, ?, ?, 1)
		ON CONFLICT (user_a, user_b, day) DO UPDATE SET `+col+` = 1`, a, b, day); err != nil {
		return 0, err
	}
	var both int
	if err := q.QueryRowContext(ctx, `SELECT a_played AND b_played FROM pair_days WHERE user_a = ? AND user_b = ? AND day = ?`,
		a, b, day).Scan(&both); err != nil {
		return 0, err
	}
	if before == 1 || both == 0 {
		return 0, nil
	}
	n, err := Current(ctx, q, a, b, now)
	if err != nil {
		return 0, err
	}
	if n > 0 && n%Every == 0 {
		for _, u := range []int64{a, b} {
			if err := credits.Add(ctx, q, u, Bonus, ReasonStreak, credits.Refs{}, now); err != nil {
				return n, err
			}
		}
		if _, err := content.AddMoment(ctx, q, content.NewMoment{
			UserA: a, UserB: b, Kind: content.KindStreak, Vars: map[string]any{"days": strconv.Itoa(n)},
		}, now); err != nil {
			return n, err
		}
	}
	return n, nil
}

// Current is the pair's streak: days in a row both played, ending today,
// or ending yesterday when today does not count yet.
func Current(ctx context.Context, q Querier, a, b int64, now time.Time) (int, error) {
	a, b = pair(a, b)
	rows, err := q.QueryContext(ctx, `
		SELECT day FROM pair_days WHERE user_a = ? AND user_b = ? AND a_played = 1 AND b_played = 1
		ORDER BY day DESC LIMIT 400`, a, b)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	t := now.In(credits.IST)
	want := Day(t)
	first := true
	n := 0
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return 0, err
		}
		if first && d != want {
			// Today does not count yet: the streak may still end yesterday.
			t = t.AddDate(0, 0, -1)
			want = Day(t)
		}
		first = false
		if d != want {
			break
		}
		n++
		t = t.AddDate(0, 0, -1)
		want = Day(t)
	}
	return n, rows.Err()
}

// Status is a pair's streak as the app shows it.
type Status struct {
	Days        int  `json:"days"`
	Today       bool `json:"today"`        // today already counts
	PlayedToday bool `json:"played_today"` // the viewer played today
}

// For returns the streak status of viewer with friend.
func For(ctx context.Context, q Querier, viewer, friend int64, now time.Time) (Status, error) {
	a, b := pair(viewer, friend)
	var s Status
	n, err := Current(ctx, q, a, b, now)
	if err != nil {
		return s, err
	}
	s.Days = n
	var ap, bp int
	err = q.QueryRowContext(ctx, `SELECT a_played, b_played FROM pair_days WHERE user_a = ? AND user_b = ? AND day = ?`,
		a, b, Day(now)).Scan(&ap, &bp)
	if err != nil && err != sql.ErrNoRows {
		return s, err
	}
	s.Today = ap == 1 && bp == 1
	s.PlayedToday = (viewer == a && ap == 1) || (viewer == b && bp == 1)
	return s, nil
}

// Reminder is a player to warn that the streak breaks tonight.
type Reminder struct {
	User, Friend int64
	FriendName   string
	Days         int
}

// ReminderHour is when, in India time, reminders go out.
const ReminderHour = 20

// MinReminder is the shortest streak worth a reminder.
const MinReminder = 2

// DueReminders lists, once per pair and day, the players who have not
// played today while their streak of 2+ days would break at midnight.
// It returns nothing outside the reminder hour.
func DueReminders(ctx context.Context, q Querier, now time.Time) ([]Reminder, error) {
	if now.In(credits.IST).Hour() != ReminderHour {
		return nil, nil
	}
	day := Day(now)
	yesterday := Day(now.In(credits.IST).AddDate(0, 0, -1))
	// Pairs that counted yesterday but not (yet) today.
	rows, err := q.QueryContext(ctx, `
		SELECT y.user_a, y.user_b, COALESCE(t.a_played, 0), COALESCE(t.b_played, 0), ua.name, ub.name
		FROM pair_days y
		LEFT JOIN pair_days t ON t.user_a = y.user_a AND t.user_b = y.user_b AND t.day = ?
		JOIN users ua ON ua.id = y.user_a
		JOIN users ub ON ub.id = y.user_b
		WHERE y.day = ? AND y.a_played = 1 AND y.b_played = 1
		  AND NOT (COALESCE(t.a_played, 0) = 1 AND COALESCE(t.b_played, 0) = 1)`, day, yesterday)
	if err != nil {
		return nil, err
	}
	type cand struct {
		a, b         int64
		ap, bp       int
		aName, bName string
	}
	var cands []cand
	for rows.Next() {
		var c cand
		if err := rows.Scan(&c.a, &c.b, &c.ap, &c.bp, &c.aName, &c.bName); err != nil {
			rows.Close()
			return nil, err
		}
		cands = append(cands, c)
	}
	rows.Close()
	var out []Reminder
	for _, c := range cands {
		n, err := Current(ctx, q, c.a, c.b, now)
		if err != nil {
			return nil, err
		}
		if n < MinReminder {
			continue
		}
		res, err := q.ExecContext(ctx, `
			INSERT INTO streak_events (user_a, user_b, day, kind) VALUES (?, ?, ?, 'reminder') ON CONFLICT DO NOTHING`,
			c.a, c.b, day)
		if err != nil {
			return nil, err
		}
		if k, _ := res.RowsAffected(); k == 0 {
			continue // already reminded today
		}
		if c.ap == 0 {
			out = append(out, Reminder{User: c.a, Friend: c.b, FriendName: c.bName, Days: n})
		}
		if c.bp == 0 {
			out = append(out, Reminder{User: c.b, Friend: c.a, FriendName: c.aName, Days: n})
		}
	}
	return out, nil
}

// MinEnded is the shortest broken streak that gets a feed line.
const MinEnded = 3

// MarkEnded posts the streak-end line, once, for pairs whose streak of
// 3+ days ended yesterday (they both played the day before, not
// yesterday). It reports how many lines it posted.
func MarkEnded(ctx context.Context, q Querier, now time.Time) (int, error) {
	t := now.In(credits.IST)
	yesterday := Day(t.AddDate(0, 0, -1))
	before := Day(t.AddDate(0, 0, -2))
	rows, err := q.QueryContext(ctx, `
		SELECT p.user_a, p.user_b FROM pair_days p
		WHERE p.day = ? AND p.a_played = 1 AND p.b_played = 1
		  AND NOT EXISTS (SELECT 1 FROM pair_days y WHERE y.user_a = p.user_a AND y.user_b = p.user_b
		                  AND y.day = ? AND y.a_played = 1 AND y.b_played = 1)`, before, yesterday)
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
	posted := 0
	for _, p := range pairs {
		// The streak as it stood at the end of the day before yesterday.
		n, err := Current(ctx, q, p[0], p[1], t.AddDate(0, 0, -2))
		if err != nil {
			return posted, err
		}
		if n < MinEnded {
			continue
		}
		res, err := q.ExecContext(ctx, `
			INSERT INTO streak_events (user_a, user_b, day, kind) VALUES (?, ?, ?, 'ended') ON CONFLICT DO NOTHING`,
			p[0], p[1], yesterday)
		if err != nil {
			return posted, err
		}
		if k, _ := res.RowsAffected(); k == 0 {
			continue
		}
		if _, err := content.AddMoment(ctx, q, content.NewMoment{
			UserA: p[0], UserB: p[1], Kind: content.KindStreakEnd, Vars: map[string]any{"days": strconv.Itoa(n)},
		}, now); err != nil {
			return posted, err
		}
		posted++
	}
	return posted, nil
}

// ReminderText is the alert body for a reminder.
func ReminderText(r Reminder) (title, body string) {
	return fmt.Sprintf("🔥 %d din ki streak with %s", r.Days, r.FriendName),
		"Aaj raat toot jaayegi! Ek chhota sa game khel lijiye."
}

// Longest is the pair's longest run of days in a row that both played.
func Longest(ctx context.Context, q Querier, a, b int64) (int, error) {
	a, b = pair(a, b)
	rows, err := q.QueryContext(ctx, `
		SELECT day FROM pair_days WHERE user_a = ? AND user_b = ? AND a_played = 1 AND b_played = 1
		ORDER BY day`, a, b)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	best, run := 0, 0
	var prev time.Time
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return 0, err
		}
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			return 0, err
		}
		if !prev.IsZero() && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		best = max(best, run)
		prev = t
	}
	return best, rows.Err()
}
