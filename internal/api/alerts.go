package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dost/internal/content"
	"dost/internal/games"
	"dost/internal/notifier"
)

// Alerts are sent after the transaction commits, so a failed or slow
// push never undoes a move.

// lineFor returns a moment's dost line with its blanks filled in.
func (s *Server) lineFor(ctx context.Context, momentID int64) string {
	var text, vars string
	if err := s.DB.QueryRowContext(ctx, `
		SELECT v.text, m.vars FROM moments m JOIN voice_lines v ON v.id = m.line_id WHERE m.id = ?`,
		momentID).Scan(&text, &vars); err != nil {
		return ""
	}
	m := map[string]any{}
	_ = json.Unmarshal([]byte(vars), &m)
	return content.Fill(text, m)
}

func challengeURL(id int64) string { return fmt.Sprintf("/c/%d", id) }
func challengeTag(id int64) string { return fmt.Sprintf("c%d", id) }

// alertYourTurn tells the player whose turn it now is.
func (s *Server) alertYourTurn(ctx context.Context, challengeID, to int64) {
	if s.Notify == nil {
		return
	}
	c, err := loadChallenge(ctx, s.DB, challengeID, to)
	if err != nil {
		return
	}
	other := c.From
	if c.From.ID == to && c.To != nil {
		other = *c.To
	}
	name := games.Names[c.Game]
	a := notifier.Alert{
		Kind:    notifier.TypeYourTurn,
		Title:   fmt.Sprintf("%s sent %s", other.Name, name),
		Body:    "Aapki baari, dost! 24 hours to answer.",
		URL:     challengeURL(c.ID),
		Tag:     challengeTag(c.ID),
		Actions: []notifier.Action{{Action: "open", Title: "Play now"}, {Action: "later", Title: "Later"}},
	}
	switch c.Game {
	case "tic_tac_toe", "connect_four", "word_chain":
		var b games.Board
		_ = json.Unmarshal([]byte(c.Payload), &b)
		if b.Moves > 1 {
			a.Title = fmt.Sprintf("%s made a move in %s", other.Name, name)
		}
		a.Body = "Aapki baari, dost! Your move."
		if c.Game == "word_chain" {
			var wc games.WCBoard
			_ = json.Unmarshal([]byte(c.Payload), &wc)
			a.Body = fmt.Sprintf("Aapki baari! A word starting with %q.", strings.ToUpper(wc.Next))
		}
	case "bulls_cows":
		a.Body = "Ek secret number crack kijiye. Aapki baari, dost!"
	case "trivia", "dialogue":
		a.Body = "5 sawaal, aapke liye. Dekhte hain kaun jeetta hai!"
	case "scribble":
		var cl games.Clue
		_ = json.Unmarshal([]byte(c.Payload), &cl)
		a.Body = "Guess the drawing. Aapki baari, dost!"
		a.Image = fmt.Sprintf("/api/drawings/%d", cl.DrawingID)
	case "would_you_rather":
		// Two choices fit the two buttons: answer from the alert.
		var q games.Question
		_ = json.Unmarshal([]byte(c.Payload), &q)
		if len(q.Options) == 2 {
			a.Body = q.Question + " What did " + other.Name + " pick?"
			a.Actions = []notifier.Action{{Action: "0", Title: q.Options[0]}, {Action: "1", Title: q.Options[1]}}
			a.Answer = &notifier.AnswerRef{ChallengeID: c.ID}
		}
	}
	s.Notify.Notify(ctx, to, a)
}

// alertResult tells a player how a game ended, with its dost line.
func (s *Server) alertResult(ctx context.Context, challengeID, to, momentID int64) {
	if s.Notify == nil {
		return
	}
	c, err := loadChallenge(ctx, s.DB, challengeID, to)
	if err != nil {
		return
	}
	other := c.From
	if c.From.ID == to && c.To != nil {
		other = *c.To
	}
	name := games.Names[c.Game]
	title := fmt.Sprintf("%s finished %s", other.Name, name)
	switch c.result(to) {
	case "won":
		title = fmt.Sprintf("You won %s against %s!", name, other.Name)
	case "lost":
		title = fmt.Sprintf("%s won %s", other.Name, name)
	case "tie":
		title = fmt.Sprintf("%s with %s: a tie", name, other.Name)
	}
	body := s.lineFor(ctx, momentID)
	if body == "" {
		body = "Tap to see the result."
	}
	s.Notify.Notify(ctx, to, notifier.Alert{
		Kind: notifier.TypeResult, Title: title, Body: body,
		URL: challengeURL(c.ID), Tag: challengeTag(c.ID),
	})
}

// alertSimple sends an alert that only needs a title, body and link.
func (s *Server) alertSimple(ctx context.Context, to int64, kind, title, body, url, tag string) {
	if s.Notify == nil {
		return
	}
	s.Notify.Notify(ctx, to, notifier.Alert{Kind: kind, Title: title, Body: body, URL: url, Tag: tag})
}
