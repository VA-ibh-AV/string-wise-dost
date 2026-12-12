package games

import (
	"context"
	"database/sql"
	"time"

	"dost/internal/content"
)

// ChallengeLife is how long a friend has to answer.
const ChallengeLife = 24 * time.Hour

// ExpireOverdue marks waiting challenges past their deadline as expired
// and records the "Naraz hoon main." moment for each, said by the
// sender who was left waiting.
func ExpireOverdue(ctx context.Context, db *sql.DB, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT c.id, c.game, c.from_user, fu.name, c.to_user, tu.name, COALESCE(c.turn_user, c.to_user)
		FROM challenges c
		JOIN users fu ON fu.id = c.from_user
		JOIN users tu ON tu.id = c.to_user
		WHERE c.status = 'waiting' AND c.expires_at IS NOT NULL AND c.expires_at <= ?`, now.Unix())
	if err != nil {
		return err
	}
	type overdue struct {
		id, from, to, turn int64
		game, fromN, toN   string
	}
	var list []overdue
	for rows.Next() {
		var o overdue
		if err := rows.Scan(&o.id, &o.game, &o.from, &o.fromN, &o.to, &o.toN, &o.turn); err != nil {
			rows.Close()
			return err
		}
		list = append(list, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, o := range list {
		// In Tic-tac-toe the sender can be the one who ran out of time:
		// the line is said by whoever was left waiting.
		if o.turn == o.from {
			o.from, o.to, o.fromN, o.toN = o.to, o.from, o.toN, o.fromN
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE challenges SET status = 'expired', turn_user = NULL, finished_at = ? WHERE id = ?`,
			now.Unix(), o.id); err != nil {
			return err
		}
		if _, err := content.AddMoment(ctx, tx, content.NewMoment{
			UserA: o.from, UserB: o.to, ChallengeID: o.id,
			Kind: content.KindExpired, SaidBy: o.from,
			Vars: map[string]any{
				"sender_id": o.from, "sender": o.fromN,
				"responder_id": o.to, "responder": o.toN,
				"game": o.game,
			},
		}, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
