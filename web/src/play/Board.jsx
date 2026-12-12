import { motion } from 'motion/react'

// Tic-tac-toe board. cells: 9 of "", "X" or "O". onPick(cell) when a
// free cell is tapped (only while it is your move). line: winning cells.
export default function Board({ cells, onPick, pending, line = [], mark }) {
  return (
    <div className="ttt-board" role="grid" aria-label="Tic-tac-toe board">
      {cells.map((c, i) => {
        const shown = c || (pending === i ? mark : '')
        const free = !c && onPick
        return (
          <button
            key={i}
            type="button"
            role="gridcell"
            className={`ttt-cell${line.includes(i) ? ' win' : ''}${pending === i ? ' pending' : ''}`}
            disabled={!free}
            aria-label={`Cell ${i + 1}: ${shown || 'empty'}`}
            onClick={() => free && onPick(i)}
          >
            {shown === 'X' && <XMark />}
            {shown === 'O' && <OMark />}
          </button>
        )
      })}
    </div>
  )
}

const draw = { initial: { pathLength: 0 }, animate: { pathLength: 1 }, transition: { duration: 0.3 } }

function XMark() {
  return (
    <svg viewBox="0 0 40 40" width="60%" height="60%" aria-hidden="true">
      <motion.path d="M8 8l24 24" stroke="var(--violet)" strokeWidth="6" strokeLinecap="round" fill="none" {...draw} />
      <motion.path d="M32 8L8 32" stroke="var(--violet)" strokeWidth="6" strokeLinecap="round" fill="none" {...draw} transition={{ duration: 0.3, delay: 0.15 }} />
    </svg>
  )
}

function OMark() {
  return (
    <svg viewBox="0 0 40 40" width="60%" height="60%" aria-hidden="true">
      <motion.circle cx="20" cy="20" r="13" stroke="var(--coral-ink)" strokeWidth="6" fill="none" {...draw} />
    </svg>
  )
}
