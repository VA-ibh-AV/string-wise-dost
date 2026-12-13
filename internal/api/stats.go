package api

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"dost/internal/credits"
	"dost/internal/games"
	"dost/internal/streaks"
)

// resultsFor says what each player gets from a finished game: a win, a
// loss, a tie, or "played" (took part without a point). In games played
// together (Would You Rather, Know Me, Scribble, Emoji Guess) only the
// guesser can score, so the score still moves.
func resultsFor(mode games.Mode, o games.Outcome) (sender, responder string) {
	switch mode {
	case games.Bluff:
		if o == games.Right {
			return "lost", "won"
		}
		return "won", "lost"
	case games.Together, games.Shared:
		if o == games.Right {
			return "played", "won"
		}
		return "played", "lost"
	}
	switch o {
	case games.SenderWins:
		return "won", "lost"
	case games.ResponderWins:
		return "lost", "won"
	}
	return "tie", "tie"
}

// saveResults records both players' results of a finished game.
func saveResults(ctx context.Context, tx *sql.Tx, c challengeRow, responder int64, mode games.Mode, o games.Outcome, now time.Time) error {
	rs, rr := resultsFor(mode, o)
	for _, r := range [][3]any{{c.From.ID, responder, rs}, {responder, c.From.ID, rr}} {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO game_results (challenge_id, user_id, friend_id, game, result, finished_at)
			VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`, c.ID, r[0], r[1], c.Game, r[2], now.Unix()); err != nil {
			return err
		}
	}
	return nil
}

// Score is wins and ties between two friends over some time.
type Score struct {
	Me     int `json:"me"`
	Friend int `json:"friend"`
	Ties   int `json:"ties"`
	Played int `json:"played"`
}

// GameScore is a Score for one game.
type GameScore struct {
	Game string `json:"game"`
	Score
}

// BestGame is the game a player wins most often (at least MinBestGame played).
type BestGame struct {
	Game   string `json:"game"`
	Wins   int    `json:"wins"`
	Played int    `json:"played"`
}

// MinBestGame is how many times a game must be played to be someone's best.
const MinBestGame = 3

// Stats is the head-to-head record of the viewer with one friend.
type Stats struct {
	Total      Score       `json:"total"`
	Week       Score       `json:"week"`
	WinRate    int         `json:"win_rate"` // percent of games the viewer won
	PerGame    []GameScore `json:"per_game"`
	BestMine   *BestGame   `json:"best_mine"`
	BestFriend *BestGame   `json:"best_friend"`
	Streak     int         `json:"streak"`
	BestStreak int         `json:"best_streak"`
}

// pairScore counts wins of the viewer and of the friend since a time.
// Both players' rows are read: in games played together only the
// guesser has a win or a loss, the other just "played".
func pairScore(ctx context.Context, q querier2, viewer, friend int64, since int64) (Score, map[string]*Score, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT user_id = ?, game, result, COUNT(*) FROM game_results
		WHERE ((user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)) AND finished_at >= ?
		GROUP BY 1, game, result`, viewer, viewer, friend, friend, viewer, since)
	if err != nil {
		return Score{}, nil, err
	}
	defer rows.Close()
	var total Score
	per := map[string]*Score{}
	for rows.Next() {
		var (
			mine         bool
			game, result string
			n            int
		)
		if err := rows.Scan(&mine, &game, &result, &n); err != nil {
			return total, nil, err
		}
		g := per[game]
		if g == nil {
			g = &Score{}
			per[game] = g
		}
		for _, sc := range []*Score{&total, g} {
			switch {
			case mine:
				sc.Played += n // count each game once, from the viewer's row
				if result == "won" {
					sc.Me += n
				} else if result == "tie" {
					sc.Ties += n
				}
			case result == "won":
				sc.Friend += n
			}
		}
	}
	return total, per, rows.Err()
}

// bestGame is the game where wins/played is highest for a player whose
// per-game score is seen from their side (wins in Me).
func bestGame(per map[string]*Score, friendSide bool) *BestGame {
	var best *BestGame
	for _, slug := range Games {
		sc := per[slug]
		if sc == nil || sc.Played < MinBestGame {
			continue
		}
		wins := sc.Me
		if friendSide {
			wins = sc.Friend
		}
		if wins == 0 {
			continue
		}
		if best == nil || wins*best.Played > best.Wins*sc.Played || (wins*best.Played == best.Wins*sc.Played && wins > best.Wins) {
			best = &BestGame{Game: slug, Wins: wins, Played: sc.Played}
		}
	}
	return best
}

// WeekStart is Monday 00:00 India time of now's week.
func WeekStart(now time.Time) time.Time {
	d := credits.DayStart(now)
	back := (int(d.Weekday()) + 6) % 7 // Monday = 0
	return d.AddDate(0, 0, -back)
}

func loadStats(ctx context.Context, q querier2, viewer, friend int64, now time.Time) (Stats, error) {
	var st Stats
	total, per, err := pairScore(ctx, q, viewer, friend, 0)
	if err != nil {
		return st, err
	}
	st.Total = total
	if st.Week, _, err = pairScore(ctx, q, viewer, friend, WeekStart(now).Unix()); err != nil {
		return st, err
	}
	if total.Played > 0 {
		st.WinRate = total.Me * 100 / total.Played
	}
	st.PerGame = []GameScore{}
	for _, slug := range Games {
		if sc := per[slug]; sc != nil {
			st.PerGame = append(st.PerGame, GameScore{Game: slug, Score: *sc})
		}
	}
	st.BestMine = bestGame(per, false)
	st.BestFriend = bestGame(per, true)
	if st.Streak, err = streaks.Current(ctx, q, viewer, friend, now); err != nil {
		return st, err
	}
	if st.BestStreak, err = streaks.Longest(ctx, q, viewer, friend); err != nil {
		return st, err
	}
	st.BestStreak = max(st.BestStreak, st.Streak)
	return st, nil
}

// handleStats is the head-to-head record with one friend, plus their
// latest finished games.
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	friendID, ok := s.friendFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	st, err := loadStats(ctx, s.DB, u.ID, friendID, s.now())
	if err != nil {
		serverError(w, err)
		return
	}
	friend, err := loadPerson(ctx, s.DB, friendID)
	if err != nil {
		serverError(w, err)
		return
	}
	rows, err := s.DB.QueryContext(ctx, challengeSelect+`
		WHERE c.status = 'finished' AND ((c.from_user = ? AND c.to_user = ?) OR (c.from_user = ? AND c.to_user = ?))
		ORDER BY c.finished_at DESC LIMIT 8`, u.ID, friendID, friendID, u.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	recent := []summary{}
	for rows.Next() {
		c, err := scanChallenge(rows)
		if err != nil {
			serverError(w, err)
			return
		}
		recent = append(recent, c.summary(u.ID))
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"friend": friend, "stats": st, "recent": recent})
}
