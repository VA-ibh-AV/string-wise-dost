import { useState } from 'react'
import { motion } from 'motion/react'
import Avatar, { DostBadge } from './Avatar.jsx'
import { buzz } from './feedback.js'
import { api } from '../api.js'

// FeedItem: one dost line in the Home feed. Caption above, line below,
// inside a bubble next to whoever said it.
export function FeedItem({ moment }) {
  return (
    <div className="speech feed-item">
      {moment.said_by ? <Avatar person={moment.said_by} size="sm" /> : <DostBadge size="sm" />}
      <div className="bubble bubble-feed">
        {moment.caption && <div className="bubble-caption">{moment.caption}</div>}
        <div className="bubble-line">{moment.line}</div>
      </div>
    </div>
  )
}

// DostLine: the big speech bubble on the result screen, with the Haha
// and Meh reactions that let players retire weak lines.
export function DostLine({ moment }) {
  const [reacted, setReacted] = useState(moment.my_reaction || null)

  async function react(kind) {
    if (reacted) return
    buzz('tap')
    setReacted(kind)
    try {
      await api.react(moment.id, kind)
    } catch {
      // Already counted or offline: keep the choice on screen.
    }
  }

  return (
    <section className="speech" aria-label="Dost line">
      {moment.said_by ? <Avatar person={moment.said_by} size="sm" /> : <DostBadge size="sm" />}
      <div className="speech-col">
        <motion.p
          className="bubble bubble-big"
          initial={{ opacity: 0, scale: 0.85 }}
          animate={{ opacity: 1, scale: 1 }}
          style={{ originX: 0, originY: 1 }}
          transition={{ type: 'spring', stiffness: 420, damping: 20, delay: 0.2 }}
        >
          {moment.line}
        </motion.p>
        <div className="reactions">
          {[
            ['laugh', 'Haha'],
            ['meh', 'Meh'],
          ].map(([kind, label]) => (
            <motion.button
              key={kind}
              type="button"
              className={`reaction${reacted === kind ? ' selected' : ''}`}
              aria-label={kind === 'laugh' ? 'Laugh' : 'Meh'}
              aria-pressed={reacted === kind}
              disabled={!!reacted && reacted !== kind}
              onClick={() => react(kind)}
              whileTap={{ scale: 0.9 }}
            >
              {label}
            </motion.button>
          ))}
        </div>
      </div>
    </section>
  )
}
