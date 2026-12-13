// Small display helpers shared by the screens.

// Pastel circle colours from the mockups: [background, text].
const TINTS = [
  ['#DCD3FF', '#3F27B0'], // violet
  ['#FFD1D3', '#8A1F25'], // coral
  ['#C9F0DD', '#11663D'], // mint
  ['#D6ECFF', '#1D4E89'], // sky
  ['#FFE0C2', '#8A4B12'], // peach
  ['#FFE3A3', '#6B4E00'], // marigold
]

// tintFor picks a stable colour for a name.
export function tintFor(name = '') {
  let h = 0
  for (const ch of name.toLowerCase()) h = (h * 31 + ch.codePointAt(0)) >>> 0
  return TINTS[h % TINTS.length]
}

// initials: "Vaibhav Sharma" -> "VS", "rohan" -> "R".
export function initials(name = '') {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  return parts
    .slice(0, 2)
    .map((p) => [...p][0].toUpperCase())
    .join('')
}

// timeLeft: "21 hours left", "45 min left", "1 hour left".
export function timeLeft(expiresAt, now = Date.now() / 1000) {
  if (!expiresAt) return ''
  const s = expiresAt - now
  if (s <= 0) return 'time up'
  const h = Math.floor(s / 3600)
  if (h >= 1) return `${h} ${h === 1 ? 'hour' : 'hours'} left`
  const m = Math.max(1, Math.floor(s / 60))
  return `${m} min left`
}

// ago: "just now", "5 min ago", "3 hours ago", "yesterday", "4 days ago".
export function ago(ts, now = Date.now() / 1000) {
  const s = now - ts
  if (s < 60) return 'just now'
  if (s < 3600) return `${Math.floor(s / 60)} min ago`
  if (s < 86400) {
    const h = Math.floor(s / 3600)
    return `${h} ${h === 1 ? 'hour' : 'hours'} ago`
  }
  const d = Math.floor(s / 86400)
  return d === 1 ? 'yesterday' : `${d} days ago`
}

export function plusCredits(n) {
  return `${n >= 0 ? '+' : ''}${n} credits`
}

// Ledger reasons shown in the credit history.
export const REASONS = {
  send: 'Sent a challenge',
  answer: 'Answered a challenge',
  guess_right: 'Guessed right',
  fooled_friend: 'Fooled your dost',
  first_game: 'First game of the day',
  redeem: 'Redeemed a reward',
  skip_dare: 'Skipped a dare',
  win: 'Won a game',
  tie: 'Tied a game',
  streak: '7-day streak bonus',
}

// rematchURL starts the same game with the same dost (and the same
// theme pack deck, if it used one).
export const rematchURL = (game, friendId, packId) => `/new/${game}?friend=${friendId}${packId ? `&pack=${packId}` : ''}`

// pickAgainURL opens the game picker for the same dost, with the game
// just played (and its deck) offered first.
export const pickAgainURL = (game, friendId, packId) => `/play/game?friend=${friendId}&last=${game}${packId ? `&pack=${packId}` : ''}`
