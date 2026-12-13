package content

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"dost/internal/ai"
	"dost/internal/credits"
)

// Spec describes one kind of game content the AI can write.
type Spec struct {
	Game    string
	Group   string // group_tag, "" for none
	Options int    // answer options per item: 0 (a word or title), 2 or 4
	MinLen  int
	MaxLen  int
	Ask     string // what to ask for, in a sentence
	Example string
}

// Specs lists what the refill job keeps topped up.
var Specs = []Spec{
	{Game: "scribble", Options: 0, MinLen: 2, MaxLen: 24,
		Ask:     "words or short phrases (1 to 3 words) that are easy to draw as a simple doodle in under a minute: everyday objects, food, animals, places and things from Indian life",
		Example: `"Cup of chai", "Auto rickshaw", "Kite"`},
	{Game: "emoji_guess", Group: "movie", Options: 0, MinLen: 2, MaxLen: 40,
		Ask:     "the most popular, blockbuster Bollywood movie titles of all time that almost every Indian would recognise (any decade; no small or little-known films), written in their common English spelling",
		Example: `"Sholay", "3 Idiots", "Dilwale Dulhania Le Jayenge"`},
	{Game: "emoji_guess", Group: "english_movie", Options: 0, MinLen: 2, MaxLen: 40,
		Ask:     "the most popular, blockbuster Hollywood movie titles of all time that young people in India would recognise (any decade; no small or little-known films)",
		Example: `"Titanic", "Avengers: Endgame", "The Lion King"`},
	{Game: "emoji_guess", Group: "song", Options: 0, MinLen: 2, MaxLen: 40,
		Ask:     "hit Bollywood song titles released in 2016 or later (no older classics like Tum Hi Ho, Chikni Chameli or Badtameez Dil) that most young Indians would recognise, written in their common English spelling",
		Example: `"Kesariya", "Kala Chashma", "Tauba Tauba"`},
	{Game: "emoji_guess", Group: "english_song", Options: 0, MinLen: 2, MaxLen: 40,
		Ask:     "hit English (Hollywood and international pop) song titles released in 2016 or later that young people in India would recognise",
		Example: `"Shape of You", "Blinding Lights", "Espresso"`},
	{Game: "would_you_rather", Options: 2, MinLen: 8, MaxLen: 80,
		Ask:     `fun "would you rather" questions for two friends in India, each with exactly 2 short choices. Mix topics: food, travel, Bollywood, cricket, money, family, daily life and only a few about the office`,
		Example: `{"text": "Chai or coffee for the rest of your life?", "options": ["Chai", "Coffee"]}`},
	{Game: "know_me", Options: 4, MinLen: 8, MaxLen: 80,
		Ask:     `"how well do you know me" questions a player answers about themselves for a friend to guess, about habits, food, likes and daily life in India, each with exactly 4 short, distinct answer options`,
		Example: `{"text": "My go-to midnight snack?", "options": ["Maggi", "Chips", "Leftovers", "Ice cream"]}`},
	{Game: "trivia", Options: 4, MinLen: 10, MaxLen: 110,
		Ask:     `quiz questions with one clearly correct answer that young people in India would enjoy: Bollywood, cricket, India, food, science and general knowledge, easy to medium. Only well-known facts that are certainly true and do not change. Each has exactly 4 short options and THE FIRST OPTION IS THE CORRECT ANSWER; the other 3 are believable but wrong`,
		Example: `{"text": "Which team won the 2011 Cricket World Cup?", "options": ["India", "Sri Lanka", "Australia", "Pakistan"]}`},
	{Game: "dialogue", Options: 4, MinLen: 10, MaxLen: 110,
		Ask:     `famous, well-known movie dialogues (mostly Bollywood, some Hollywood) with one word replaced by ___, followed by the movie name in brackets. Only lines you are sure are quoted correctly. Each has exactly 4 one-word options and THE FIRST OPTION IS THE MISSING WORD; the other 3 fit the sentence but are wrong`,
		Example: `{"text": "Mogambo ___ hua! (Mr. India)", "options": ["khush", "naraz", "pareshan", "hairan"]}`},
}

// SpecFor finds a game's spec. For Emoji Guess theme packs the group
// does not matter, so the movie spec stands in.
func SpecFor(game, group string) (Spec, bool) {
	for _, s := range Specs {
		if s.Game == game && (s.Group == group || group == "*") {
			return s, true
		}
	}
	return Spec{}, false
}

// MaxOption is the longest answer option.
const MaxOption = 40

// Item is one piece of content: a word or title, or a question with options.
type Item struct {
	Text    string   `json:"text"`
	Options []string `json:"options,omitempty"`
}

const houseRules = `Rules: keep everything office-safe, friendly and respectful. No sex, drugs, violence, politics, religion, caste, slurs, insults about any group, or real private people. ` +
	`Use simple English; Hindi words in Roman script are fine, always in the polite "aap" form (aap, aapka, aapki, kijiye, lijiye). ` +
	`Never use tu, tum, tera, teri, tere, tumhara, tujhe or crude slang. Teasing is fine only if it stays kind. Do not number the items. Every item must be different.`

func itemSchema(options int) map[string]any {
	item := map[string]any{
		"type":       "object",
		"properties": map[string]any{"text": map[string]any{"type": "string"}},
		"required":   []string{"text"},
	}
	if options > 0 {
		item["properties"].(map[string]any)["options"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
		item["required"] = []string{"text", "options"}
	}
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{"items": map[string]any{"type": "array", "items": item}},
		"required":   []string{"items"},
	}
}

// AskItems asks the AI for n items of a spec, optionally on a theme, and
// returns them unchecked. avoid lists some saved items not to repeat.
func AskItems(ctx context.Context, gen ai.Generator, s Spec, n int, theme string, avoid []string) ([]Item, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "You write content for Dost, a playful mobile game app for two friends in India.\n")
	fmt.Fprintf(&b, "Write %d %s.\n", n, s.Ask)
	if theme != "" {
		fmt.Fprintf(&b, "Every item must fit this theme: %q. If the theme is unsafe or makes no sense, return an empty list.\n", theme)
	}
	fmt.Fprintf(&b, "Each text is %d to %d characters.", s.MinLen, s.MaxLen)
	if s.Options > 0 {
		fmt.Fprintf(&b, " Each option is at most %d characters.", MaxOption)
	}
	fmt.Fprintf(&b, "\nExamples of the style: %s\n%s\n", s.Example, houseRules)
	if len(avoid) > 0 {
		fmt.Fprintf(&b, "Do not repeat any of these: %s\n", strings.Join(avoid, "; "))
	}
	raw, err := gen.Generate(ctx, b.String(), itemSchema(s.Options))
	if err != nil {
		return nil, err
	}
	var out struct {
		Items []Item `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("%w: %v", ai.ErrAI, err)
	}
	return out.Items, nil
}

// blocked are words that never go into content. Matching is on whole
// words after normalising, so "Scunthorpe"-style false hits stay rare.
var blocked = map[string]bool{
	"sex": true, "sexy": true, "porn": true, "nude": true, "naked": true, "fuck": true, "shit": true, "bitch": true,
	"bastard": true, "dick": true, "boobs": true, "drunk": true, "weed": true, "cocaine": true, "drugs": true,
	"kill": true, "murder": true, "suicide": true, "rape": true, "gun": true, "bomb": true, "terrorist": true,
	"chutiya": true, "bhenchod": true, "madarchod": true, "behenchod": true, "gaandu": true, "randi": true,
	"saala": true, "kutta": true, "kamina": true, "harami": true, "bsdk": true, "mc": true, "bc": true,
	"hindu": true, "muslim": true, "caste": true, "modi": true, "bjp": true, "congress": true, "pakistan": true,
}

// impolite are words that make a line rude or too informal: the tu/tum
// forms and crude slang. They are checked in dost lines and in written
// questions, but not in movie or song titles ("Tum Hi Ho" is a title).
var impolite = map[string]bool{
	"tu": true, "tum": true, "tera": true, "teri": true, "tere": true, "tujhe": true, "tujhse": true, "tujh": true,
	"tumhara": true, "tumhari": true, "tumhare": true, "tumne": true, "tumhe": true, "tumhein": true, "tumko": true,
	"abe": true, "oye": true, "saale": true, "pagal": true, "ullu": true, "bewakoof": true, "gadha": true, "gadhe": true,
	"fuddu": true, "chomu": true, "beizzati": true, "andha": true, "andhe": true, "bawasir": true, "kamina": true,
	"kamine": true, "nalayak": true, "maarna": true, "marunga": true, "marungi": true, "dhar": true, "phek": true,
	"chup": true, "bakwas": true, "idiot": true, "stupid": true, "dumb": true, "loser": true, "shut": true,
}

func isImpolite(s string) bool {
	for _, w := range nonWord.Split(strings.ToLower(s), -1) {
		if impolite[w] {
			return true
		}
	}
	return false
}

var nonWord = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// Norm folds text for duplicate checks: lower case, letters and digits only.
func Norm(s string) string {
	return nonWord.ReplaceAllString(strings.ToLower(s), "")
}

func isBlocked(s string) bool {
	for _, w := range nonWord.Split(strings.ToLower(s), -1) {
		if blocked[w] {
			return true
		}
	}
	return false
}

func cleanText(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.Trim(s, `"'`)
}

func printable(s string) bool {
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// CheckItems keeps the items that pass: right shape and length, no
// blocked words, and no repeat of seen (normalised texts, updated as
// items are kept).
func CheckItems(s Spec, items []Item, seen map[string]bool) []Item {
	var out []Item
	for _, it := range items {
		it.Text = cleanText(it.Text)
		n := len([]rune(it.Text))
		key := Norm(it.Text)
		if n < s.MinLen || n > s.MaxLen || key == "" || seen[key] || isBlocked(it.Text) || !printable(it.Text) {
			continue
		}
		if s.Game == "scribble" && strings.ContainsAny(it.Text, "0123456789") {
			continue
		}
		written := s.Options > 0 // questions, not titles or words
		if written && isImpolite(it.Text) {
			continue
		}
		if len(it.Options) != s.Options {
			continue
		}
		ok := true
		opts := map[string]bool{}
		for i, o := range it.Options {
			o = cleanText(o)
			it.Options[i] = o
			k := Norm(o)
			if o == "" || len([]rune(o)) > MaxOption || opts[k] || isBlocked(o) || !printable(o) || isImpolite(o) {
				ok = false
				break
			}
			opts[k] = true
		}
		if !ok {
			continue
		}
		if s.Options == 0 {
			it.Options = nil
		}
		seen[key] = true
		out = append(out, it)
	}
	return out
}

// Querier3 is what the AI jobs need from *sql.DB.
type Querier3 interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// DailyAICalls caps AI requests across the whole server per India day,
// to stay well inside the free tier. Theme packs have their own per-pair
// limit and are not counted against it.
const DailyAICalls = 20

// RecordAICall logs a request for the budget.
func RecordAICall(ctx context.Context, q Querier, kind string, ok bool, note string, now time.Time) {
	if len(note) > 300 {
		note = note[:300]
	}
	_, _ = q.ExecContext(ctx, `INSERT INTO ai_calls (kind, ok, note, created_at) VALUES (?, ?, ?, ?)`, kind, ok, note, now.Unix())
}

func budgetLeft(ctx context.Context, q Querier, now time.Time) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM ai_calls WHERE kind != 'pack' AND created_at >= ?`,
		credits.DayStart(now).Unix()).Scan(&n)
	return DailyAICalls - n, err
}

// RefillAt is how few unseen items a pair may have before a refill.
const RefillAt = 50

// RefillBatch is how many items one refill asks for.
const RefillBatch = 50

func strings1(ctx context.Context, q Querier3, query string, args ...any) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// lowestUnseen is the fewest Classic items of a spec any pair of
// friends has not played yet (all items when there are no pairs).
func lowestUnseen(ctx context.Context, q Querier3, s Spec) (int, error) {
	var total, seenMax int
	if err := q.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM prompts WHERE game = ? AND pack_id IS NULL AND COALESCE(group_tag, '') = ?`,
		s.Game, s.Group).Scan(&total); err != nil {
		return 0, err
	}
	if err := q.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(n), 0) FROM (
			SELECT COUNT(*) AS n FROM prompt_seen ps JOIN prompts p ON p.id = ps.prompt_id
			WHERE p.game = ? AND p.pack_id IS NULL AND COALESCE(p.group_tag, '') = ?
			GROUP BY ps.user_a, ps.user_b)`, s.Game, s.Group).Scan(&seenMax); err != nil {
		return 0, err
	}
	return total - seenMax, nil
}

// Refill tops up every spec that some pair is close to running out of.
// It reports how many items it saved.
func Refill(ctx context.Context, q Querier3, gen ai.Generator, now time.Time) (int, error) {
	saved := 0
	for _, s := range Specs {
		left, err := lowestUnseen(ctx, q, s)
		if err != nil {
			return saved, err
		}
		if left >= RefillAt {
			continue
		}
		n, err := RefillSpec(ctx, q, gen, s, now)
		saved += n
		if errors.Is(err, ErrBudget) {
			return saved, nil
		}
		if err != nil {
			return saved, fmt.Errorf("refill %s %s: %w", s.Game, s.Group, err)
		}
	}
	return saved, nil
}

// ErrBudget means today's AI budget is used up.
var ErrBudget = errors.New("daily AI budget used up")

// RefillSpec asks for one batch of a spec and saves the items that pass.
// A failed request is retried once.
func RefillSpec(ctx context.Context, q Querier3, gen ai.Generator, s Spec, now time.Time) (int, error) {
	existing, err := strings1(ctx, q, `SELECT text FROM prompts WHERE game = ? AND COALESCE(group_tag, '') = ?`, s.Game, s.Group)
	if err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	for _, t := range existing {
		seen[Norm(t)] = true
	}
	// A sample of saved items helps the AI avoid repeats without a huge prompt.
	avoid := existing
	if len(avoid) > 120 {
		avoid = avoid[len(avoid)-120:]
	}
	var items []Item
	for try := 0; try < 2; try++ {
		left, err := budgetLeft(ctx, q, now)
		if err != nil {
			return 0, err
		}
		if left <= 0 {
			return 0, ErrBudget
		}
		items, err = AskItems(ctx, gen, s, RefillBatch, "", avoid)
		RecordAICall(ctx, q, "refill", err == nil, errNote(err, s.Game+" "+s.Group), now)
		if err == nil {
			break
		}
		if try == 1 {
			return 0, err
		}
	}
	good := CheckItems(s, items, seen)
	for _, it := range good {
		if err := insertPrompt(ctx, q, s, it, "ai", 0, now); err != nil {
			return 0, err
		}
	}
	return len(good), nil
}

func errNote(err error, note string) string {
	if err != nil {
		return note + ": " + err.Error()
	}
	return note
}

func insertPrompt(ctx context.Context, q Querier, s Spec, it Item, source string, packID int64, now time.Time) error {
	var opts, group, pack any
	if s.Options > 0 {
		b, _ := json.Marshal(it.Options)
		opts = string(b)
	}
	if s.Group != "" && packID == 0 {
		group = s.Group
	}
	if packID != 0 {
		pack = packID
	}
	_, err := q.ExecContext(ctx, `
		INSERT INTO prompts (game, text, options, group_tag, source, pack_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		s.Game, it.Text, opts, group, source, pack, now.Unix())
	return err
}

// ---- theme packs ----

// PackSize is how many items a theme pack asks for.
const PackSize = 30

// PackMin is the fewest items a usable pack keeps, after checks and
// after friends remove items in the preview.
const PackMin = 10

// ErrThinPack means the AI returned too few good items for a pack.
var ErrThinPack = errors.New("too few good items for a pack")

// CookPack fills a pack with AI items on its theme and moves it to
// preview, or to failed after one retry.
func CookPack(ctx context.Context, q Querier3, gen ai.Generator, packID int64, now func() time.Time) error {
	var game, theme string
	if err := q.QueryRowContext(ctx, `SELECT game, theme FROM packs WHERE id = ? AND status = 'cooking'`, packID).Scan(&game, &theme); err != nil {
		return err
	}
	s, ok := SpecFor(game, "*")
	if !ok {
		return markPack(ctx, q, packID, "failed", now())
	}
	var lastErr error
	for try := 0; try < 2; try++ {
		items, err := AskItems(ctx, gen, s, PackSize, theme, nil)
		RecordAICall(ctx, q, "pack", err == nil, errNote(err, fmt.Sprintf("pack %d", packID)), now())
		if err != nil {
			lastErr = err
			continue
		}
		good := CheckItems(s, items, map[string]bool{})
		if len(good) < PackMin {
			lastErr = ErrThinPack
			continue
		}
		for _, it := range good {
			if err := insertPrompt(ctx, q, s, it, "pack", packID, now()); err != nil {
				return err
			}
		}
		return markPack(ctx, q, packID, "preview", now())
	}
	_ = markPack(ctx, q, packID, "failed", now())
	return lastErr
}

func markPack(ctx context.Context, q Querier, packID int64, status string, now time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE packs SET status = ?, ready_at = ? WHERE id = ?`, status, now.Unix(), packID)
	return err
}

// ---- weekly dost lines ----

// LineMoments are the moments whose lines show in the Dost feed, and so
// get fresh AI lines each week.
var LineMoments = []string{
	KindCaughtLie, KindFooledYou, KindExpired, KindCouponOwed, KindCouponDone, KindDareRequest, KindDareSkipped,
	KindRightAnswer, KindWrongAnswer, KindH2HLoss, KindTie, KindRejected, KindDrawingFail, KindNudge,
	KindStreak, KindStreakEnd,
}

// MaxLine is the longest dost line.
const MaxLine = 60

// LinesPerMoment is how many new lines each moment gets per week.
const LinesPerMoment = 5

// LinesEvery is how often fresh lines are written.
const LinesEvery = 7 * 24 * time.Hour

var blank = regexp.MustCompile(`\{(\w+)\}`)

// LinesDue reports whether a week has passed since the last good run.
func LinesDue(ctx context.Context, q Querier, now time.Time) (bool, error) {
	var last sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT MAX(created_at) FROM ai_calls WHERE kind = 'lines' AND ok = 1`).Scan(&last)
	return !last.Valid || now.Sub(time.Unix(last.Int64, 0)) >= LinesEvery, err
}

// FreshLines asks the AI for new lines for every feed moment, using the
// live lines as style examples, and saves the ones that pass. Blanks are
// allowed only if that moment's current lines already use them.
func FreshLines(ctx context.Context, q Querier3, gen ai.Generator, now time.Time) (int, error) {
	if left, err := budgetLeft(ctx, q, now); err != nil {
		return 0, err
	} else if left <= 0 {
		return 0, ErrBudget
	}
	type example struct {
		lines  []string
		blanks map[string]bool
		seen   map[string]bool
	}
	ex := map[string]*example{}
	var b strings.Builder
	b.WriteString("You write short dost lines for Dost, a playful game app for two office friends in India. ")
	b.WriteString("A dost line is what a warm, cheeky best friend would say at a game moment: desi Hinglish in Roman script, playful, kind, office-safe, ")
	fmt.Fprintf(&b, "at most %d characters. Bollywood dialogue twists are welcome. ", MaxLine)
	fmt.Fprintf(&b, "Write %d new lines for each moment below, in the same style as its current lines but not copies. ", LinesPerMoment)
	b.WriteString("Only use a {blank} if that moment's current lines use it.\n" + houseRules + "\n\nMoments and their current lines:\n")
	for _, m := range LineMoments {
		lines, err := strings1(ctx, q, `SELECT text FROM voice_lines WHERE moment = ? AND status = 'live' ORDER BY laughs - mehs DESC LIMIT 8`, m)
		if err != nil {
			return 0, err
		}
		e := &example{lines: lines, blanks: map[string]bool{}, seen: map[string]bool{}}
		for _, l := range lines {
			e.seen[Norm(l)] = true
			for _, bl := range blank.FindAllStringSubmatch(l, -1) {
				e.blanks[bl[1]] = true
			}
		}
		ex[m] = e
		fmt.Fprintf(&b, "- %s: %s\n", m, strings.Join(lines, " | "))
	}
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{"lines": map[string]any{"type": "array", "items": map[string]any{
			"type":       "object",
			"properties": map[string]any{"moment": map[string]any{"type": "string"}, "text": map[string]any{"type": "string"}},
			"required":   []string{"moment", "text"},
		}}},
		"required": []string{"lines"},
	}
	raw, err := gen.Generate(ctx, b.String(), schema)
	RecordAICall(ctx, q, "lines", err == nil, errNote(err, "weekly lines"), now)
	if err != nil {
		return 0, err
	}
	var out struct {
		Lines []struct {
			Moment string `json:"moment"`
			Text   string `json:"text"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return 0, fmt.Errorf("%w: %v", ai.ErrAI, err)
	}
	saved := map[string]int{}
	total := 0
	for _, l := range out.Lines {
		e := ex[l.Moment]
		text := cleanText(l.Text)
		if e == nil || saved[l.Moment] >= LinesPerMoment || text == "" || len([]rune(text)) > MaxLine ||
			e.seen[Norm(text)] || isBlocked(text) || isImpolite(text) || !printable(text) || strings.ContainsAny(text, "\n\t") {
			continue
		}
		ok := true
		for _, bl := range blank.FindAllStringSubmatch(text, -1) {
			if !e.blanks[bl[1]] {
				ok = false
			}
		}
		if !ok || strings.Count(text, "{") != strings.Count(text, "}") {
			continue
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO voice_lines (moment, text, source, created_at) VALUES (?, ?, 'ai', ?)`,
			l.Moment, text, now.Unix()); err != nil {
			return total, err
		}
		e.seen[Norm(text)] = true
		saved[l.Moment]++
		total++
	}
	return total, nil
}
