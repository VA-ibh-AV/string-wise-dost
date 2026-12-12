import { useCallback, useEffect, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { gameBySlug } from '../games.jsx'
import { timeLeft, plusCredits } from '../format.js'
import { useAuth } from '../App.jsx'
import { useData } from '../data.jsx'
import { Avatar, Button, Confetti, DostLine, EmptyState, GuideSheet, PopIn, Shake, feedback, flyCoins } from '../kit/index.js'
import { FlowHeader } from '../components/Layout.jsx'
import { ClockFace, HappyFace, SadFace } from '../components/Icons.jsx'

// One challenge: the answer screen on your turn, a waiting screen for
// one you sent, and the result once it is over.
export default function Challenge() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [ch, setCh] = useState(null)
  const [error, setError] = useState('')
  const [justPlayed, setJustPlayed] = useState(false)

  const load = useCallback(async () => {
    try {
      setCh(await api.challenge(id))
    } catch (err) {
      setError(errorLine(err))
    }
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  // While waiting on the friend, check for their answer.
  useEffect(() => {
    if (!ch || ch.status !== 'waiting' || ch.your_turn) return
    const t = setInterval(() => document.visibilityState === 'visible' && load(), 8000)
    return () => clearInterval(t)
  }, [ch, load])

  if (error) {
    return (
      <main className="page">
        <FlowHeader title="Challenge" close onBack={() => navigate('/inbox')} />
        <EmptyState line={error} />
      </main>
    )
  }
  if (!ch) return <main className="page" aria-busy="true" />

  if (ch.status === 'waiting' && ch.your_turn) {
    return (
      <Answer
        ch={ch}
        onDone={(res) => {
          setJustPlayed(true)
          setCh(res)
        }}
      />
    )
  }
  if (ch.status === 'waiting') return <Waiting ch={ch} />
  return <Result ch={ch} justPlayed={justPlayed} />
}

// ---- answer (your turn) ----

function Answer({ ch, onDone }) {
  const navigate = useNavigate()
  const { refresh } = useData()
  const game = gameBySlug[ch.game]
  const [pick, setPick] = useState(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [guide, setGuide] = useState(null)

  async function lockIn() {
    setBusy(true)
    setError('')
    try {
      const res = await api.respond(ch.id, pick)
      refresh()
      onDone(res)
    } catch (err) {
      setError(errorLine(err))
      feedback('error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="page">
      <FlowHeader title={game.name} onBack={() => navigate(-1)} onInfo={() => setGuide(game)} infoLabel={`How to play ${game.name}`} />
      <div className="to-pill">
        <Avatar person={ch.from} size="sm" />
        <span className="grow">
          From <strong>{ch.from.name}</strong>
        </span>
        <span className="small muted">{timeLeft(ch.expires_at)}</span>
      </div>
      <div>
        <h1 className="h-flow">Spot the lie</h1>
        <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
          Two are true, one is a lie. Tap the lie.
        </p>
      </div>
      <div className="stack" role="radiogroup" aria-label="Which one is the lie?">
        {ch.payload.statements.map((s, i) => (
          <button
            key={i}
            type="button"
            role="radio"
            aria-checked={pick === i}
            className={`pick-card${pick === i ? ' selected' : ''}`}
            onClick={() => {
              feedback('tap')
              setPick(i)
            }}
          >
            {s}
            {pick === i && <span className="pick-note">Your pick: this is the lie</span>}
          </button>
        ))}
      </div>
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      <div className="sticky-cta">
        <Button block disabled={pick === null || busy} onClick={lockIn}>
          {busy ? 'Checking…' : 'Lock it in'}
        </Button>
      </div>
      <GuideSheet game={guide} onClose={() => setGuide(null)} />
    </main>
  )
}

// ---- waiting (you sent it) ----

function Waiting({ ch }) {
  const navigate = useNavigate()
  const game = gameBySlug[ch.game]
  const [copied, setCopied] = useState(false)
  return (
    <main className="page">
      <FlowHeader title={`${game.name}${ch.to ? ` · ${ch.to.name}` : ''}`} close onBack={() => navigate('/inbox?tab=waiting')} />
      <section className="result-top">
        <div className="face neutral">
          <ClockFace />
        </div>
        <h1 className="h-result">{lines.waiting}</h1>
        <p className="muted" style={{ fontSize: 15 }}>
          {ch.to ? `${ch.to.name} has ${timeLeft(ch.expires_at)}.` : 'Waiting for your dost to join from the invite link.'}
        </p>
      </section>
      <ol className="statements">
        {ch.payload.statements.map((s, i) => (
          <li key={i} className={`statement${ch.answer === i ? ' lie' : ''}`}>
            <span className={`tag ${ch.answer === i ? 'tag-lie' : 'tag-true'}`}>{ch.answer === i ? 'Lie' : 'True'}</span>
            <span>{s}</span>
          </li>
        ))}
      </ol>
      {ch.invite_url && (
        <div className="share-box">
          <span className="share-link">{ch.invite_url}</span>
          <button
            type="button"
            className="pill-btn pill-ink"
            style={{ alignSelf: 'flex-start' }}
            onClick={async () => {
              await navigator.clipboard?.writeText(ch.invite_url)
              setCopied(true)
            }}
          >
            {copied ? 'Copied!' : 'Copy invite link'}
          </button>
        </div>
      )}
      <div className="result-actions">
        <button type="button" className="btn btn-link btn-block" onClick={() => navigate('/inbox?tab=waiting')}>
          Back to inbox
        </button>
      </div>
    </main>
  )
}

// ---- result ----

function Result({ ch, justPlayed }) {
  const navigate = useNavigate()
  const { me } = useAuth()
  const game = gameBySlug[ch.game]
  const friend = ch.friend
  const iSent = ch.mine
  const expired = ch.status === 'expired'
  const won = ch.won === true
  const tilesRef = useRef(null)
  const [confetti, setConfetti] = useState(0)
  const [shake, setShake] = useState(0)

  // Celebrate once, right after answering.
  useEffect(() => {
    if (!justPlayed) return
    if (won) {
      setConfetti(1)
      feedback('success')
    } else {
      setShake(1)
      feedback('error')
    }
    const t = setTimeout(() => tilesRef.current && flyCoins(tilesRef.current, 6), 500)
    return () => clearTimeout(t)
  }, [justPlayed, won])

  let title, sub
  if (expired) {
    title = 'Time up!'
    sub = iSent ? `${friend?.name} didn't answer in 24 hours.` : `You didn't answer in 24 hours.`
  } else if (iSent) {
    title = won ? `You fooled ${friend.name}!` : `${friend.name} caught your lie`
    sub = won ? `${friend.name} picked a true one.` : `${friend.name} spotted the lie.`
  } else {
    title = won ? 'You caught the lie!' : `${friend.name} fooled you!`
    sub = won ? 'You spotted the lie.' : 'You picked a true one.'
  }
  const face = expired ? 'neutral' : won ? 'won' : 'lost'
  const pickLabel = iSent ? `${friend?.name}'s pick` : 'Your pick'

  return (
    <main className="page">
      <FlowHeader title={`${game.name} · ${friend?.name || ''}`} close onBack={() => navigate('/inbox')} />

      <Shake trigger={shake}>
        <section className="result-top">
          <PopIn className={`face ${face}`}>{expired ? <ClockFace /> : won ? <HappyFace /> : <SadFace />}</PopIn>
          <h1 className="h-result">{title}</h1>
          <p className="muted" style={{ fontSize: 15 }}>
            {sub}
          </p>
        </section>
      </Shake>

      <ol className="statements">
        {ch.payload.statements.map((s, i) => {
          const isLie = ch.answer === i
          const picked = ch.response === i
          return (
            <li key={i} className={`statement${isLie ? ' lie' : ''}${picked ? ' picked' : ''}`}>
              <span className={`tag ${isLie ? 'tag-lie' : 'tag-true'}`}>{isLie ? 'Lie' : 'True'}</span>
              <span>
                {s}
                {picked && <span className="pick-label">{pickLabel}</span>}
              </span>
            </li>
          )
        })}
      </ol>

      {ch.moment && <DostLine moment={ch.moment} />}

      {ch.credits && (
        <section className="credit-tiles" ref={tilesRef}>
          <div className="credit-tile me">
            <div className="who">You</div>
            <div className="amount">{plusCredits(ch.credits.me)}</div>
          </div>
          <div className="credit-tile">
            <div className="who">{friend?.name}</div>
            <div className="amount">{plusCredits(ch.credits.friend)}</div>
          </div>
        </section>
      )}

      <div className="result-actions">
        {friend && friend.id !== me.id && (
          <Button block onClick={() => navigate(`/new/${ch.game}?friend=${friend.id}`)}>
            Badla lo: send one back
          </Button>
        )}
        <button type="button" className="btn btn-link btn-block" onClick={() => navigate('/inbox')}>
          Back to inbox
        </button>
      </div>

      <Confetti fire={confetti} />
    </main>
  )
}
