import { initials, tintFor } from '../format.js'

// Avatar: the player's emoji, or their initials when they have none, in
// a pastel circle whose colour comes from the name (as in the mockups).
// size: xs (24) | sm (36) | md (44) | lg (72). person: { name, avatar }.
export default function Avatar({ person, size = 'sm', label }) {
  const name = person?.name || ''
  const emoji = person?.avatar || ''
  const [bg, fg] = tintFor(name)
  return (
    <span
      className={`avatar avatar-${size}${emoji ? ' is-emoji' : ''}`}
      style={{ background: bg, color: fg }}
      role={label ? 'img' : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
    >
      {emoji || initials(name)}
    </span>
  )
}

// DostBadge stands in for Dost itself when a line is not said by a player.
export function DostBadge({ size = 'sm' }) {
  return (
    <span className={`avatar avatar-${size} dost-badge`} aria-hidden="true">
      d
    </span>
  )
}
