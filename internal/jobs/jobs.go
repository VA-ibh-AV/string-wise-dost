// Package jobs runs the background work inside the Go service, as
// goroutines with tickers. No queue or extra service.
package jobs

import (
	"context"
	"database/sql"
	"log"
	"time"

	"dost/internal/games"
)

// Start runs the jobs until ctx is cancelled.
func Start(ctx context.Context, db *sql.DB) {
	go every(ctx, 5*time.Minute, "expire challenges", func() error {
		return games.ExpireOverdue(ctx, db, time.Now())
	})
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
