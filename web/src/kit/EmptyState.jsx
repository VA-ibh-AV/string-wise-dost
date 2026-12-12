import { motion } from 'motion/react'

// EmptyState: a friendly line instead of a blank screen, with an
// optional action below it.
export default function EmptyState({ line, children }) {
  return (
    <motion.div
      className="empty-state"
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3 }}
    >
      <motion.svg
        width="48"
        height="48"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.6"
        strokeLinecap="round"
        aria-hidden="true"
        animate={{ rotate: [0, -8, 8, 0] }}
        transition={{ duration: 1.6, repeat: Infinity, repeatDelay: 2 }}
      >
        <circle cx="12" cy="12" r="9" />
        <path d="M8.5 14a4 4 0 0 0 7 0" />
        <path d="M9 9.5h.01M15 9.5h.01" strokeWidth="3" />
      </motion.svg>
      <p>{line}</p>
      {children}
    </motion.div>
  )
}
