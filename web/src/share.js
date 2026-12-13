// Invite sharing: the message that tells a new friend what Dost is, and
// links that open WhatsApp or Telegram with it filled in.
import { GAMES } from './games.jsx'

// gameList names every game: "A, B and C".
function gameList() {
  const names = GAMES.map((g) => g.name)
  return `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]}`
}

// inviteMessage describes the platform and ends with a note to turn on
// alerts. With withLink false the link is left out (Telegram adds it
// itself, above the text).
export function inviteMessage({ from, game, url, withLink = true }) {
  const lines = [
    `Hello dost! 👋 ${from} ne aapko Dost par ${game} bheja hai. Chaliye, ek game ho jaaye!`,
    '',
    'Dost is a small games app just for friends:',
    `🎮 ${GAMES.length} quick games: ${gameList()}`,
    '⏳ Play your turn whenever you are free, no need to be online together',
    '🪙 Win games to earn credits',
    '🍪 Spend credits on real rewards: a cookie, a dare, or rewards you make together',
    '🔥 Keep a daily streak going',
    '✨ Make your own theme packs on any topic',
    '',
  ]
  if (withLink) {
    lines.push('Join here (one-time link, works for 7 days):', url, '')
  } else {
    lines.push('Join with the link above (one-time link, works for 7 days).', '')
  }
  lines.push(
    '🔔 After you join, tap "Allow alerts" so you know when it is your turn.',
    'On iPhone, first add Dost to your Home Screen (Share, then Add to Home Screen), then allow alerts.',
  )
  return lines.join('\n')
}

export const whatsappURL = (text) => `https://wa.me/?text=${encodeURIComponent(text)}`

export const telegramURL = (url, text) =>
  `https://t.me/share/url?url=${encodeURIComponent(url)}&text=${encodeURIComponent(text)}`
