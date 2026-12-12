// Package jobs runs the background work inside the Go service, as
// goroutines with tickers. No queue or extra service.
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"dost/internal/ai"
	"dost/internal/content"
	"dost/internal/games"
	"dost/internal/notifier"
)

// Start runs the jobs until ctx is cancelled. notify and gen may be nil
// (alerts or AI off).
func Start(ctx context.Context, db *sql.DB, notify *notifier.Notifier, gen ai.Generator) {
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
