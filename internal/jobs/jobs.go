// Package jobs runs the background work inside the Go service, as
// goroutines with tickers. No queue or extra service.
package jobs

import (
	"context"
	"database/sql"
	"log"
	"time"

	"dost/internal/games"
	"dost/internal/notifier"
)

// Start runs the jobs until ctx is cancelled. notify may be nil
// (alerts off).
func Start(ctx context.Context, db *sql.DB, notify *notifier.Notifier) {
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
