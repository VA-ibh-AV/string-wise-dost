import { useState } from 'react'
import { api } from '../api.js'
import { errorLine } from '../voice.js'
import { feedback } from '../kit/index.js'

export const REACTIONS = ['😂', '🔥', '😤', '👏', '😭', '🤝']
const QUICK = ['GG dost', 'Ek aur?', 'Badla lunga!', 'Kya chaal thi!']
const MAX_REPLY = 80

// GameTalk: emoji reactions and short replies under a finished game.
export default function GameTalk({ ch }) {
  const [reactions, setReactions] = useState(ch.reactions || [])
  const [replies, setReplies] = useState(ch.replies || [])
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const mine = reactions.find((r) => r.mine)?.emoji
  const myReplies = replies.filter((r) => r.mine).length

  async function run(fn) {
    setBusy(true)
    setError('')
    try {
      const out = await fn()
      setReactions(out.reactions)
      setReplies(out.replies)
      return true
    } catch (err) {
      setError(errorLine(err))
      feedback('error')
      return false
    } finally {
      setBusy(false)
    }
  }

  async function send(t) {
    const clean = t.trim()
    if (!clean) return
    if (await run(() => api.reply(ch.id, clean))) {
      setText('')
      feedback('tap')
    }
  }

  return (
    <section className="game-talk" aria-label="Reactions and replies">
      <div className="react-row" role="group" aria-label="React">
        {REACTIONS.map((e) => (
          <button
            key={e}
            type="button"
            className={`react-btn${mine === e ? ' selected' : ''}`}
            aria-pressed={mine === e}
            aria-label={`React ${e}`}
            disabled={busy}
            onClick={() => (feedback('tap'), run(() => api.reactGame(ch.id, e)))}
          >
            {e}
          </button>
        ))}
      </div>
      {reactions.length > 0 && (
        <div className="react-chips">
          {reactions.map((r) => (
            <span key={r.user_id} className="react-chip">
              {r.emoji} {r.mine ? 'You' : r.name}
            </span>
          ))}
        </div>
      )}

      {replies.length > 0 && (
        <ul className="reply-list">
          {replies.map((r) => (
            <li key={r.id} className={`reply${r.mine ? ' mine' : ''}`}>
              <span className="reply-who">{r.mine ? 'You' : `${r.avatar || ''} ${r.name}`}</span>
              <span className="reply-text">{r.text}</span>
              {r.mine && (
                <button type="button" className="reply-del" aria-label="Remove reply" disabled={busy} onClick={() => run(() => api.deleteReply(ch.id, r.id))}>
                  ✕
                </button>
              )}
            </li>
          ))}
        </ul>
      )}

      {myReplies < 5 && (
        <>
          <div className="quick-replies">
            {QUICK.map((q) => (
              <button key={q} type="button" className="chip-btn" disabled={busy} onClick={() => send(q)}>
                {q}
              </button>
            ))}
          </div>
          <form
            className="reply-form"
            onSubmit={(e) => {
              e.preventDefault()
              send(text)
            }}
          >
            <input
              className="input"
              value={text}
              maxLength={MAX_REPLY}
              placeholder="Kuch kehna hai?"
              aria-label="Write a reply"
              onChange={(e) => setText(e.target.value)}
            />
            <button type="submit" className="pill-btn pill-ink" disabled={busy || !text.trim()}>
              Send
            </button>
          </form>
        </>
      )}
      {error && <p className="form-error">{error}</p>}
    </section>
  )
}
