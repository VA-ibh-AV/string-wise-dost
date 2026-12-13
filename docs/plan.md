# Dost: mini games for friends

Dec 12, 2026 · @vaibhav

## The idea

Dost is a small site where two friends play quick, turn-based mini games during work breaks. They earn credits and spend them on real treats and dares from each other.

- **Where:** dost.string-wise.com, a subdomain of string-wise.com.
- **Who:** 2 players per game, friends only.
- **When:** a 3–5 minute refresh when you're tired or bored at work.
- **Device:** built for phones first. It works on a laptop too, and there's no app to install.
- **Goal:** pure fun. No ads, no growth targets.

## How it works

Every game is a challenge you send, like passing a note. You make your move, it waits in your friend's inbox, and they answer when they have a free minute.

&#91;embedded content: challenge flow · you, the server, your friend\]

You never need to be online at the same time. While the app is open, the inbox checks for new challenges every few seconds.

## Games

Every game is turn-based and option-based. One player makes a challenge, and the other answers by tapping an option. There are twelve games in two groups: guessing games, where you try to read your friend, and head-to-head games, where you try to beat them.

### Guessing games

**Two Truths and a Lie**

1. You write 3 statements about yourself and mark which one is the lie.
2. Your friend sees the 3 statements as buttons and taps the one they think is the lie.
3. If they guess right, they earn credits. If they guess wrong, you earn credits for fooling them.

**Scribble**

1. You get 3 random words and pick one.
2. You draw it on the screen and send it. Only the finished drawing is sent, with no replay.
3. Your friend sees the drawing and 4 word options: 1 right, 3 wrong.
4. If they pick the right word, you both earn credits: you for drawing well, them for guessing.

**Emoji Guess**

1. You pick a movie or song from the list and describe it using only emojis.
2. Your friend sees the emojis and 4 titles: 1 right, 3 picked by the server.
3. If they pick the right title, you both earn credits.

**Would You Rather**

1. You pick a question with two choices, like "mountains or beach?", and secretly tap your answer.
2. Your friend guesses which one you picked.
3. A right guess earns them credits.

**How Well Do You Know Me**

1. You pick a question about yourself from the list, like "What do I order at a cafe?", or write your own with 4 options, and mark your real answer.
2. Your friend guesses your answer.
3. A right guess earns them credits.

### Head-to-head games

**Rock Paper Scissors**

1. You lock in rock, paper or scissors. Your pick stays hidden.
2. Your friend makes their pick.
3. Both picks are revealed. The winner earns credits, and a tie gives both a few.

**Tic-tac-toe**

1. You start a game and place your first X.
2. The board goes back and forth between your inboxes, one move per turn.
3. The server checks every move and spots a win or a draw. The winner earns credits, and a draw gives both a few.

**Connect Four**

1. You drop your first red disc into one of 7 columns. It falls to the lowest free spot.
2. The board goes back and forth, one disc per turn.
3. Four in a row (across, down or slanted) wins. A full board is a draw.

**Word Chain**

1. You start with any English word.
2. Your friend adds a word that starts with your word's last letter, and so on. A word scores one point per letter. The server checks each word against a built-in English word list (SCOWL), and a word can't be used twice.
3. After 20 words (10 each), the higher score wins. A player who gives up loses.

**Trivia Duel and Dialogue Duel**

1. You answer 5 quick questions: trivia about Bollywood, cricket, India and general knowledge, or famous movie dialogues with one word missing.
2. Your friend answers the same 5. The right answers stay on the server until they finish.
3. The higher score wins; the same score is a tie.

### Bulls and Cows (a guessing game with many turns)

1. You pick a secret number of 4 different digits.
2. Your friend guesses. Each guess shows bulls (right digit, right place) and cows (right digit, wrong place). They keep guessing without waiting for you, up to 10 guesses.
3. Cracked in 7 guesses or fewer: your friend earns the credits. Otherwise you do.

Tic-tac-toe, Connect Four, Word Chain and Bulls and Cows have many turns, so one match can stretch over a few breaks. Starter lists of words, titles and questions ship with the code. AI keeps them topped up and makes theme packs, as the next section explains.

## AI content

AI keeps the word, title and question lists topped up in the background, writes fresh dost lines, and makes theme packs on request. Games never wait for AI: they always pick from what's already saved in the database.

### Where content lives

All game content sits in one database table, prompts. Each item has its game, its text, a group tag (like Bollywood movie) and a difficulty, plus where it came from: built in, AI refill or a theme pack. The starter lists ship as JSON files and are loaded into this table when the server starts. All content is India-focused: English and Hindi words, Bollywood movies and songs, and questions about Indian life.

### Refill job

A background job inside the Go server works like a shopkeeper restocking shelves at night.

1. Every hour it checks, for every game and group, whether any pair of friends is close to running out of items they haven't seen (fewer than 50).
2. If so, it asks the AI for a batch of 50 new items, replied as JSON.
3. The server checks the batch: right format, sensible length, no repeats of saved items, nothing from a blocked-words list.
4. Good items are saved, and bad ones are dropped.

A prompt\_seen table records which items each pair has already played, so friends don't get the same word twice.

### Theme packs

1. A friend taps New theme pack, picks a game and types a theme of up to 150 characters, for example "90s cricket".
2. The app shows a "cooking your pack" animation. Behind it, the job asks the AI for 30 items on that theme and checks them like a refill batch. Nobody has to stay on the screen while it runs.
3. Both friends see a preview and can remove items they don't like. Creating the pack counts as the creator's approval, and the friend taps Approve or Reject.
4. Once approved, the pack appears as a deck when starting that game, for example Classic or 90s cricket.

In a theme pack, the wrong options come from the same pack, so they stay on theme. That's why each pack has 30 items. Packs belong to the pair of friends, like custom rewards.

### Fresh dost lines

The dost voice lines live in the database too, so they can grow over time without a new release.

1. Every moment (a loss, a dare, a nudge) has a pool of lines. When it happens, the server picks one at random, skipping lines this pair saw recently.
2. Once a week, the refill job asks the AI for 5 new lines per moment. The request includes the current lines as examples, so new ones match the style: desi Hinglish in the polite "aap" form, playful, office-safe, under 60 characters. Lines with tu, tum or crude words are rejected.
3. New AI lines go live automatically once they pass the same checks as any batch: office-safe, right length, no repeats, nothing from the blocked-words list.
4. Every shared line gets two quick reactions on its speech bubble: a laugh and a meh. Lines that collect many mehs retire on their own, so the players themselves weed out weak ones.

Lines can carry blanks like {friend}, {game} or {reward}, filled in when shown, for example "{sender} ki drawing samajhna mushkil tha!". That keeps lines personal without calling the AI each time.

For festivals and special days, like Diwali, Holi, Monday mornings or cricket match days, the job can also write a small set of seasonal lines that show only on those days.

### Guard rails

- Every AI request asks for office-safe content, and replies go through the same checks as any batch.
- The AI key stays on the server, never in the browser.
- Each pair can make 2 packs a day, which keeps costs small.
- If the AI fails, the job retries once, then marks the pack as failed: "Couldn't make this pack. Try another theme."
- The AI sits behind one small Go package with a single generate function, so switching between Gemini, OpenAI or another provider is a config change.

### Head-to-head stats and weekly recap

Every finished game saves a result row for each player (won, lost, tie or played). The "You vs {friend}" page shows the all-time score, this week's score, win rate, each player's best game (3 or more games played), the current and longest streak, and the last 8 games. Results link to it.

Every Sunday at 7 pm IST a job posts the week's recap to the pair's feed (who won the week, games played, credits earned, rewards redeemed) and sends each player an alert. A week with no games after another quiet week gets nothing.

On a result, both players can react with one emoji and send short replies, with quick replies such as "GG dost". The other player gets one alert at most every 10 minutes.

## Credits and rewards

Credits work like arcade tokens. You earn them by playing and spend them on rewards: real-world IOUs from your friend.

### Earning

Credits come mostly from winning. Every reward and dare costs at least 20 credits (the Cookie too), so a reward takes about 6 wins. The amounts were lowered on 2026-12-13, with a fresh start for all balances.

| Event | Credits |
| --- | --- |
| Send or answer a challenge | 0 |
| Guess right in a guessing game | +3 |
| Fool your friend in Two Truths and a Lie | +3 |
| Friend guesses your drawing or emojis | +2 each |
| Win a head-to-head game (Rock Paper Scissors, Tic-tac-toe, Connect Four, Word Chain, Trivia or Dialogue Duel) | +3 |
| Crack a Bulls and Cows number in 7 guesses or fewer (or stump your friend) | +3 |
| Tie or draw in a head-to-head game | +1 each |
| First game of the day | +1 |
| Every 7th day of a streak | +5 each |

### Rewards

Every pair of friends has its own reward list. It starts with two built-in rewards, and the two of you can add your own.

| Reward | Cost | Comes from |
| --- | --- | --- |
| Cookie | 20 credits | Built in |
| Request a dare | Set by whoever writes the dare | Built in |
| Get up | 40 credits | Example of a reward you add |

### Adding your own reward

1. Either friend adds a reward with a name and a cost, for example "Get up" for 40 credits.
2. Adding it counts as your approval. Your friend gets a request and taps Approve or Reject.
3. Once both have approved, the reward appears in your shared list and either of you can redeem it.
4. Changing a reward's cost or removing it works the same way: one asks, the other approves.

### Redeeming a reward

1. You redeem a reward. The credits leave your balance and your friend gets a coupon, for example "You owe Vaibhav a cookie".
2. The coupon sits in your friend's "I owe" list until they tap Done.
3. Either friend can write a dare and choose how many credits it costs. The other can skip it by paying half that cost, so nobody gets stuck with an awkward dare at work.

Every credit change is saved in a ledger, like a bank passbook. A balance can never go below 0.

## Look and feel

The app should feel like a game, not a work tool: bright, bouncy and easy to read on a phone. Everything follows one theme, dost: the app talks to you the way a friend would, in desi Hinglish, full of the banter friends throw at each other.

- **Big, round buttons,** at least 48 px tall and placed where a thumb reaches.
- **One colour per game,** so each game card is easy to spot.
- **Friendly words:** lines in the dost voice (below) instead of plain system messages.
- **Small celebrations:** confetti on a win, coins flying into your balance, a gentle shake on a wrong answer.
- **Emoji avatars,** picked at sign-up and shown next to every challenge.
- **Light and dark mode,** following the phone's setting.
- **Sound off by default** for the office, with a toggle. The phone gives a light vibration instead.
- **Friendly empty screens,** like "No challenges yet. Send one!", instead of a blank page.
- **Calm mode:** if the phone's "reduce motion" setting is on, animations become simple fades.

**The dost voice**

Starting lines, all in the polite "aap" form (never tu or tum, nothing crude). The full list is in docs/dost-lines.md. It keeps growing with AI-written lines, as the AI content section explains.

| Moment | Line | Seen by |
| --- | --- | --- |
| Home greeting | "Hello dost, bored? Chaliye, ek game ho jaaye!" | You only |
| First-time welcome | "Hello dost, bored? Chaliye, boredom ka ilaaj karte hain." | You only |
| Your turn | "Aapki baari, dost!" | You only |
| Waiting for your friend | "Dost abhi soch rahe hain..." | You only |
| Friend slow to answer (nudge) | "Jawab dijiye jaldi, intezaar ho raha hai!" | Both |
| Challenge left unanswered too long | "Naraz hoon main." | Both |
| Typing past the character limit | "Thoda zyada ho gaya, dost?" | You only |
| Locking in a Rock Paper Scissors pick | "Chaal chal di, ab dekhte hain!" | Both |
| Right answer | "Wah dost, kya baat hai!" | Both |
| Wrong answer | "Arre, so close! Bas thoda sa reh gaya." | Both |
| You fooled your friend | "Kya chaal chali, dost!" | Both |
| Your friend fooled you | "Dost dost na raha..." | Both |
| Your friend caught your lie | "Kaali zubaan hai aapki!" | Both |
| Friend couldn't guess your drawing | "Drawing achhi thi, bas samajh nahi aayi." | Both |
| Head-to-head win | "Jeet aapki, dost! Party kab hai?" | Both |
| Head-to-head loss | "Rematch toh banta hai!" | Both |
| Lost 3 in a row | "Teen baar haar? Ek chai break le lijiye!" | Both |
| Your daily streak ends | "Laga di nazar!" | Both |
| Tie or draw | "Barabar ki takkar!" | Both |
| Dare request received | "Aaj aapki himmat dekhte hain!" | Both |
| Dare skipped | "Dare skip kar diya? Koi nahi, agli baar!" | Both |
| Reward or pack rejected | "Itna bhi nahi kar sakte mere liye?" | Both |
| Coupon owed | "Udhaar baaki hai, dost: Vaibhav ki cookie!" | Both |
| Coupon done | "Hisaab barabar!" | Both |
| Not enough credits | "Credits kam pad gaye, dost. Thoda khel lijiye, phir maangiye." | You only |
| Too many games in one day | "Bas kijiye, warna boss dekh lenge!" | Both |
| Empty inbox | "Inbox khaali hai. Dost ko ek game bhejiye!" | You only |
| Wrong PIN | "Arre, PIN bhool gaye kya?" | You only |
| Theme pack being made | "Masala daal rahe hain, tab tak ek chai pee lijiye." | You only |
| Something broke | "Arre, kuch gadbad ho gayi. Ek baar phir try kijiye?" | You only |

When a moment happens to one player, both friends see its line: on the result screen and in a small dost feed on the home screen, the latest moments between the two of you. Lines in a player's own voice, like a loss, being upset or a dare coming in, show as a speech bubble from that player's avatar. The rest come from Dost itself. Lines about only your own screen, like login, loading, typing or errors, stay on your phone.

## Invites and tutorials

A new player arrives through an invite link and sees a short animated tutorial before their first game.

### Invite flow

1. You tap Invite and share the link on WhatsApp. The link carries a one-time invite code.
2. Your friend opens it and sees "Vaibhav invited you to Dost".
3. They pick a name, a 4-digit PIN and an emoji avatar.
4. You're added to each other's friend list automatically.
5. The tutorial plays, then they land on the home screen.

### First-time tutorial

Five short screens, each with one animation and one line of text. A Skip button is always visible, and the tutorial can be replayed from the profile.

1. **Welcome:** the Dost logo bounces in. "Hello dost, bored? Chaliye, boredom ka ilaaj karte hain."
2. **Challenges:** a paper note flies from one phone to another. "Aap apni chaal chaliye, dost free hokar jawab denge."
3. **Games:** all the game cards fan out like a hand of cards. "{n} games hain, jo mann kare kheliye."
4. **Credits:** coins drop into a jar. "Kheliye, jeetiye, credits kamaiye."
5. **Rewards:** a coupon flips over to show "Udhaar baaki: Vaibhav ki cookie". "Credits dijiye, dost se cookie aur dare lijiye. Apne rewards bhi bana sakte hain."

The tutorial plays once per player, remembered by a tutorial\_done flag on the user. Animations use Framer Motion, and the tutorial pictures can be Lottie animation files.

### Walkthrough

After the tutorial, a spotlight walks the player through the real screens, one part at a time, with a short tip and Next, Back and Skip. Each walkthrough shows once per player:

1. **Your turn** (first game where it is their turn, after that game's guide): who sent it and the 24 hours, where to make the move, the "i" button, and Lock it in. An invited friend sees this on the challenge they were invited with.
2. **Result** (first finished game): credits earned, the dost line with Haha and Meh, reactions and replies, the score page, and the rematch button.
3. **Home**: your turn, Play with a dost, the games, streak, Dost feed, credits, Rewards, Inbox and Profile (alerts and avatar).

Parts that are not on screen (no streak yet, or hidden on this layout) are skipped. Profile has "Replay walkthrough" for the Home one.

### How-to-play guides

Every game has an "i" button in the top corner of its screens: when you pick the game, make a move or answer. Tapping it opens a short guide for that game.

- Each guide is 3 swipeable cards: how you make your move, how your friend answers, and what you can win. Each card has a short looping animation and one line of text.
- The guide also opens by itself the first time you play each game. After that it only opens when you tap "i".
- In the middle of a game, the guide slides up from the bottom as a sheet, so your half-made move stays where you left it.
- The animations look like GIFs but are Lottie files or small WebM videos. Those are much lighter than real GIFs and stay sharp on any screen.

**What each guide shows**

| Game | Your move | Friend's turn | Winning |
| --- | --- | --- | --- |
| Two Truths and a Lie | Three facts typed, one marked as the lie | Friend taps the fact they think is the lie | Coins for a right guess, or for fooling them |
| Scribble | A word picked, then drawn on the canvas | The drawing with 4 words to choose from | Coins for both on a right guess |
| Emoji Guess | A title turned into emojis | 4 titles to choose from | Coins for both on a right guess |
| Would You Rather | Your secret pick between two choices | Friend guesses your pick | Coins for a right guess |
| How Well Do You Know Me | Your real answer out of 4 | Friend guesses your answer | Coins for a right guess |
| Rock Paper Scissors | A hidden pick locked in | Friend picks, then both are revealed | Coins to the winner, a few each on a tie |
| Tic-tac-toe | Your X placed | The board travels to your friend for an O | Three in a row wins |
| Connect Four | Your first disc dropped | The board travels to your friend for their disc | Four in a row wins +3. A full board gives +1 each. |
| Bulls and Cows | A secret 4-digit number | Friend guesses; bulls and cows show how close | Cracked in 7 guesses or fewer: +3 to your friend. Otherwise +3 to you. |
| Word Chain | Your first word | Friend adds a word starting with your last letter | After 10 words each, the higher score wins +3. Give up and your friend wins. |
| Trivia Duel | 5 questions answered | Friend answers the same 5 | Higher score wins +3. Same score gives +1 each. |
| Dialogue Duel | 5 dialogues finished | Friend finishes the same 5 | Higher score wins +3. Same score gives +1 each. |

## Notifications (Android first)

Dost sends alerts through Web Push, which Chrome on Android supports straight from the website: no app store, no Firebase account, no extra service. iPhone support comes later.

### How it works

1. Two small files make Dost installable: a manifest (name, icon, colours) and a service worker, a small script that runs in the background and shows alerts. Chrome then offers to install Dost with its own icon, and alerts show Dost's name instead of Chrome's.
2. Dost asks for permission after a tap, at a good moment: right after the first challenge is sent, a card asks "Want to know when your dost replies?" with an Allow button.
3. Chrome hands back a subscription, an address for that phone, which the server saves in push\_subscriptions. One player can have several, for example phone and laptop.
4. The Go server sends alerts with the webpush-go library, signed with a key pair generated once (VAPID keys) and kept in an environment variable. A subscription that stops working is deleted on the next failed send.
5. Tapping an alert opens the exact challenge it's about.

### What gets an alert

| Moment | Alert |
| --- | --- |
| Your turn | Who sent which game, with a dost line |
| Result of a challenge you sent | Win or lose, with the dost line |
| Nudge | The nudge line, from your friend |
| Dare request | The dare, from your friend |
| Reward or pack to approve | What was proposed |
| Coupon redeemed | What you owe now |

### Android extras

- **Big picture:** a Scribble alert shows the drawing itself.
- **Two buttons:** Chrome allows up to two buttons per alert, like Open and Later. Would You Rather has exactly two choices, so it can be answered right from the alert.
- **One alert per game:** each alert is tagged with its game, so a new move replaces the old alert instead of piling up.
- **Status bar icon:** a small white Dost icon, plus the colourful one inside the alert.

### Settings and limits

- Profile has a toggle for each alert type, plus quiet hours (hidden for now: alerts come anytime).
- Each player gets at most 10 alerts an hour. Extra ones wait and arrive as one summary.
- No push while the app is open: a player who made a request in the last 30 seconds already sees turns and results on screen. Their alert waits 45 seconds and goes out only if the app has not refreshed in that time (they left before seeing it).
- Alert text stays plain, with no "You won!" or "Play now" wording. Chrome on Android marks a site as "Possible spam" when its alerts look like ads or come in bursts that nobody taps.
- If alerts are blocked, the Inbox tab still shows a count of games waiting.

### Common Android problems

Some phone brands, like Xiaomi, Oppo and Vivo, put Chrome to sleep to save battery, which delays alerts. If Chrome's own notifications are off in Android settings, no website can show alerts either. A short help screen shows how to fix both.

## Login

Players log in with a name and a 4-digit PIN. There's no email and no password.

- Each name is unique on the site.
- The PIN is stored hashed (bcrypt), never as plain text.
- After login, a session cookie keeps you signed in for 30 days, so you don't type the PIN every break.
- After 5 wrong PINs the name is locked for a few minutes. A 4-digit PIN has only 10,000 possibilities, so this stops guessing.
- Signing up needs an invite link from an existing player, so a stranger who finds the URL can't join. The very first player is created by hand on the server.

The PIN exists because with a name alone, anyone could type your name and spend your credits.

## Tech stack

A Go API, a React app and one SQLite file on your own server are enough. Dost runs as ONE Go service: a single binary that serves the API, serves the built React files, and runs the background jobs as goroutines. Inside, the code is split into packages (api, games, credits, rewards, content, ai, notifier, jobs), so it stays tidy without extra services. Nginx and Cloudflare sit in front, and SQLite and the drawings live on the same machine. That's all. Turn-based play needs no live connection.

| Part | Choice | Why |
| --- | --- | --- |
| Frontend | React + Vite, mobile-first CSS | Familiar stack, fast to build |
| Animations | Framer Motion, plus Lottie files for the tutorial | Smooth, friendly motion with little code |
| Drawing | HTML canvas, saved as a compressed WebP image | Only the finished drawing is needed |
| Backend | Go, plain REST API with JSON | Familiar stack, ships as one small binary |
| Database | SQLite | A single file, plenty for a group of friends |
| Drawing storage | Image files on disk, path saved in the database | Simple; aim for under 200 KB per drawing |
| Game content | Starter lists as JSON files, loaded into the database at startup | Works on day one, before any AI runs |
| AI | A small, fast model through the free Gemini API (Flash-Lite), with OpenAI as a fallback, behind one Go package | Refills lists and makes theme packs in the background |
| Background jobs | Goroutines with a ticker inside the Go server | No extra queue or service to run |
| New moves | Inbox checks the server every 5–10 seconds while the app is open | Like checking the letterbox; no WebSockets needed |
| Notifications | Web Push from the Go server with webpush-go, Android first | No app store or extra service; iPhone later |
| Hosting | Your own server: the Go app listens on a port behind nginx, and a route in the Cloudflare dashboard (through the Cloudflare agent already running) points the subdomain at it | Uses what's already set up; Cloudflare handles HTTPS |
| Backups | `deploy/backup.sh` runs every day at 03:30 IST from cron (`deploy/install-backup-cron.sh`): an online SQLite copy, integrity-checked and packed with the drawings into `data/backups/`, keeping 14 daily and 8 Sunday copies | No downtime; restore steps are in the script's header |

## Data model

Fourteen tables cover the whole plan.

| Table | What it holds | Main columns |
| --- | --- | --- |
| users | Players | id, name, pin\_hash, avatar, credits, tutorial\_done, guides\_seen, notify\_settings (JSON), created\_at |
| sessions | Who is logged in | token, user\_id, expires\_at |
| invites | One-time invite links | code, from\_user, used\_by, expires\_at |
| friendships | Which two players are friends | user\_a, user\_b, created\_at |
| challenges | One game between two friends | id, game, from\_user, to\_user, turn\_user, pack\_id, payload (JSON), answer, response, status, created\_at, finished\_at |
| rewards | Rewards a pair of friends can redeem | id, user\_a, user\_b, name, cost, created\_by, status, created\_at |
| coupons | Redeemed rewards still owed | id, reward\_id, from\_user, to\_user, cost, note (the dare text), status, created\_at |
| credit\_ledger | Every credit change, like a passbook | id, user\_id, amount (+ or −), reason, challenge\_id, coupon\_id, created\_at |
| prompts | Every word, title and question a game can use | id, game, text, options (JSON, for question games), group\_tag, difficulty, source, pack\_id, created\_at |
| packs | Theme packs a pair of friends made | id, user\_a, user\_b, game, theme, created\_by, status, created\_at |
| prompt\_seen | Items a pair has already played | user\_a, user\_b, prompt\_id, seen\_at |
| moments | Dost lines both friends see, for the result screen and the dost feed | id, user\_a, user\_b, challenge\_id, kind, line\_id, said\_by, created\_at |
| voice\_lines | Every dost line, built in or AI-written | id, moment, text, source, season, status (live, retired), laughs, mehs, created\_at |
| push\_subscriptions | Where to send each player's alerts, one row per phone or browser | id, user\_id, endpoint, p256dh, auth, user\_agent, created\_at |

Built-in rewards (cookie and dare) have no pair set, so every pair of friends sees them.

**Statuses**

- A challenge goes from waiting to finished, or to expired if nobody answers within 24 hours. turn\_user says whose move it is.
- A reward goes from proposed to approved, or to rejected. A removal goes from removal requested to removed.
- A new cost is saved as a new proposed reward, which replaces the old one once approved.
- A coupon goes from owed to done, or to skipped for a dare.
- A theme pack goes from generating to proposed, then to approved or rejected. If the AI fails twice, it goes to failed.

**What goes in a challenge**

| Game | Payload | Hidden answer |
| --- | --- | --- |
| Two Truths and a Lie | The 3 statements | Which one is the lie |
| Scribble | Drawing file path, 4 word options | The real word |
| Emoji Guess | The emojis, 4 title options | The real title |
| Would You Rather | The question and its 2 choices | Your choice |
| How Well Do You Know Me | The question and its 4 options | Your real answer |
| Rock Paper Scissors | Nothing extra | Your hidden pick |
| Tic-tac-toe | The 9-square board | None; the server checks each move |
| Connect Four | The 7×6 board and the last disc | None; the server checks each move |
| Bulls and Cows | The guesses with their bulls and cows | The secret number |
| Word Chain | The words so far, scores and the next letter | None; the server checks each word |
| Trivia and Dialogue Duel | 5 questions with options in shown order | The right option of each, plus the sender's picks |

The answer never reaches the friend's phone until the game is finished, so nobody can peek with the browser's developer tools.

## API

A small REST API. Every call except the invite check, signup and login needs the session cookie.

| Method | Path | What it does |
| --- | --- | --- |
| POST | /api/invites | Create an invite link |
| GET | /api/invites/{code} | Check an invite and show who sent it |
| POST | /api/signup | Create a player (name, PIN, avatar, invite code) |
| POST | /api/login | Check the name and PIN, set the session cookie |
| POST | /api/logout | End the session |
| GET | /api/me | My name, avatar, credit balance, tutorial status and guides seen |
| POST | /api/me/seen | Mark the tutorial, or one game's guide, as seen |
| GET | /api/friends | My friends |
| GET | /api/prompts?game=&pack= | Choices for a game from a deck (Classic or a theme pack) that this pair hasn't seen |
| POST | /api/drawings | Upload a Scribble image |
| POST | /api/challenges | Send a challenge (game, friend, deck, payload, answer) |
| GET | /api/inbox | Games where it's my turn, plus results of ones I sent |
| GET | /api/challenges/{id} | One challenge, with the answer hidden until it's finished |
| POST | /api/challenges/{id}/respond | Answer a one-step game; the server checks it and adds credits |
| POST | /api/challenges/{id}/move | Make a move: {cell} for Tic-tac-toe and Connect Four, {move: {word} or {give_up}} for Word Chain, {move: {guess}} for Bulls and Cows |
| POST | /api/challenges/{id}/react | React to a finished game with one emoji (the same emoji again removes it) |
| POST | /api/challenges/{id}/replies | Reply to a finished game (up to 80 characters, 5 per player) |
| DELETE | /api/challenges/{id}/replies/{rid} | Delete my own reply |
| GET | /api/friends/{id}/stats | Head-to-head score, win rate, best games, streaks and recent games |
| GET | /api/credits/history | My ledger |
| GET | /api/friends/{id}/packs | Our theme packs, including ones being made or waiting for approval |
| POST | /api/friends/{id}/packs | Ask the AI for a new theme pack (game, theme) |
| GET | /api/packs/{id} | Preview a pack's items |
| DELETE | /api/packs/{id}/items/{itemId} | Remove an item from a pack before approving |
| POST | /api/packs/{id}/approve | Approve a pack |
| POST | /api/packs/{id}/reject | Reject a pack |
| GET | /api/friends/{id}/rewards | Our reward list, including ones waiting for approval |
| POST | /api/friends/{id}/rewards | Propose a new reward (name, cost) |
| POST | /api/rewards/{id}/change | Propose a new cost |
| POST | /api/rewards/{id}/remove | Ask to remove a reward |
| POST | /api/rewards/{id}/approve | Approve a new reward, cost change or removal |
| POST | /api/rewards/{id}/reject | Reject it |
| POST | /api/coupons | Redeem a reward |
| GET | /api/coupons | Coupons I owe and coupons owed to me |
| POST | /api/coupons/{id}/done | Mark a coupon as done |
| POST | /api/coupons/{id}/skip | Skip a dare (costs credits) |
| GET | /api/friends/{id}/feed | The latest dost lines between us |
| POST | /api/moments/{id}/react | Laugh or meh on a dost line |
| POST | /api/push/subscribe | Save this phone's subscription for alerts |
| DELETE | /api/push/subscribe | Stop alerts on this phone |
| PUT | /api/me/notifications | Alert toggles and quiet hours |

For Scribble and Emoji Guess, the server picks the 3 wrong options when the challenge is created, so the sender can't choose easy ones.

## Screens

A bottom tab bar (Home, Inbox, Rewards) and big, thumb-friendly buttons keep it easy to use one-handed.

| Screen | What's on it |
| --- | --- |
| Invite welcome | "Vaibhav invited you", then name, PIN and avatar |
| Tutorial | 5 animated screens with a Skip button |
| Login | Name and PIN |
| Home | Credit balance, Play button, inbox count, coupons you owe, rewards and packs waiting for your approval, the dost feed of latest moments |
| Pick a friend | Friends with their avatars, plus an Invite button |
| Pick a game | One colourful card per game, each with an "i" button |
| Pick a deck | Classic, or one of your theme packs, for games that use words, titles or questions |
| Make a challenge | A form per game: 3 text boxes for Two Truths, a drawing canvas for Scribble, an emoji keyboard for Emoji Guess, a question picker for Would You Rather and Know Me, 3 big buttons for Rock Paper Scissors, a board for Tic-tac-toe. An "i" button in the corner. |
| How to play | 3 swipeable cards with looping animations for one game, sliding up from the "i" button |
| Inbox | Your turn, waiting for your friend, finished results |
| Answer or play | The challenge and its option buttons, or the Tic-tac-toe board, with an "i" button |
| Result | Right or wrong, the dost line as a speech bubble with laugh and meh reactions, credits earned with a coin animation, Play again |
| Theme packs | Your packs, New theme pack (game and theme), a "cooking your pack" animation, a preview with remove buttons, Approve or Reject |
| Rewards | Your shared reward list with Redeem buttons, Add a reward, requests to approve |
| Coupons | "I owe" and "Owed to me" lists with Done buttons |
| Profile | Avatar, credit history, replay tutorial, sound and theme toggles, alert toggles and quiet hours |
| Allow alerts | A friendly card after your first challenge, with a short animation and an Allow button |

## Build plan

Build one complete game first, then add the rest piece by piece.

1. **Foundation:** Go API skeleton, SQLite, invite links, signup and login, friends, React shell with the bottom tabs, running on a port behind nginx.
2. **Look and feel kit:** colours, buttons, game cards and the small animations every screen reuses.
3. **Two Truths and a Lie, end to end:** make a challenge, inbox, answer, result.
4. **Credits and rewards:** ledger, earning rules, built-in rewards, coupons.
5. **Custom rewards:** add, approve, reject, change and remove.
6. **Quick games:** Rock Paper Scissors, Would You Rather and How Well Do You Know Me, which reuse the Two Truths flow.
7. **Scribble and Emoji Guess:** drawing canvas, image upload, emoji input, starter lists loaded into the prompts table.
8. **Tic-tac-toe:** the one game with many turns.
9. **Notifications on Android:** manifest and service worker, the Allow alerts card, push\_subscriptions, an alert for each moment, quiet hours.
10. **AI refill job:** the AI package, batch checks, prompt\_seen tracking, weekly fresh dost lines.
11. **Theme packs:** create, cooking animation, preview, approve, decks in the game picker.
12. **Tutorials:** the first-time tutorial and a how-to-play guide for every game, built last so they show the real screens.
13. **Later:** iPhone notifications (needs Dost on the Home Screen), daily streaks.

## Decisions

- Credit amounts: start with the earning table above and tune later.
- Content: English, Hindi and Bollywood, India-focused.
- Unanswered challenges expire after 24 hours.
- Dares: either friend writes a dare and sets its credit cost; skipping costs half.
- Custom rewards: no lowest or highest cost.
- How Well Do You Know Me: built-in questions plus your own.
- Theme packs: 2 per pair per day.
- AI provider: start on the free Gemini API with a Flash-Lite model; move to paid Gemini or OpenAI only if the free limits get in the way.
- Services: one Go service (API, web files and background jobs in a single binary), split into packages inside.