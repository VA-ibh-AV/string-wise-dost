import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { motion } from 'motion/react'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { gameBySlug } from '../games.jsx'
import { useData } from '../data.jsx'
import { Avatar, Button, EmptyState, feedback } from '../kit/index.js'
import { FlowHeader } from '../components/Layout.jsx'
import { PacksIcon } from '../components/Icons.jsx'

const PACK_GAMES = ['scribble', 'emoji_guess', 'would_you_rather', 'know_me', 'trivia', 'dialogue']
const MAX_THEME = 150 // internal/api/packs.go MaxTheme
const THEME_IDEAS = ['90s cricket', 'Office life', 'Shah Rukh Khan', 'Mumbai monsoon', 'Street food', 'Wedding season']
const STATUS = { cooking: 'Cooking…', preview: 'Waiting for approval', approved: 'Ready to play', rejected: 'Rejected', failed: "Couldn't make it" }

// Packs: every theme pack with your dosts, and a button for a new one.
export default function Packs() {
  const navigate = useNavigate()
  const [groups, setGroups] = useState(null) // [{ friend, packs, left }]
  const [error, setError] = useState('')

  useEffect(() => {
    ;(async () => {
      try {
        const { friends } = await api.friends()
        const out = await Promise.all(friends.map(async (f) => ({ friend: f, ...(await api.packs(f.id)) })))
        setGroups(out)
      } catch (e) {
        setError(errorLine(e))
      }
    })()
  }, [])

  const empty = groups && groups.every((g) => g.packs.length === 0)
  return (
    <main className="page page-narrow">
      <header className="page-header">
        <h1 className="h-page">Theme packs</h1>
      </header>
      <p className="muted small" style={{ margin: 0 }}>
        Pick a theme and Dost writes 30 words or questions for it. Your dost approves, then it shows up as a deck in that game.
      </p>
      {error && <p className="form-error">{error}</p>}
      {groups?.length === 0 && <EmptyState line="Add a dost first, then make packs together." />}
      {groups?.length > 0 && (
        <Button block onClick={() => navigate('/packs/new')}>
          + New theme pack
        </Button>
      )}
      {empty && <EmptyState line="No packs yet. Try 90s cricket!" />}
      {groups?.map(
        (g) =>
          g.packs.length > 0 && (
            <section key={g.friend.id} className="section">
              <h2 className="h-section">With {g.friend.name}</h2>
              <div className="stack" style={{ gap: 8 }}>
                {g.packs.map((p) => (
                  <PackRow key={p.id} pack={p} />
                ))}
              </div>
            </section>
          ),
      )}
    </main>
  )
}

function PackRow({ pack }) {
  const game = gameBySlug[pack.game]
  const action = pack.status === 'preview' && !pack.mine ? 'Review' : pack.status === 'approved' ? 'Play' : 'View'
  return (
    <Link to={`/packs/${pack.id}`} className="list-row">
      <span className="game-tile" style={{ background: game?.color }}>
        <PacksIcon />
      </span>
      <span className="grow">
        <span className="row-title block">{pack.theme}</span>
        <span className="row-sub block">
          {game?.name} · {pack.custom ? `${pack.count} written by you two` : STATUS[pack.status]}
        </span>
      </span>
      <span className={`action-pill${action === 'View' ? ' quiet' : ''}`}>{action}</span>
    </Link>
  )
}

// NewPack: pick a dost and a game, type a theme.
export function NewPack() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const [friends, setFriends] = useState(null)
  const [friendId, setFriendId] = useState(Number(params.get('friend')) || 0)
  const [game, setGame] = useState(PACK_GAMES.includes(params.get('game')) ? params.get('game') : 'scribble')
  const [theme, setTheme] = useState('')
  const [left, setLeft] = useState(null)
  const [enabled, setEnabled] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    api.friends().then((r) => {
      setFriends(r.friends)
      if (!friendId && r.friends.length) setFriendId(r.friends[0].id)
    })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  useEffect(() => {
    if (!friendId) return
    api
      .packs(friendId)
      .then((r) => {
        setLeft(r.left_today)
        setEnabled(r.enabled)
      })
      .catch(() => {})
  }, [friendId])

  async function create() {
    setBusy(true)
    setError('')
    try {
      const { id } = await api.createPack(friendId, game, theme.trim())
      feedback('success')
      navigate(`/packs/${id}`, { replace: true })
    } catch (e) {
      setError(errorLine(e))
      feedback('error')
      setBusy(false)
    }
  }

  const ready = theme.trim().length >= 2 && friendId && left !== 0 && enabled
  return (
    <main className="page">
      <FlowHeader title="New theme pack" onBack={() => navigate(-1)} />
      <div>
        <h1 className="h-flow">What's the theme?</h1>
        <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
          Dost writes 30 items for it. {left !== null && `${left} of 2 packs left today.`}
        </p>
      </div>

      {friends?.length > 1 && (
        <div className="deck-row" role="radiogroup" aria-label="With">
          {friends.map((f) => (
            <button key={f.id} type="button" role="radio" aria-checked={friendId === f.id} className={`deck-chip${friendId === f.id ? ' selected' : ''}`} onClick={() => setFriendId(f.id)}>
              With {f.name}
            </button>
          ))}
        </div>
      )}

      <div className="stack" style={{ gap: 8 }}>
        <span className="fact-label">For which game?</span>
        <div className="pack-games" role="radiogroup" aria-label="Game">
          {PACK_GAMES.map((slug) => {
            const g = gameBySlug[slug]
            return (
              <button
                key={slug}
                type="button"
                role="radio"
                aria-checked={game === slug}
                className={`pack-game${game === slug ? ' selected' : ''}`}
                style={{ background: g.color }}
                onClick={() => setGame(slug)}
              >
                <g.Icon />
                <span>{g.name}</span>
              </button>
            )
          })}
        </div>
      </div>

      <div className="fact-card">
        <div className="fact-head">
          <label htmlFor="theme" className="fact-label">
            Theme
          </label>
          {theme.length >= 120 && <span className={`fact-count${theme.length >= 140 ? ' over' : ''}`}>{`${theme.length} / ${MAX_THEME}`}</span>}
        </div>
        <textarea
          id="theme"
          className="fact-text"
          rows={2}
          maxLength={MAX_THEME}
          value={theme}
          placeholder="90s cricket, ya jo bhi aapke dost ko pasand ho"
          onChange={(e) => setTheme(e.target.value)}
        />
      </div>
      <div className="deck-row">
        {THEME_IDEAS.map((t) => (
          <button key={t} type="button" className="deck-chip" onClick={() => setTheme(t)}>
            {t}
          </button>
        ))}
      </div>

      {!enabled && <p className="fact-warn">Theme packs are not set up on the server yet.</p>}
      {left === 0 && <p className="fact-warn">Two packs a day, dost. Come back tomorrow!</p>}
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      <div className="sticky-cta">
        <Button block onClick={create} disabled={busy || !ready}>
          {busy ? 'Starting…' : 'Cook my pack'}
        </Button>
      </div>
    </main>
  )
}

// PackPage: cooking animation, then the preview (remove items, approve
// or reject), then "Play with this deck".
export function PackPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { refresh } = useData()
  const [pack, setPack] = useState(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let stop = false
    let timer
    async function load() {
      try {
        const p = await api.pack(id)
        if (stop) return
        setPack(p)
        if (p.status === 'cooking') timer = setTimeout(load, 3000)
      } catch (e) {
        if (!stop) setError(errorLine(e))
      }
    }
    load()
    return () => {
      stop = true
      clearTimeout(timer)
    }
  }, [id])

  async function act(fn) {
    setBusy(true)
    setError('')
    try {
      setPack(await fn())
      refresh()
    } catch (e) {
      setError(errorLine(e))
      feedback('error')
    } finally {
      setBusy(false)
    }
  }

  if (!pack) {
    return (
      <main className="page">
        <FlowHeader title="Theme pack" onBack={() => navigate('/packs')} />
        {error && <p className="form-error">{error}</p>}
      </main>
    )
  }
  const game = gameBySlug[pack.game]
  const canRemove = pack.custom || (pack.status === 'preview' && pack.count > 10)

  return (
    <main className="page">
      <FlowHeader title={pack.custom ? game?.name : `${game?.name} pack`} onBack={() => navigate('/packs')} />

      {pack.status === 'cooking' && (
        <div className="cooking">
          <motion.span className="cooking-pot" animate={{ rotate: [-8, 8, -8], y: [0, -6, 0] }} transition={{ repeat: Infinity, duration: 1.4 }} aria-hidden="true">
            🍲
          </motion.span>
          <h1 className="h-flow" style={{ textAlign: 'center' }}>
            Cooking “{pack.theme}”
          </h1>
          <p className="muted" style={{ textAlign: 'center', margin: 0 }}>
            {lines.packCooking}
          </p>
          <p className="muted small" style={{ textAlign: 'center' }}>
            Takes about a minute. You can leave this screen.
          </p>
        </div>
      )}

      {pack.status !== 'cooking' && (
        <div>
          <h1 className="h-flow">{pack.theme}</h1>
          <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
            {pack.status === 'preview' &&
              (pack.mine
                ? `Waiting for ${pack.friend.name} to approve. You can remove items you don't like.`
                : `${pack.friend.name} made this pack. Remove anything you don't like, then approve it.`)}
            {pack.status === 'approved' && (pack.custom ? `Questions you two wrote in ${game?.name}. Remove any you don't want.` : `Ready! It's a deck in ${game?.name}.`)}
            {pack.status === 'rejected' && (pack.mine ? `${pack.friend.name} rejected this pack.` : 'You rejected this pack.')}
            {pack.status === 'failed' && `Couldn't make this pack. Try another theme.`}
          </p>
        </div>
      )}

      {pack.status !== 'cooking' && pack.count > 0 && (
        <div className="stack" style={{ gap: 6 }}>
          <span className="fact-label">{pack.count} items</span>
          <ul className="pack-items">
            {pack.items?.map((it) => (
              <li key={it.id}>
                <span className="grow">
                  <span className="block">{it.question}</span>
                  {it.options?.length > 0 && <span className="row-sub block">{it.options.join(' · ')}</span>}
                </span>
                {canRemove && (
                  <button type="button" className="icon-btn" aria-label={`Remove ${it.question}`} disabled={busy} onClick={() => act(() => api.removePackItem(pack.id, it.id))}>
                    ✕
                  </button>
                )}
              </li>
            ))}
          </ul>
        </div>
      )}

      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}

      <div className="sticky-cta">
        {pack.status === 'preview' && !pack.mine && (
          <>
            <Button block disabled={busy} onClick={() => act(() => api.approvePack(pack.id))}>
              Approve pack
            </Button>
            <button type="button" className="btn btn-link btn-block" disabled={busy} onClick={() => act(() => api.rejectPack(pack.id))}>
              Reject
            </button>
          </>
        )}
        {pack.status === 'approved' && pack.count > 0 && (
          <Button block onClick={() => navigate(`/new/${pack.game}?friend=${pack.friend.id}&pack=${pack.id}`)}>
            Play with this deck
          </Button>
        )}
        {(pack.status === 'failed' || pack.status === 'rejected') && (
          <Button block onClick={() => navigate(`/packs/new?game=${pack.game}&friend=${pack.friend.id}`, { replace: true })}>
            Try another theme
          </Button>
        )}
        {pack.status === 'preview' && pack.mine && (
          <div className="row" style={{ justifyContent: 'center' }}>
            <Avatar person={pack.friend} size="sm" />
            <span className="muted small">{pack.friend.name} gets an alert to review it.</span>
          </div>
        )}
      </div>
    </main>
  )
}
