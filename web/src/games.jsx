// The games: slug (matches the Go api.Games list), name, colour
// and icon. One colour per game, so each card is easy to spot.

const icon = {
  width: 26,
  height: 26,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 2,
  strokeLinecap: 'round',
  strokeLinejoin: 'round',
  'aria-hidden': true,
}

export const GAMES = [
  {
    slug: 'two_truths',
    verb: 'Spot the lie',
    playable: true,
    // How-to-play cards: your move, friend's turn, winning.
    guide: [
      'Type three facts about you and mark one as the lie.',
      'Your dost taps the fact they think is the lie.',
      '+3 for a right guess, or +3 for fooling them.',
    ],
    name: 'Two Truths and a Lie',
    color: 'var(--game-two-truths)',
    kind: 'guess',
    Icon: () => (
      <svg {...icon}>
        <rect x="4" y="3" width="16" height="18" rx="3" />
        <path d="M8 7h8M8 12h8M8 17h5" />
      </svg>
    ),
  },
  {
    slug: 'scribble',
    verb: 'Guess the drawing',
    playable: true,
    // How-to-play cards: your move, friend's turn, winning.
    guide: [
      'Pick a word, then draw it on the canvas.',
      'Your dost sees the drawing and 4 words to choose from.',
      '+2 each when your dost guesses right.',
    ],
    name: 'Scribble',
    color: 'var(--game-scribble)',
    kind: 'guess',
    Icon: () => (
      <svg {...icon}>
        <path d="M4 20l4-1 11-11-3-3L5 16z" />
        <path d="M14 6l3 3" />
      </svg>
    ),
  },
  {
    slug: 'emoji_guess',
    verb: 'Guess the title',
    playable: true,
    // How-to-play cards: your move, friend's turn, winning.
    guide: [
      'Turn a movie or song title into emojis.',
      'Your dost picks from 4 titles.',
      '+2 each when your dost guesses right.',
    ],
    name: 'Emoji Guess',
    color: 'var(--game-emoji)',
    kind: 'guess',
    Icon: () => (
      <svg {...icon}>
        <circle cx="12" cy="12" r="9" />
        <path d="M8.5 14.5a4 4 0 0 0 7 0" />
        <path d="M9 9.5h.01M15 9.5h.01" strokeWidth="3" />
      </svg>
    ),
  },
  {
    slug: 'would_you_rather',
    verb: 'Guess their pick',
    playable: true,
    // How-to-play cards: your move, friend's turn, winning.
    guide: [
      'Pick a question and secretly tap your choice.',
      'Your dost guesses which one you picked.',
      '+3 to your dost for a right guess.',
    ],
    name: 'Would You Rather',
    color: 'var(--game-wyr)',
    kind: 'guess',
    Icon: () => (
      <svg {...icon}>
        <path d="M7 4v16M17 4v16" />
        <path d="M3 8l4-4 4 4M13 16l4 4 4-4" />
      </svg>
    ),
  },
  {
    slug: 'know_me',
    verb: 'Guess their answer',
    playable: true,
    // How-to-play cards: your move, friend's turn, winning.
    guide: [
      'Pick a question about you and mark your real answer out of 4.',
      'Your dost guesses your answer.',
      '+3 to your dost for a right guess.',
    ],
    name: 'How Well Do You Know Me',
    color: 'var(--game-know-me)',
    kind: 'guess',
    Icon: () => (
      <svg {...icon}>
        <circle cx="12" cy="8" r="4" />
        <path d="M4 21c1-4 4.5-6 8-6s7 2 8 6" />
      </svg>
    ),
  },
  {
    slug: 'rps',
    verb: 'Make your pick',
    playable: true,
    // How-to-play cards: your move, friend's turn, winning.
    guide: [
      'Lock in rock, paper or scissors. It stays hidden.',
      'Your dost picks, then both are revealed.',
      '+3 to the winner, +1 each on a tie.',
    ],
    name: 'Rock Paper Scissors',
    color: 'var(--game-rps)',
    kind: 'versus',
    Icon: () => (
      <svg {...icon}>
        <circle cx="6" cy="18" r="3" />
        <circle cx="18" cy="18" r="3" />
        <path d="M8 16 18 4M16 16 6 4" />
      </svg>
    ),
  },
  {
    slug: 'tic_tac_toe',
    verb: 'Your move',
    playable: true,
    // How-to-play cards: your move, friend's turn, winning.
    guide: [
      'Place your X.',
      'The board travels to your dost for an O.',
      'Three in a row wins +3. A draw gives +1 each.',
    ],
    name: 'Tic-tac-toe',
    color: 'var(--game-ttt)',
    kind: 'versus',
    Icon: () => (
      <svg {...icon}>
        <path d="M9 3v18M15 3v18M3 9h18M3 15h18" />
      </svg>
    ),
  },
  {
    slug: 'connect_four',
    verb: 'Drop a disc',
    playable: true,
    guide: [
      'Drop your disc into a column. It falls to the lowest free spot.',
      'The board travels to your dost for their disc.',
      'Four in a row wins +3: across, down or slanted. A full board gives +1 each.',
    ],
    name: 'Connect Four',
    color: 'var(--game-c4)',
    kind: 'versus',
    Icon: () => (
      <svg {...icon}>
        <rect x="3" y="4" width="18" height="16" rx="3" />
        <circle cx="8" cy="9" r="1.6" />
        <circle cx="12" cy="9" r="1.6" />
        <circle cx="16" cy="9" r="1.6" />
        <circle cx="8" cy="15" r="1.6" />
        <circle cx="12" cy="15" r="1.6" />
        <circle cx="16" cy="15" r="1.6" />
      </svg>
    ),
  },
  {
    slug: 'bulls_cows',
    verb: 'Crack the number',
    playable: true,
    guide: [
      'Pick a secret number of 4 different digits.',
      'Your dost guesses. Bulls: right digit, right place. Cows: right digit, wrong place.',
      'Cracked in 7 guesses or fewer: +3 to your dost. Otherwise +3 to you.',
    ],
    name: 'Bulls and Cows',
    color: 'var(--game-bulls)',
    kind: 'guess',
    Icon: () => (
      <svg {...icon}>
        <circle cx="12" cy="12" r="8" />
        <circle cx="12" cy="12" r="4" />
        <circle cx="12" cy="12" r="0.8" />
      </svg>
    ),
  },
  {
    slug: 'word_chain',
    verb: 'Add a word',
    playable: true,
    guide: [
      'Start with any English word.',
      'Your dost adds a word that starts with your last letter. Longer words score more.',
      'After 10 words each, the higher score wins +3. Give up and your dost wins.',
    ],
    name: 'Word Chain',
    color: 'var(--game-words)',
    kind: 'versus',
    Icon: () => (
      <svg {...icon}>
        <path d="M10 14a4 4 0 0 1 0-5.6l2.4-2.4a4 4 0 0 1 5.6 5.6L16.6 13" />
        <path d="M14 10a4 4 0 0 1 0 5.6l-2.4 2.4a4 4 0 0 1-5.6-5.6L7.4 11" />
      </svg>
    ),
  },
  {
    slug: 'trivia',
    verb: 'Answer 5 questions',
    playable: true,
    guide: [
      'Answer 5 quick questions: Bollywood, cricket, India and more.',
      'Your dost answers the same 5.',
      'Higher score wins +3. Same score gives +1 each.',
    ],
    name: 'Trivia Duel',
    color: 'var(--game-trivia)',
    kind: 'versus',
    Icon: () => (
      <svg {...icon}>
        <path d="M9 18h6M10 21h4" />
        <path d="M12 3a6 6 0 0 0-3.5 10.9c.6.5 1 1.2 1 2.1h5c0-.9.4-1.6 1-2.1A6 6 0 0 0 12 3z" />
      </svg>
    ),
  },
  {
    slug: 'dialogue',
    verb: 'Finish the line',
    playable: true,
    guide: [
      'Fill in the missing word in 5 famous movie dialogues.',
      'Your dost fills in the same 5.',
      'Higher score wins +3. Same score gives +1 each.',
    ],
    name: 'Dialogue Duel',
    color: 'var(--game-dialogue)',
    kind: 'versus',
    Icon: () => (
      <svg {...icon}>
        <path d="M4 8h16v11H4z" />
        <path d="M4 8l3-4h3l-3 4M10 8l3-4h3l-3 4M16 8l3-4" />
      </svg>
    ),
  },
]

export const gameBySlug = Object.fromEntries(GAMES.map((g) => [g.slug, g]))

// isPlayable: games built so far. The rest show "Soon".
export const isPlayable = (g) => !!g?.playable
