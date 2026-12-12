import { motion } from 'motion/react'
import { buzz } from './feedback.js'

// GameCard: one colourful tile per game.
// size "small": the 104px tile in the Home games row (icon + name).
// size "large": the 110px grid tile (Home wide, Pick a game).
// soon: the game is not playable yet.
export default function GameCard({ game, onPick, size = 'small', soon }) {
  const { Icon } = game
  return (
    <motion.button
      type="button"
      className={`game-card game-card-${size}`}
      style={{ background: game.color }}
      disabled={soon}
      whileTap={soon ? undefined : { scale: 0.96 }}
      onClick={() => {
        buzz('tap')
        onPick?.(game)
      }}
      aria-label={soon ? `${game.name}, coming soon` : game.name}
    >
      <Icon />
      {soon && <span className="soon-badge">Soon</span>}
      <span className="game-card-name">{game.name}</span>
    </motion.button>
  )
}
