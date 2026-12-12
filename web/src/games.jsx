// The seven games: slug (matches the Go api.Games list), name, colour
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
      '+10 for a right guess, or +10 for fooling them. Sending and answering earn +2 too.',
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
      '+5 each when your dost guesses right.',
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
      '+5 each when your dost guesses right.',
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
      '+10 to your dost for a right guess.',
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
      '+10 to your dost for a right guess.',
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
      '+10 to the winner, +3 each on a tie.',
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
      'Three in a row wins +10. A draw gives +3 each.',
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
]

export const gameBySlug = Object.fromEntries(GAMES.map((g) => [g.slug, g]))

// isPlayable: games built so far. The rest show "Soon".
export const isPlayable = (g) => !!g?.playable
