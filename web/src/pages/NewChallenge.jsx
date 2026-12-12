import { useEffect, useState } from 'react'
import { Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { motion } from 'motion/react'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { gameBySlug, isPlayable } from '../games.jsx'
import { useData } from '../data.jsx'
import { Avatar, Button, GuideSheet, Shake, feedback, flyCoins } from '../kit/index.js'
import { FlowHeader } from '../components/Layout.jsx'
import { ArrowIcon } from '../components/Icons.jsx'

const MAX = 120
const WARN_AT = 110

// Make a challenge: Two Truths and a Lie, as in the mockup.
export default function NewChallenge() {
  const { game: slug } = useParams()
  const game = gameBySlug[slug]
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const { refresh } = useData()
  const friendId = Number(params.get('friend')) || 0
  const invite = params.get('invite') === '1'

  const [friend, setFriend] = useState(null)
  const [facts, setFacts] = useState(['', '', ''])
  const [lie, setLie] = useState(null)
  const [guide, setGuide] = useState(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [shake, setShake] = useState(0)
  const [sent, setSent] = useState(null) // invite result: { invite_url }

  useEffect(() => {
    if (!friendId) return
    api.friends().then((r) => setFriend(r.friends.find((f) => f.id === friendId) || null))
  }, [friendId])

  if (!isPlayable(game) || (!friendId && !invite)) return <Navigate to="/play" replace />

  const ready = facts.every((f) => f.trim()) && lie !== null
  const setFact = (i, v) => setFacts((fs) => fs.map((f, j) => (j === i ? v.slice(0, MAX) : f)))

  async function send(e) {
    if (!ready) {
      setError(errorLine({ code: 'bad_move' }))
      setShake((s) => s + 1)
      feedback('error')
      return
    }
    setBusy(true)
    setError('')
    const btn = e.currentTarget
    try {
      const res = await api.createChallenge({
        game: game.slug,
        ...(invite ? { invite: true } : { friend_id: friendId }),
        payload: { statements: facts.map((f) => f.trim()) },
        answer: lie,
      })
      flyCoins(btn, 4)
      refresh()
      if (invite) setSent(res)
      else navigate('/inbox?tab=waiting', { replace: true })
    } catch (err) {
      setError(errorLine(err))
      feedback('error')
    } finally {
      setBusy(false)
    }
  }

  if (sent) return <InviteShare url={sent.invite_url} game={game} />

  const toName = invite ? 'a new dost' : friend?.name || '…'

  return (
    <main className="page">
      <FlowHeader
        title={game.name}
        onBack={() => navigate(-1)}
        onInfo={() => setGuide(game)}
        infoLabel={`How to play ${game.name}`}
      />

      <div className="to-pill">
        {friend ? <Avatar person={friend} size="sm" /> : <span className="avatar avatar-sm dost-badge">+</span>}
        <span className="grow">
          To <strong>{toName}</strong>
        </span>
        <button type="button" className="chip-btn" onClick={() => navigate(`/play?game=${game.slug}`)}>
          Change
        </button>
      </div>

      <div>
        <h1 className="h-flow">Write 3 facts about you</h1>
        <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
          Two true, one lie. Tap the one that's the lie.
        </p>
      </div>

      <Shake trigger={shake}>
        <fieldset className="stack" style={{ border: 0, margin: 0, padding: 0 }}>
          <legend className="sr-only">Your three facts</legend>
          {facts.map((text, i) => {
            const n = [...text].length
            const near = n >= 100
            const over = n >= WARN_AT
            return (
              <motion.div key={i} className={`fact-card${lie === i ? ' is-lie' : ''}`} layout>
                <div className="fact-head">
                  <label htmlFor={`fact-${i}`} className="fact-label">
                    Fact {i + 1}
                  </label>
                  {near && <span className={`fact-count${over ? ' over' : ''}`}>{`${n} / ${MAX}`}</span>}
                </div>
                <textarea
                  id={`fact-${i}`}
                  className="fact-text"
                  rows={2}
                  maxLength={MAX}
                  value={text}
                  placeholder={PLACEHOLDERS[i]}
                  aria-describedby={over ? `fact-${i}-warn` : undefined}
                  onChange={(e) => setFact(i, e.target.value)}
                />
                {over && (
                  <div id={`fact-${i}-warn`} className="fact-warn">
                    {lines.tooLong}
                  </div>
                )}
                <label className="lie-radio">
                  <input type="radio" name="lie" checked={lie === i} onChange={() => setLie(i)} /> This one is the lie
                </label>
              </motion.div>
            )
          })}
        </fieldset>
      </Shake>

      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}

      <div className="sticky-cta">
        <Button block onClick={send} disabled={busy} aria-disabled={!ready}>
          {busy ? 'Sending…' : invite ? 'Make invite link' : `Send to ${friend?.name || 'dost'}`}
          {!busy && <ArrowIcon />}
        </Button>
      </div>

      <GuideSheet game={guide} onClose={() => setGuide(null)} />
    </main>
  )
}

const PLACEHOLDERS = ['I once ate 14 golgappe in one go.', 'I have met Sachin Tendulkar at an airport.', 'I can name every Mumbai local station.']

// InviteShare: after an invite challenge is made, share its link.
function InviteShare({ url, game }) {
  const navigate = useNavigate()
  const [copied, setCopied] = useState(false)
  const text = `Chal, ek game ho jaaye! I sent you ${game.name} on Dost:`

  async function share() {
    if (navigator.share) {
      try {
        await navigator.share({ title: 'Dost', text, url })
        return
      } catch {
        // Share sheet closed; fall through to WhatsApp.
      }
    }
    window.open(`https://wa.me/?text=${encodeURIComponent(`${text} ${url}`)}`, '_blank', 'noopener')
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(url)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }

  return (
    <main className="page">
      <FlowHeader title={game.name} close onBack={() => navigate('/inbox?tab=waiting', { replace: true })} />
      <div>
        <h1 className="h-flow">Your move is ready!</h1>
        <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
          Send this link to your dost. When they join, the challenge waits for them, and their 24 hours start then.
        </p>
      </div>
      <div className="share-box">
        <span className="share-link">{url}</span>
        <div className="row">
          <button type="button" className="pill-btn pill-ink" onClick={copy}>
            {copied ? 'Copied!' : 'Copy link'}
          </button>
          <span className="small" style={{ color: 'var(--text-3)' }}>
            One use · works for 7 days
          </span>
        </div>
      </div>
      <div className="sticky-cta">
        <Button block onClick={share}>
          Share on WhatsApp
        </Button>
        <button type="button" className="btn btn-link btn-block" onClick={() => navigate('/inbox?tab=waiting', { replace: true })}>
          Done
        </button>
      </div>
    </main>
  )
}
