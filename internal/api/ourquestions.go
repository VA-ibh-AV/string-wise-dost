package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"dost/internal/games"
)

// OurQuestionsTheme is the name of a pair's deck of their own questions.
const OurQuestionsTheme = "Our questions"

// CustomGames are the games where players can write and save questions.
var CustomGames = map[string]bool{"would_you_rather": true, "know_me": true}

// saveOwnQuestion adds a question a player wrote to the pair's "Our
// questions" deck for the game, making the deck on first use. A question
// already in the deck (same text, any case) is reused. It returns the
// prompt id.
func saveOwnQuestion(ctx context.Context, q querier2, game string, creator, friend int64, question games.Question, now time.Time) (int64, error) {
	a, b := pair(creator, friend)
	var packID int64
	err := q.QueryRowContext(ctx, `SELECT id FROM packs WHERE user_a = ? AND user_b = ? AND game = ? AND custom = 1`, a, b, game).Scan(&packID)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := q.ExecContext(ctx, `
			INSERT INTO packs (user_a, user_b, game, theme, status, created_by, created_at, ready_at, custom)
			VALUES (?, ?, ?, ?, 'approved', ?, ?, ?, 1)`, a, b, game, OurQuestionsTheme, creator, now.Unix(), now.Unix())
		if err != nil {
			return 0, err
		}
		packID, _ = res.LastInsertId()
	} else if err != nil {
		return 0, err
	}
	var id int64
	err = q.QueryRowContext(ctx, `SELECT id FROM prompts WHERE pack_id = ? AND lower(text) = lower(?)`, packID, question.Question).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	opts, _ := json.Marshal(question.Options)
	res, err := q.ExecContext(ctx, `
		INSERT INTO prompts (game, text, options, source, pack_id, created_at) VALUES (?, ?, ?, 'custom', ?, ?)`,
		game, question.Question, string(opts), packID, now.Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
