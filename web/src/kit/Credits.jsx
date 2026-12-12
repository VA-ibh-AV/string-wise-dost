import { useEffect, useRef, useState } from 'react'
import { animate, AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { CoinIcon } from '../components/Icons.jsx'
import { feedback } from './feedback.js'

// CreditPill: the balance in the header. It counts up and pops when the
// value grows. Coins from flyCoins() land on it (class credit-target).
export function CreditPill({ value }) {
  const [shown, setShown] = useState(value)
  const prev = useRef(value)
  const [pop, setPop] = useState(0)

  useEffect(() => {
    const from = prev.current
    prev.current = value
    if (from === value) return
    if (value > from) setPop((p) => p + 1)
    const controls = animate(from, value, {
      duration: 0.8,
      ease: 'easeOut',
      onUpdate: (v) => setShown(Math.round(v)),
    })
    return () => controls.stop()
  }, [value])

  return (
    <motion.span
      key={pop}
      className="credit-pill credit-target"
      aria-label={`${value} credits`}
      initial={pop ? { scale: 1.25 } : false}
      animate={{ scale: 1 }}
      transition={{ type: 'spring', stiffness: 500, damping: 15 }}
    >
      <CoinIcon /> <span aria-hidden="true">{shown}</span>
    </motion.span>
  )
}

// flyCoins sends a few coins from a screen point (or element) into the
// credit pill. Needs <CoinLayer /> mounted once (it is, in Layout).
export function flyCoins(from, count = 6) {
  let x = window.innerWidth / 2
  let y = window.innerHeight / 2
  if (from instanceof Element) {
    const r = from.getBoundingClientRect()
    x = r.left + r.width / 2
    y = r.top + r.height / 2
  } else if (from) {
    ;({ x, y } = from)
  }
  window.dispatchEvent(new CustomEvent('dost:coins', { detail: { x, y, count } }))
}

let nextId = 1

export function CoinLayer() {
  const [coins, setCoins] = useState([])
  const reduce = useReducedMotion()

  useEffect(() => {
    function onCoins(e) {
      // The first visible balance on screen (mobile header or wide top row).
      const target = [...document.querySelectorAll('.credit-target')].find((el) => el.getClientRects().length)
      if (!target || reduce) {
        feedback('coin')
        return
      }
      const r = target.getBoundingClientRect()
      const tx = r.left + 16
      const ty = r.top + r.height / 2
      const { x, y, count } = e.detail
      const batch = Array.from({ length: Math.min(count, 12) }, (_, i) => ({
        id: nextId++,
        x: x + (Math.random() - 0.5) * 60,
        y: y + (Math.random() - 0.5) * 40,
        tx,
        ty,
        delay: i * 0.07,
      }))
      setCoins((c) => [...c, ...batch])
    }
    window.addEventListener('dost:coins', onCoins)
    return () => window.removeEventListener('dost:coins', onCoins)
  }, [reduce])

  return (
    <div className="coin-layer" aria-hidden="true">
      <AnimatePresence>
        {coins.map((c) => (
          <motion.span
            key={c.id}
            className="flying-coin"
            initial={{ left: c.x, top: c.y, scale: 0.4, opacity: 0 }}
            animate={{
              left: [c.x, c.x + (c.tx - c.x) * 0.3, c.tx],
              top: [c.y, Math.min(c.y, c.ty) - 80, c.ty],
              scale: [0.4, 1.1, 0.7],
              opacity: [0, 1, 1],
            }}
            transition={{ duration: 0.75, delay: c.delay, ease: 'easeInOut' }}
            onAnimationComplete={() => {
              feedback('coin')
              setCoins((all) => all.filter((o) => o.id !== c.id))
            }}
          />
        ))}
      </AnimatePresence>
    </div>
  )
}
