# Dost

Dost (dost.string-wise.com) is a small, fun web app where two friends play quick turn-based mini games during work breaks, earn credits, and spend them on real-world rewards from each other.

The full plan is in `docs/plan.md`. Read it before starting a new step. This file is the short version and the rules.

## Working rules

- Write all code, comments, commit messages, docs and logs in **English only**. Hinglish is allowed ONLY in user-facing app text (the "dost voice" lines, tutorial captions, button copy that the plan specifies).
- Keep it small. This is a fun side project, not a platform. Prefer the simplest thing that works.
- Build one step of the build plan at a time, end to end, and stop for review after each step.
- Ask before adding a new dependency, a new service, or anything that changes the stack below.

## Stack

| Part | Choice |
| --- | --- |
| Backend | Go, plain REST API with JSON |
| Database | SQLite (one file) |
| Frontend | React + Vite, mobile-first CSS |
| Animations | Framer Motion; Lottie files for the tutorial and how-to-play guides |
| Drawings (Scribble) | HTML canvas, saved as compressed WebP files on disk (aim under 200 KB) |
| AI | Free Gemini API (Flash-Lite model) behind one Go package; OpenAI as fallback |
| Notifications | Web Push from Go with webpush-go, Android first |
| Background jobs | Goroutines with tickers inside the Go service |
| Hosting | Vaibhav's own server, rootless Docker Compose (`docker-compose.yml`): the app container plus its own nginx container on host port 8085; the Cloudflare tunnel route points the subdomain at `localhost:8085` |

## Architecture decisions

- **One service.** A single Go binary serves the API, serves the built React files, and runs all background jobs. No extra services or queues. It ships as one Docker image, with an nginx container in front (Vaibhav's choice, Dec 12 2026).
- **Packages inside the service:** `api`, `games`, `credits`, `rewards`, `content`, `ai`, `notifier`, `jobs`.
- **Turn-based only.** No WebSockets. The inbox polls every 5 to 10 seconds while the app is open; push notifications cover the rest.
- **Games never wait for AI.** AI fills the database ahead of time (refill job, weekly dost lines, theme packs). Games only read from the database.
- **Hidden answers stay on the server** until a game is finished.
- **Provider-neutral wrappers:** the `ai` and `notifier` packages each expose one small interface so providers can be swapped by config.
- **Secrets** (AI key, VAPID keys) come from environment variables, never from the repo.

## Product rules (quick reference)

- 2 players per game. Twelve games: Two Truths and a Lie, Scribble, Emoji Guess, Would You Rather, How Well Do You Know Me, Rock Paper Scissors, Tic-tac-toe, Connect Four, Bulls and Cows, Word Chain, Trivia Duel, Dialogue Duel.
- Login: name + 4-digit PIN (bcrypt), 30-day session cookie, lock after 5 wrong PINs. Sign-up only through an invite link; the first player is created by hand.
- Unanswered challenges expire after 24 hours.
- Credits: earning table in the plan. Rewards per pair of friends: built-in Cookie (10) and Dare (writer sets the cost; skipping costs half), plus custom rewards that both friends must approve. No cost limits.
- Theme packs: 2 per pair per day, 30 items each, both friends approve.
- Dost voice lines live in the `voice_lines` table, picked at random per moment; AI adds new ones weekly and they go live automatically after checks. Laugh/meh reactions retire weak lines.
- Content is India-focused: English, Hindi and Bollywood.

## Proposed flows (confirm with Vaibhav before building)

- **Friend already on Dost:** Home → Play with a dost → pick friend → pick game → pick deck (if needed) → make move → send → Inbox (Waiting).
- **Friend not on Dost yet:** Pick friend → Invite a new dost → pick game and make the move → share link (WhatsApp) → friend signs up → short tutorial → auto-friends → lands directly in the waiting challenge. The 24-hour timer starts when the friend joins. Suggested invite link lifetime: 7 days, one use.

## Design

UI mockups (mobile first, plus a wide layout): https://claude.ai/artifact/5QtPGEWaaiUkYNLAJ9aY5z

Look used in the mockups:

- Background `#F7F5FF`, text `#1C1640`, secondary text `#5B5680`
- Primary violet `#5B3FE0` (pressed/shadow `#3F27B0`), light violet `#DCD3FF`
- Marigold `#FFE3A3`, coral tint `#FFD1D3`, mint `#C9F0DD`, sky `#D6ECFF`, peach `#FFE0C2`, lime `#E8F5B8`
- Headings: Baloo 2 (700/800). Body: Inter (400/500/600)
- Rounded cards (16 to 20 px radius), buttons at least 44 px tall, bottom tab bar on mobile (Home, Inbox, Rewards), side menu on wide screens

## Build plan

Follow the 13 steps in `docs/plan.md` (Build plan section), starting with step 1: Foundation.