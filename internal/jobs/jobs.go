// Package jobs runs the background work inside the Go service, as
// goroutines with tickers. No queue or extra service.
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"dost/internal/ai"
	"dost/internal/content"
	"dost/internal/games"
	"dost/internal/notifier"
	"dost/internal/recap"
	"dost/internal/streaks"
)

// Start runs the jobs until ctx is cancelled. notify and gen may be nil
// (alerts or AI off).
func Start(ctx context.Context, db *sql.DB, notify *notifier.Notifier, gen ai.Generator, drawingsDir string) {
	go every(ctx, 5*time.Minute, "expire challenges", func() error {
		return games.ExpireOverdue(ctx, db, time.Now())
	})
	if notify != nil {
		// Held-back alerts go out as a summary after quiet hours or
		// once the hourly limit allows.
		go every(ctx, 15*time.Minute, "alert summaries", func() error {
			return notify.Flush(ctx)
		})
	}
	// A pack still cooking after a restart will never finish.
	if _, err := db.ExecContext(ctx, `UPDATE packs SET status = 'failed' WHERE status = 'cooking' AND created_at < ?`,
		time.Now().Add(-5*time.Minute).Unix()); err != nil {
		log.Printf("job stale packs: %v", err)
	}
	go every(ctx, 7*24*time.Hour, "clean drawings", func() error {
		n, err := CleanDrawings(ctx, db, drawingsDir, time.Now())
		if n > 0 {
			log.Printf("cleaned %d old drawings", n)
		}
		return err
	})
	go every(ctx, 15*time.Minute, "streaks", func() error { return Streaks(ctx, db, notify, time.Now()) })
	go every(ctx, 15*time.Minute, "weekly recap", func() error {
		_, err := recap.Send(ctx, db, notify, time.Now())
		return err
	})
	if gen != nil {
		go every(ctx, time.Hour, "ai content", func() error { return AIContent(ctx, db, gen, time.Now()) })
	}
}

// AIContent tops up game content that a pair is running low on, and
// writes fresh dost lines once a week. Games never wait for it.
func AIContent(ctx context.Context, db *sql.DB, gen ai.Generator, now time.Time) error {
	n, err := content.Refill(ctx, db, gen, now)
	if n > 0 {
		log.Printf("ai refill: saved %d items", n)
	}
	if err != nil {
		return err
	}
	due, err := content.LinesDue(ctx, db, now)
	if err != nil || !due {
		return err
	}
	lines, err := content.FreshLines(ctx, db, gen, now)
	if errors.Is(err, content.ErrBudget) {
		return nil
	}
	if lines > 0 {
		log.Printf("ai lines: saved %d dost lines", lines)
	}
	return err
}

func every(ctx context.Context, d time.Duration, name string, fn func() error) {
	t := time.NewTicker(d)
	defer t.Stop()
	for {
		if err := fn(); err != nil && ctx.Err() == nil {
			log.Printf("job %s: %v", name, err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Streaks posts the streak-end line for streaks that broke yesterday and,
// at 8 pm India time, reminds players whose streak breaks tonight.
func Streaks(ctx context.Context, db *sql.DB, notify *notifier.Notifier, now time.Time) error {
	if _, err := streaks.MarkEnded(ctx, db, now); err != nil {
		return err
	}
	due, err := streaks.DueReminders(ctx, db, now)
	if err != nil {
		return err
	}
	for _, r := range due {
		title, body := streaks.ReminderText(r)
		notify.Notify(ctx, r.User, notifier.Alert{Kind: notifier.TypeStreak, Title: title, Body: body, URL: "/play", Tag: "streak"})
	}
	return nil
}

// DrawingsKeep is how long a finished game's drawing is kept.
const DrawingsKeep = 30 * 24 * time.Hour

// CleanDrawings deletes Scribble drawings from games that finished or
// expired more than 30 days ago, and uploads never sent within a day.
// It reports how many it deleted.
func CleanDrawings(ctx context.Context, db *sql.DB, dir string, now time.Time) (int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT d.id, d.file FROM drawings d
		LEFT JOIN challenges c ON c.id = d.challenge_id
		WHERE (d.challenge_id IS NULL AND d.created_at < ?)
		   OR (c.status IN ('finished', 'expired') AND COALESCE(c.finished_at, c.created_at) < ?)`,
		now.Add(-24*time.Hour).Unix(), now.Add(-DrawingsKeep).Unix())
	if err != nil {
		return 0, err
	}
	type old struct {
		id   int64
		file string
	}
	var list []old
	for rows.Next() {
		var o old
		if err := rows.Scan(&o.id, &o.file); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, o := range list {
		// The file name is random hex made by the server; Base guards anyway.
		if err := os.Remove(filepath.Join(dir, filepath.Base(o.file))); err != nil && !errors.Is(err, os.ErrNotExist) {
			return n, err
		}
		if _, err := db.ExecContext(ctx, `DELETE FROM drawings WHERE id = ?`, o.id); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
