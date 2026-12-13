import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useData } from '../data.jsx'
import { lines } from '../voice.js'
import { gameBySlug } from '../games.jsx'
import { ago, rematchURL, timeLeft } from '../format.js'
import { EmptyState, Sheet } from '../kit/index.js'
import { InfoIcon, PacksIcon } from '../components/Icons.jsx'
import AllowAlerts from '../components/AllowAlerts.jsx'

const TABS = [
  ['your_turn', 'Your turn'],
  ['waiting', 'Waiting'],
  ['done', 'Done'],
]

// Games played move by move: the inbox shows the move number.
const TURN_GAMES = new Set(['tic_tac_toe', 'connect_four', 'word_chain'])

// Inbox, as in the "Inbox (mobile)" mockup.
export default function Inbox() {
  const { inbox } = useData()
  const [params, setParams] = useSearchParams()
  const tab = TABS.some(([k]) => k === params.get('tab')) ? params.get('tab') : 'your_turn'
  const [help, setHelp] = useState(false)
  const items = inbox?.[tab] || []
  const packs = tab === 'your_turn' ? inbox?.pack_requests || [] : []

  return (
    <main className="page page-narrow">
      <header className="page-header">
        <h1 className="h-page">Inbox</h1>
        <button type="button" className="icon-btn filled" aria-label="How the inbox works" onClick={() => setHelp(true)}>
          <InfoIcon />
        </button>
      </header>

      <div className="tabs" role="tablist" aria-label="Inbox filter">
        {TABS.map(([key, label]) => {
          const n = (inbox?.[key]?.length || 0) + (key === 'your_turn' ? inbox?.pack_requests?.length || 0 : 0)
          return (
            <button
              key={key}
              type="button"
              role="tab"
              className="tab-chip"
              aria-selected={tab === key}
              onClick={() => setParams(key === 'your_turn' ? {} : { tab: key }, { replace: true })}
            >
              {key !== 'done' && n > 0 ? `${label} · ${n}` : label}
            </button>
          )
        })}
      </div>

      <div className="stack">
        {packs.map((p) => (
          <Link key={`p${p.id}`} to={`/packs/${p.id}`} className="list-row">
            <span className="game-tile" style={{ background: gameBySlug[p.game]?.color }}>
              <PacksIcon />
            </span>
            <span className="grow">
              <span className="row-title block">Theme pack: {p.theme}</span>
              <span className="row-sub block">
                {p.friend.name} made it · {gameBySlug[p.game]?.name}
              </span>
            </span>
            <span className="action-pill">Review</span>
          </Link>
        ))}
        {inbox && items.length === 0 && packs.length === 0 && (
          <EmptyState line={tab === 'your_turn' ? lines.emptyInbox : tab === 'waiting' ? 'Nothing waiting on your dosts.' : 'No finished games yet.'}>
            {tab !== 'done' && (
              <Link to="/play" className="btn btn-soft">
                Send a challenge
              </Link>
            )}
          </EmptyState>
        )}
        {items.map((item) => (
          <InboxRow key={item.id} item={item} />
        ))}
        <AllowAlerts />
      </div>

      <Sheet open={help} onClose={() => setHelp(false)} title="How the inbox works">
        <div className="stack">
          <p className="muted">
            <strong>Your turn:</strong> challenges your dosts sent you. Answer within 24 hours or they expire.
          </p>
          <p className="muted">
            <strong>Waiting:</strong> challenges you sent. {lines.waiting}
          </p>
          <p className="muted">
            <strong>Done:</strong> finished games with their results.
          </p>
        </div>
      </Sheet>
    </main>
  )
}

function InboxRow({ item }) {
  const game = gameBySlug[item.game]
  const friend = item.friend?.name
  let sub = ''
  let action = 'View'
  let quiet = true
  if (item.your_turn) {
    sub = `From ${friend} · ${timeLeft(item.expires_at)}`
    action = 'Play'
    quiet = false
  } else if (item.status === 'waiting') {
    sub = item.friend && item.mine === false ? `With ${friend} · ${timeLeft(item.expires_at)}` : friend ? `To ${friend} · ${timeLeft(item.expires_at)}` : 'Invite sent · waiting for your dost to join'
    action = 'Waiting'
  } else if (item.status === 'expired') {
    sub = `With ${friend} · expired`
  } else {
    const how = { won: 'you won', lost: 'you lost', tie: 'tie' }[item.result] || 'done'
    sub = `With ${friend} · ${how} · ${ago(item.finished_at)}`
  }
  let title = game?.name
  if (item.game === 'bulls_cows' && item.status === 'waiting' && item.friend) {
    title = item.moves > 1 ? `${game.name} · guess ${item.moves}` : game.name
    sub = item.your_turn ? `From ${friend} · crack the number` : `${friend} is guessing`
    if (item.your_turn) action = 'Guess'
  } else if (TURN_GAMES.has(item.game) && item.moves && item.friend) {
    title = `${game.name} · move ${item.status === 'waiting' ? item.moves + 1 : item.moves}`
    if (item.status === 'waiting') {
      const yours = item.game === 'tic_tac_toe' ? `your ${item.mine ? 'X' : 'O'}` : 'your move'
      sub = `With ${friend} · ${item.your_turn ? yours : 'their move'}`
      if (item.your_turn) action = 'Move'
    }
  }
  const rematch = item.status !== 'waiting' && item.friend
  const row = (
    <Link to={`/c/${item.id}`} className="list-row">
      <span className="game-tile" style={{ background: game?.color }}>
        {game && <game.Icon />}
      </span>
      <span className="grow">
        <span className="row-title block">{title}</span>
        <span className="row-sub block">{sub}</span>
      </span>
      {rematch ? <span className="action-pill rematch-space" aria-hidden="true" /> : <span className={`action-pill${quiet ? ' quiet' : ''}`}>{action}</span>}
    </Link>
  )
  if (!rematch) return row
  // Finished games get a Rematch button next to the row.
  return (
    <div className="row-with-action">
      {row}
      <Link to={rematchURL(item.game, item.friend.id, item.pack_id)} className="action-pill rematch-pill">
        Rematch
      </Link>
    </div>
  )
}
