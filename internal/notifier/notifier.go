// Package notifier sends alerts to players' phones with Web Push. It
// applies each player's settings (alert types, quiet hours) and an
// hourly limit; held-back alerts go out later as one summary.
//
// The transport sits behind the small Sender interface, so tests use a
// fake and another provider could be plugged in by config.
package notifier

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

// Alert types. Each can be turned off in Profile.
const (
	TypeYourTurn = "your_turn" // a friend sent a challenge or made a move
	TypeResult   = "result"    // a challenge you sent is finished
	TypeNudge    = "nudge"     // a friend nudged you
	TypeDare     = "dare"      // a friend dared you
	TypeApproval = "approval"  // a reward waiting for your answer
	TypeCoupon   = "coupon"    // a friend redeemed a reward: you owe it
	TypeStreak   = "streak"    // your streak breaks tonight
	TypeRecap    = "recap"     // the weekly summary on Sunday evening
	typeSummary  = "summary"
	typeTest     = "test"
)

// Types lists the alert types players can turn on and off.
var Types = []string{TypeYourTurn, TypeResult, TypeNudge, TypeDare, TypeApproval, TypeCoupon, TypeStreak, TypeRecap}

// MaxPerHour is how many alerts one player gets in an hour before the
// rest wait for a summary. High enough for two friends playing back and
// forth; it only stops a flood. Chrome marks a site as possible spam
// when it sends many alerts that nobody taps, so keep this low.
const MaxPerHour = 10

// ActiveWindow: a player who made a request this recently has the app
// open (it polls every 8 s, and only while visible). Turn and result
// alerts for them are held back, because the app already shows the
// change; a pushed alert there is only noise that gets dismissed.
const ActiveWindow = 30 * time.Second

// inApp lists the alert types the open app shows by itself.
var inApp = map[string]bool{TypeYourTurn: true, TypeResult: true}

// Action is an alert button. Chrome shows at most two.
type Action struct {
	Action string `json:"action"`
	Title  string `json:"title"`
}

// Alert is what the service worker shows.
type Alert struct {
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	URL     string   `json:"url"`             // opened on tap
	Tag     string   `json:"tag,omitempty"`   // a new alert with the same tag replaces the old one
	Image   string   `json:"image,omitempty"` // big picture (Scribble)
	Actions []Action `json:"actions,omitempty"`
	// Answer lets a button answer the challenge from the alert
	// (Would You Rather): POST /api/challenges/{ID}/respond.
	Answer *AnswerRef `json:"answer,omitempty"`
}

// AnswerRef names the challenge an alert's buttons answer.
type AnswerRef struct {
	ChallengeID int64 `json:"challenge_id"`
}

// Subscription is one browser's push address.
type Subscription struct {
	ID       int64
	Endpoint string
	P256dh   string
	Auth     string
}

// Sender delivers one payload to one subscription. gone reports that
// the subscription no longer exists and should be deleted.
type Sender interface {
	Send(ctx context.Context, sub Subscription, payload []byte) (gone bool, err error)
}

// Notifier decides whether and when to send, and records what was sent.
type Notifier struct {
	DB     *sql.DB
	Sender Sender
	Now    func() time.Time
	// Async sends in the background so handlers return quickly. Tests
	// leave it off.
	Async bool
	// ActiveWait is how long an alert for a player in the app waits
	// before it is sent anyway, in case they closed the app without
	// seeing it (Async only; default 45 s).
	ActiveWait time.Duration

	seen sync.Map // user id -> time.Time of their last request
}

// Seen records that a player made a request: the app is open.
func (n *Notifier) Seen(userID int64) {
	if n != nil {
		n.seen.Store(userID, n.now())
	}
}

// seenAt is the time of the player's last request, or zero.
func (n *Notifier) seenAt(userID int64) time.Time {
	if v, ok := n.seen.Load(userID); ok {
		return v.(time.Time)
	}
	return time.Time{}
}

// active reports whether the player made a request in ActiveWindow.
func (n *Notifier) active(userID int64) bool {
	t := n.seenAt(userID)
	return !t.IsZero() && n.now().Sub(t) < ActiveWindow
}

func (n *Notifier) now() time.Time {
	if n.Now != nil {
		return n.Now()
	}
	return time.Now()
}

// IST is the clock for quiet hours.
var IST = mustLoad("Asia/Kolkata")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Settings are a player's alert choices, stored as JSON in
// users.notify_settings. Missing fields take the defaults.
type Settings struct {
	Off        map[string]bool `json:"off"`         // alert types turned off
	QuietStart string          `json:"quiet_start"` // "22:00"; empty = no quiet hours
	QuietEnd   string          `json:"quiet_end"`   // "08:00"
	Weekends   bool            `json:"weekends"`    // quiet all Saturday and Sunday
}

// DefaultSettings: every alert on, no quiet hours. Quiet hours are
// hidden in the app for now; the logic stays so they can come back.
func DefaultSettings() Settings {
	return Settings{Off: map[string]bool{}}
}

// ParseSettings reads stored JSON over the defaults.
func ParseSettings(raw string) Settings {
	s := DefaultSettings()
	if raw != "" && raw != "{}" {
		_ = json.Unmarshal([]byte(raw), &s)
	}
	if s.Off == nil {
		s.Off = map[string]bool{}
	}
	return s
}

// ValidClock checks "HH:MM".
func ValidClock(c string) bool {
	_, err := time.Parse("15:04", c)
	return err == nil
}

func minutes(c string) int {
	t, _ := time.Parse("15:04", c)
	return t.Hour()*60 + t.Minute()
}

// Quiet reports whether t (any zone) falls in the player's quiet time.
func (s Settings) Quiet(t time.Time) bool {
	t = t.In(IST)
	if s.Weekends && (t.Weekday() == time.Saturday || t.Weekday() == time.Sunday) {
		return true
	}
	if s.QuietStart == "" || s.QuietEnd == "" || s.QuietStart == s.QuietEnd {
		return false
	}
	now, a, b := t.Hour()*60+t.Minute(), minutes(s.QuietStart), minutes(s.QuietEnd)
	if a < b {
		return now >= a && now < b
	}
	return now >= a || now < b // wraps past midnight, e.g. 22:00 to 08:00
}

// Notify sends an alert to a player now, or queues it for the summary
// when it is quiet time or the player hit the hourly limit. An alert
// type the player turned off is dropped.
func (n *Notifier) Notify(ctx context.Context, userID int64, a Alert) {
	if n == nil || n.Sender == nil {
		return
	}
	run := func(ctx context.Context) {
		if err := n.notify(ctx, userID, a); err != nil {
			log.Printf("notify user %d (%s): %v", userID, a.Kind, err)
		}
	}
	if inApp[a.Kind] && n.active(userID) {
		if !n.Async {
			return // the open app shows it
		}
		// Wait, then send only if the app has not polled since: the
		// player left before the change reached the screen.
		at := n.now()
		wait := n.ActiveWait
		if wait == 0 {
			wait = 45 * time.Second
		}
		go func() {
			time.Sleep(wait)
			if n.seenAt(userID).After(at) {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			run(ctx)
		}()
		return
	}
	if n.Async {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			run(ctx)
		}()
		return
	}
	run(ctx)
}

func (n *Notifier) settings(ctx context.Context, userID int64) (Settings, error) {
	var raw string
	err := n.DB.QueryRowContext(ctx, `SELECT notify_settings FROM users WHERE id = ?`, userID).Scan(&raw)
	return ParseSettings(raw), err
}

func (n *Notifier) notify(ctx context.Context, userID int64, a Alert) error {
	s, err := n.settings(ctx, userID)
	if err != nil {
		return err
	}
	if s.Off[a.Kind] && a.Kind != typeTest {
		return nil
	}
	subs, err := n.subscriptions(ctx, userID)
	if err != nil || len(subs) == 0 {
		return err
	}
	now := n.now()
	if a.Kind != typeTest {
		sent, err := n.sentLastHour(ctx, userID, now)
		if err != nil {
			return err
		}
		if s.Quiet(now) || sent >= MaxPerHour {
			payload, _ := json.Marshal(a)
			_, err := n.DB.ExecContext(ctx,
				`INSERT INTO notify_queue (user_id, kind, payload, created_at) VALUES (?, ?, ?, ?)`,
				userID, a.Kind, string(payload), now.Unix())
			return err
		}
	}
	return n.send(ctx, userID, subs, a, now)
}

// Test sends a test alert straight away, ignoring quiet hours and the
// limit. It reports how many devices it was sent to.
func (n *Notifier) Test(ctx context.Context, userID int64) (int, error) {
	if n == nil || n.Sender == nil {
		return 0, fmt.Errorf("alerts are not set up on this server")
	}
	subs, err := n.subscriptions(ctx, userID)
	if err != nil || len(subs) == 0 {
		return 0, err
	}
	a := Alert{Kind: typeTest, Title: "Dost", Body: "Alerts are on. Aapki baari aayegi toh pata chal jaayega!", URL: "/", Tag: "test"}
	return len(subs), n.send(ctx, userID, subs, a, n.now())
}

func (n *Notifier) subscriptions(ctx context.Context, userID int64) ([]Subscription, error) {
	rows, err := n.DB.QueryContext(ctx,
		`SELECT id, endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Subscription
	for rows.Next() {
		var s Subscription
		if err := rows.Scan(&s.ID, &s.Endpoint, &s.P256dh, &s.Auth); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (n *Notifier) sentLastHour(ctx context.Context, userID int64, now time.Time) (int, error) {
	var c int
	err := n.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notify_log WHERE user_id = ? AND sent_at > ?`, userID, now.Add(-time.Hour).Unix()).Scan(&c)
	return c, err
}

// send delivers to every device and deletes subscriptions that are gone.
func (n *Notifier) send(ctx context.Context, userID int64, subs []Subscription, a Alert, now time.Time) error {
	payload, _ := json.Marshal(a)
	var firstErr error
	for _, s := range subs {
		gone, err := n.Sender.Send(ctx, s, payload)
		if gone {
			if _, err := n.DB.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = ?`, s.ID); err != nil {
				return err
			}
			continue
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if a.Kind != typeTest { // test alerts do not count toward the limit
		if _, err := n.DB.ExecContext(ctx, `INSERT INTO notify_log (user_id, sent_at) VALUES (?, ?)`, userID, now.Unix()); err != nil {
			return err
		}
	}
	return firstErr
}

// Flush sends held-back alerts for players whose quiet time is over and
// who are under the hourly limit: one alert as it was, or several as a
// summary. The jobs package runs it every 15 minutes.
func (n *Notifier) Flush(ctx context.Context) error {
	if n == nil || n.Sender == nil {
		return nil
	}
	rows, err := n.DB.QueryContext(ctx, `SELECT DISTINCT user_id FROM notify_queue`)
	if err != nil {
		return err
	}
	var users []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		users = append(users, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	now := n.now()
	for _, uid := range users {
		if err := n.flushUser(ctx, uid, now); err != nil {
			log.Printf("notify flush user %d: %v", uid, err)
		}
	}
	return nil
}

func (n *Notifier) flushUser(ctx context.Context, userID int64, now time.Time) error {
	s, err := n.settings(ctx, userID)
	if err != nil {
		return err
	}
	if s.Quiet(now) {
		return nil
	}
	if sent, err := n.sentLastHour(ctx, userID, now); err != nil || sent >= MaxPerHour {
		return err
	}
	rows, err := n.DB.QueryContext(ctx,
		`SELECT id, payload FROM notify_queue WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return err
	}
	var (
		ids    []int64
		alerts []Alert
	)
	for rows.Next() {
		var (
			id  int64
			raw string
			a   Alert
		)
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return err
		}
		_ = json.Unmarshal([]byte(raw), &a)
		ids, alerts = append(ids, id), append(alerts, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(alerts) == 0 {
		return err
	}
	a := alerts[0]
	if len(alerts) > 1 {
		a = Summary(alerts)
	}
	if _, err := n.DB.ExecContext(ctx,
		`DELETE FROM notify_queue WHERE user_id = ? AND id <= ?`, userID, ids[len(ids)-1]); err != nil {
		return err
	}
	subs, err := n.subscriptions(ctx, userID)
	if err != nil || len(subs) == 0 {
		return err
	}
	return n.send(ctx, userID, subs, a, now)
}

// Summary turns several held-back alerts into one.
func Summary(alerts []Alert) Alert {
	titles := make([]string, 0, 3)
	for i := len(alerts) - 1; i >= 0 && len(titles) < 3; i-- {
		titles = append(titles, alerts[i].Title)
	}
	body := strings.Join(titles, " · ")
	if len(alerts) > 3 {
		body += fmt.Sprintf(" and %d more", len(alerts)-3)
	}
	return Alert{
		Kind:  typeSummary,
		Title: fmt.Sprintf("%d things waiting on Dost", len(alerts)),
		Body:  body,
		URL:   "/inbox",
		Tag:   "summary",
	}
}
