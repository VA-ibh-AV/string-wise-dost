import ShareInvite from '../components/ShareInvite.jsx'
import GameTalk from '../components/GameTalk.jsx'
import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { gameBySlug } from '../games.jsx'
import { timeLeft, plusCredits, pickAgainURL } from '../format.js'
import { useAuth } from '../App.jsx'
import { useData } from '../data.jsx'
import { Avatar, Button, Confetti, DostLine, EmptyState, GuideSheet, PopIn, Shake, feedback, flyCoins } from '../kit/index.js'
import { FlowHeader } from '../components/Layout.jsx'
import { ClockFace, HappyFace, SadFace } from '../components/Icons.jsx'
import { PLAY } from '../play/index.jsx'
import Board from '../play/Board.jsx'
import AllowAlerts from '../components/AllowAlerts.jsx'
import { useFirstGuide, useSeen } from '../tutorial/seen.js'
import { RESULT_STEPS, Tour, turnSteps, useTour } from '../tutorial/Tour.jsx'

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

  if (ch.status === 'waiting' && ch.your_turn && PLAY[ch.game]?.Turn) {
    return (
      <TurnPlay
        key={ch.payload.moves}
        ch={ch}
        onDone={(res) => {
          setJustPlayed(res.status !== 'waiting')
          setCh(res)
        }}
      />
    )
  }
  if (ch.status === 'waiting' && ch.your_turn && PLAY[ch.game]?.multiTurn) {
    return (
      <TttPlay
        ch={ch}
        onDone={(res) => {
          setJustPlayed(res.status !== 'waiting')
          setCh(res)
        }}
      />
    )
  }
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
  const play = PLAY[ch.game]
  const [pick, setPick] = useState(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [guide, setGuide] = useState(null)
  useFirstGuide(game, setGuide)
  const { seen } = useSeen()
  const [tourOpen, tourDone] = useTour('tour_turn', !guide && seen(game.slug))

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
      <div className="to-pill" data-tour="from">
        <Avatar person={ch.from} size="sm" />
        <span className="grow">
          From <strong>{ch.from.name}</strong>
        </span>
        <span className="small muted">{timeLeft(ch.expires_at)}</span>
      </div>
      <div>
        <h1 className="h-flow">{play.answerTitle(ch.from.name)}</h1>
        {play.answerSub && (
          <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
            {play.answerSub}
          </p>
        )}
      </div>
      <div className="tour-group" data-tour="move">
      {play.question && <p className="question-card h-question">{play.question(ch.payload)}</p>}
      {play.Clue && <play.Clue ch={ch} />}
      {play.AnswerInput ? (
        <play.AnswerInput pick={pick} onPick={setPick} ch={ch} />
      ) : (
        <div className="stack" role="radiogroup" aria-label={play.answerTitle(ch.from.name)}>
          {play.options(ch.payload).map((s, i) => (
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
              {pick === i && <span className="pick-note">{play.pickNote}</span>}
            </button>
          ))}
        </div>
      )}
      </div>
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      <div className="sticky-cta" data-tour="lock">
        <Button block disabled={pick === null || busy} onClick={lockIn}>
          {busy ? 'Checking…' : 'Lock it in'}
        </Button>
      </div>
      <GuideSheet game={guide} onClose={() => setGuide(null)} />
      {tourOpen && <Tour steps={turnSteps(ch.friend?.name || ch.from.name)} onDone={tourDone} />}
    </main>
  )
}

// ---- Tic-tac-toe: your move ----

function TttPlay({ ch, onDone }) {
  const navigate = useNavigate()
  const { refresh } = useData()
  const game = gameBySlug[ch.game]
  const [cell, setCell] = useState(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [guide, setGuide] = useState(null)
  useFirstGuide(game, setGuide)
  const { seen } = useSeen()
  const [tourOpen, tourDone] = useTour('tour_turn', !guide && seen(game.slug))
  const mark = ch.mine ? 'X' : 'O'

  async function lockIn() {
    setBusy(true)
    setError('')
    try {
      const res = await api.move(ch.id, cell)
      feedback('tap')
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
      <div className="to-pill" data-tour="from">
        <Avatar person={ch.friend} size="sm" />
        <span className="grow">
          With <strong>{ch.friend.name}</strong> · you are {mark}
        </span>
        <span className="small muted">{timeLeft(ch.expires_at)}</span>
      </div>
      <div>
        <h1 className="h-flow">{lines.yourTurn}</h1>
        <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
          Move {ch.payload.moves + 1}. Tap a free square.
        </p>
      </div>
      <div className="tour-group" data-tour="move">
        <Board cells={ch.payload.cells} onPick={setCell} pending={cell} mark={mark} />
      </div>
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      <div className="sticky-cta" data-tour="lock">
        <Button block disabled={cell === null || busy} onClick={lockIn}>
          {busy ? 'Sending…' : 'Lock it in'}
        </Button>
      </div>
      <GuideSheet game={guide} onClose={() => setGuide(null)} />
      {tourOpen && <Tour steps={turnSteps(ch.friend?.name || ch.from.name)} onDone={tourDone} />}
    </main>
  )
}

// ---- games with many moves: your turn ----

// TurnPlay is the turn screen for Connect Four, Bulls and Cows and Word
// Chain. The game's Turn piece builds the move; this sends it.
function TurnPlay({ ch, onDone }) {
  const navigate = useNavigate()
  const { refresh } = useData()
  const game = gameBySlug[ch.game]
  const play = PLAY[ch.game]
  const [move, setMove] = useState(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [guide, setGuide] = useState(null)
  useFirstGuide(game, setGuide)
  const { seen } = useSeen()
  const [tourOpen, tourDone] = useTour('tour_turn', !guide && seen(game.slug))

  async function submit(m = move) {
    if (!m || m.invalid) return
    setBusy(true)
    setError('')
    try {
      const { invalid: _, ...clean } = m
      const res = await api.moveRaw(ch.id, clean)
      feedback('tap')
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
      <div className="to-pill" data-tour="from">
        <Avatar person={ch.friend} size="sm" />
        <span className="grow">
          With <strong>{ch.friend.name}</strong>
        </span>
        <span className="small muted">{timeLeft(ch.expires_at)}</span>
      </div>
      <div>
        <h1 className="h-flow">{lines.yourTurn}</h1>
        {play.turnHint && (
          <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
            {play.turnHint(ch)}
          </p>
        )}
      </div>
      <div className="tour-group" data-tour="move">
        <play.Turn ch={ch} move={move} setMove={setMove} submit={submit} busy={busy} />
      </div>
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      <div className="sticky-cta" data-tour="lock">
        <Button block disabled={!move || move.invalid || busy} onClick={() => submit()}>
          {busy ? 'Sending…' : play.turnLabel || 'Lock it in'}
        </Button>
      </div>
      <GuideSheet game={guide} onClose={() => setGuide(null)} />
      {tourOpen && <Tour steps={turnSteps(ch.friend?.name || ch.from.name)} onDone={tourDone} />}
    </main>
  )
}

// ---- waiting (on your dost) ----

function Waiting({ ch }) {
  const navigate = useNavigate()
  const game = gameBySlug[ch.game]
  const [nudge, setNudge] = useState('')

  async function sendNudge() {
    try {
      await api.nudge(ch.id)
      feedback('success')
      setNudge(`Nudged! ${ch.friend.name} gets a reminder.`)
    } catch (err) {
      setNudge(errorLine(err))
    }
  }
  return (
    <main className="page">
      <FlowHeader title={`${game.name}${ch.friend ? ` · ${ch.friend.name}` : ''}`} close onBack={() => navigate('/inbox?tab=waiting')} />
      <section className="result-top">
        <div className="face neutral">
          <ClockFace />
        </div>
        <h1 className="h-result">{lines.waiting}</h1>
        <p className="muted" style={{ fontSize: 15 }}>
          {ch.to ? `${ch.friend.name} has ${timeLeft(ch.expires_at)}.` : 'Waiting for your dost to join from the invite link.'}
        </p>
      </section>
      <PlayReveal ch={ch} />
      {ch.to && (
        <div className="stack" style={{ gap: 6, alignItems: 'center' }}>
          <button type="button" className="btn btn-soft" disabled={!!nudge} onClick={sendNudge}>
            Nudge {ch.friend.name}
          </button>
          {nudge && <p className="muted small">{nudge}</p>}
        </div>
      )}
      <AllowAlerts />
      {ch.invite_url && <ShareInvite url={ch.invite_url} game={game} />}
      <div className="result-actions" data-tour="rematch">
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
  const [tourOpen, tourDone] = useTour('tour_result', !expired && !!friend && friend.id !== me.id)

  // Celebrate once, right after answering.
  useEffect(() => {
    if (!justPlayed) return
    if (won) {
      setConfetti(1)
      feedback('success')
    } else if (ch.result === 'tie') {
      feedback('tap')
    } else {
      setShake(1)
      feedback('error')
    }
    const t = setTimeout(() => tilesRef.current && flyCoins(tilesRef.current, 6), 500)
    return () => clearTimeout(t)
  }, [justPlayed, won, ch.result])

  let title, sub
  if (expired) {
    title = 'Time up!'
    sub = iSent ? `${friend?.name} didn't answer in 24 hours.` : `You didn't answer in 24 hours.`
  } else {
    ;[title, sub] = PLAY[ch.game]?.result(ch, friend?.name) || ['', '']
  }
  const tie = ch.result === 'tie'
  const face = expired || tie ? 'neutral' : won ? 'won' : 'lost'
  const pickLabel = iSent ? `${friend?.name}'s pick` : 'Your pick'

  return (
    <main className="page">
      <FlowHeader title={`${game.name} · ${friend?.name || ''}`} close onBack={() => navigate('/inbox')} />

      <Shake trigger={shake}>
        <section className="result-top">
          <PopIn className={`face ${face}`}>{expired ? <ClockFace /> : won || tie ? <HappyFace /> : <SadFace />}</PopIn>
          <h1 className="h-result">{title}</h1>
          <p className="muted" style={{ fontSize: 15 }}>
            {sub}
          </p>
        </section>
      </Shake>

      <PlayReveal ch={ch} pickLabel={pickLabel} />

      {ch.moment && (
        <div data-tour="line">
          <DostLine moment={ch.moment} />
        </div>
      )}

      {justPlayed && ch.streak?.today && ch.streak.days >= 2 && (
        <PopIn className="streak-banner">
          🔥 {ch.streak.days} din ki streak!
          {ch.streak.days % 7 === 0 && <span> +5 credits each</span>}
        </PopIn>
      )}

      {ch.credits && (
        <section className="credit-tiles" ref={tilesRef} data-tour="earned">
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

      {friend && friend.id !== me.id && (
        <div data-tour="talk">
          <GameTalk ch={ch} />
        </div>
      )}

      {friend && friend.id !== me.id && (
        <Link to={`/dost/${friend.id}`} className="score-link" data-tour="score">
          <Avatar person={friend} size="xs" /> You vs {friend.name}: see the score →
        </Link>
      )}

      <div className="result-actions" data-tour="rematch">
        {friend && friend.id !== me.id && (
          <Button block onClick={() => navigate(pickAgainURL(ch.game, friend.id, ch.pack_id))}>
            {expired ? 'Phir se bhejiye' : tie ? 'Phir se khelein?' : won ? 'Ek aur ho jaaye?' : 'Badla lijiye: send one back'}
          </Button>
        )}
        <button type="button" className="btn btn-link btn-block" onClick={() => navigate('/inbox')}>
          Back to inbox
        </button>
      </div>

      <Confetti fire={confetti} />
      {tourOpen && <Tour steps={RESULT_STEPS} onDone={tourDone} />}
    </main>
  )
}

// PlayReveal shows the game's own view of a challenge with its answer.
function PlayReveal({ ch, pickLabel }) {
  const play = PLAY[ch.game]
  const Reveal = play?.Reveal
  if (!Reveal || (ch.answer === undefined && !play.multiTurn)) return null
  return <Reveal ch={ch} pickLabel={pickLabel} />
}
