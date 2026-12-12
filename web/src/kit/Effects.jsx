import { useEffect, useMemo, useState } from 'react'
import { motion, useAnimationControls, useReducedMotion } from 'motion/react'

const CONFETTI_COLORS = ['#5B3FE0', '#FFB800', '#FF6B7A', '#2BB673', '#3DA5FF', '#FF9A3D']

// Confetti: a short burst from the top of the screen. Change `fire` (for
// example a counter) to play it again. Skipped in calm mode.
export function Confetti({ fire, pieces = 60 }) {
  const reduce = useReducedMotion()
  const [active, setActive] = useState(false)

  useEffect(() => {
    if (!fire || reduce) return
    setActive(true)
    const t = setTimeout(() => setActive(false), 2600)
    return () => clearTimeout(t)
  }, [fire, reduce])

  const bits = useMemo(
    () =>
      Array.from({ length: pieces }, (_, i) => ({
        id: i,
        left: Math.random() * 100,
        drift: (Math.random() - 0.5) * 160,
        rotate: (Math.random() - 0.5) * 720,
        delay: Math.random() * 0.3,
        duration: 1.6 + Math.random() * 0.9,
        color: CONFETTI_COLORS[i % CONFETTI_COLORS.length],
        w: 6 + Math.random() * 6,
        round: Math.random() < 0.3,
      })),
    // New pieces for each burst.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [fire, pieces],
  )

  if (!active) return null
  return (
    <div className="confetti-layer" aria-hidden="true">
      {bits.map((b) => (
        <motion.span
          key={`${fire}-${b.id}`}
          className="confetti-bit"
          style={{
            left: `${b.left}%`,
            width: b.w,
            height: b.round ? b.w : b.w * 1.6,
            background: b.color,
            borderRadius: b.round ? '50%' : 2,
          }}
          initial={{ y: -20, x: 0, rotate: 0, opacity: 1 }}
          animate={{ y: '105vh', x: b.drift, rotate: b.rotate, opacity: [1, 1, 0] }}
          transition={{ duration: b.duration, delay: b.delay, ease: [0.2, 0.6, 0.4, 1] }}
        />
      ))}
    </div>
  )
}

// Shake: a gentle side-to-side shake when `trigger` changes (wrong answer).
// In calm mode it fades instead.
export function Shake({ trigger, children, className }) {
  const controls = useAnimationControls()
  const reduce = useReducedMotion()

  useEffect(() => {
    if (!trigger) return
    if (reduce) {
      controls.start({ opacity: [1, 0.5, 1], transition: { duration: 0.4 } })
    } else {
      controls.start({ x: [0, -10, 10, -7, 7, -3, 0], transition: { duration: 0.45 } })
    }
  }, [trigger, reduce, controls])

  return (
    <motion.div animate={controls} className={className}>
      {children}
    </motion.div>
  )
}

// PopIn: content that bounces in when it appears (results, new cards).
export function PopIn({ children, delay = 0, className, as = 'div' }) {
  const M = motion[as]
  return (
    <M
      className={className}
      initial={{ opacity: 0, scale: 0.85, y: 12 }}
      animate={{ opacity: 1, scale: 1, y: 0 }}
      transition={{ type: 'spring', stiffness: 380, damping: 22, delay }}
    >
      {children}
    </M>
  )
}

// Stagger: children slide up one after another (lists, card rows).
export function Stagger({ children, className, as = 'div' }) {
  const M = motion[as]
  return (
    <M
      className={className}
      initial="hidden"
      animate="show"
      variants={{ show: { transition: { staggerChildren: 0.05 } } }}
    >
      {children}
    </M>
  )
}

export const staggerItem = {
  hidden: { opacity: 0, y: 14 },
  show: { opacity: 1, y: 0, transition: { type: 'spring', stiffness: 400, damping: 28 } },
}
