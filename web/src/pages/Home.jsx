import Logo from '../kit/Logo.jsx'
import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { Tour, homeSteps, useTour } from '../tutorial/Tour.jsx'
import { api } from '../api.js'
import { useAuth } from '../App.jsx'
import { useData } from '../data.jsx'
import { lines } from '../voice.js'
import { GAMES, gameBySlug, isPlayable } from '../games.jsx'
import { timeLeft } from '../format.js'
import { Avatar, CreditPill, FeedItem, GameCard } from '../kit/index.js'
import { ChevronIcon, PlayIcon } from '../components/Icons.jsx'

// Home, as in the "Home (mobile)" and "Home (tablet and desktop)" mockups.
export default function Home() {
  const { me } = useAuth()
  const { inbox, feed, coupons } = useData()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const replayTour = params.get('tour') === '1' // Profile's "Replay walkthrough"
  const [tourOpen, tourDone] = useTour('tour_home', !!inbox && !!feed, replayTour)
  const steps = useMemo(() => homeSteps(GAMES.length), [])
  const yourTurn = inbox?.your_turn || []
  const owe = coupons?.i_owe || []
  const asks = (inbox?.reward_requests || []).filter((q) => !q.mine)
  const waitingCount = owe.length + asks.length
  const pickGame = (g) => navigate(`/play?game=${g.slug}`)

  return (
    <main className="page">
      {/* Mobile header: logo, credits, avatar */}
      <header className="app-header only-mobile">
        <span className="logo"><Logo /></span>
        <div className="row">
          <Link to="/rewards" aria-label={`${me.credits} credits`} data-tour="credits">
            <CreditPill value={me.credits} />
          </Link>
          <Link to="/profile" aria-label="Profile" data-tour="profile">
            <Avatar person={me} size="md" />
          </Link>
        </div>
      </header>

      {/* Mobile: greeting and big Play button */}
      <section className="only-mobile" style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
        <h1 className="h-hero">{lines.homeGreeting[0]}</h1>
        <p className="sub">{lines.homeGreeting[1]}</p>
      </section>
      <Link to="/play" className="btn btn-primary btn-block only-mobile" data-tour="play">
        <PlayIcon />
        Play with a dost
      </Link>

      {/* Wide: greeting, credits and Play in one row */}
      <header className="home-top only-wide">
        <div>
          <h1 className="h-hero">{lines.homeGreeting[0]}</h1>
          <p className="sub" style={{ marginTop: 2 }}>
            {lines.homeGreeting[1]}
          </p>
        </div>
        <div className="row" style={{ gap: 12 }}>
          <Link to="/rewards" className="credit-pill credit-target" data-tour="credits">
            {me.credits} credits
          </Link>
          <Link to="/play" className="btn btn-primary" data-tour="play">
            Play with a dost
          </Link>
        </div>
      </header>
      <Streaks />

      <div className="home-cols">
        <div className="home-main" style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
          <section className="section" data-tour="turn">
            <div className="section-head">
              <h2 className="h-section">{lines.yourTurn}</h2>
              {yourTurn.length > 1 && (
                <Link to="/inbox" className="only-mobile">
                  See all {yourTurn.length}
                </Link>
              )}
            </div>
            {inbox && yourTurn.length === 0 && <p className="muted small">{lines.emptyInbox}</p>}
            {yourTurn[0] && (
              <div className="only-mobile">
                <TurnRow item={yourTurn[0]} />
              </div>
            )}
            {yourTurn.length > 0 && (
              <div className="turn-grid only-wide">
                {yourTurn.map((item) => (
                  <Link key={item.id} to={`/c/${item.id}`} className="turn-card">
                    <span className="row-title">{gameBySlug[item.game]?.name}</span>
                    <span className="row-sub">
                      From {item.friend?.name} · {timeLeft(item.expires_at)}
                    </span>
                  </Link>
                ))}
              </div>
            )}
          </section>

          <section className="section" data-tour="games">
            <div className="section-head">
              <h2 className="h-section">Games</h2>
              <Link to="/packs" className="only-mobile">
                Theme packs
              </Link>
            </div>
            <div className="games-row only-mobile">
              {GAMES.map((g) => (
                <GameCard key={g.slug} game={g} size="small" soon={!isPlayable(g)} onPick={pickGame} />
              ))}
            </div>
            <div className="games-grid wide only-wide">
              {GAMES.map((g) => (
                <GameCard key={g.slug} game={g} size="large" soon={!isPlayable(g)} onPick={pickGame} />
              ))}
            </div>
          </section>

          {/* Mobile: what you owe or need to approve, only when there is something */}
          {waitingCount > 0 && (
            <div className="only-mobile">
              <WaitingCard owe={owe} asks={asks} />
            </div>
          )}

          {/* Mobile: dost feed below the games */}
          <section className="section only-mobile" data-tour="feed">
            <h2 className="h-section">Dost feed</h2>
            <Feed feed={feed} />
          </section>
        </div>

        {/* Wide: feed and "Waiting for you" on the right */}
        <aside className="home-aside only-wide">
          <section className="aside-card" data-tour="feed">
            <h2 className="h-section">Dost feed</h2>
            <Feed feed={feed} />
          </section>
          <WaitingCard owe={owe} asks={asks} />
        </aside>
      </div>
      {tourOpen && (
        <Tour
          steps={steps}
          onDone={() => {
            tourDone()
            if (replayTour) {
              params.delete('tour')
              setParams(params, { replace: true })
            }
          }}
        />
      )}
    </main>
  )
}

function TurnRow({ item }) {
  const game = gameBySlug[item.game]
  return (
    <Link to={`/c/${item.id}`} className="list-row">
      <span className="game-tile" style={{ background: game?.color }}>
        {game && <game.Icon />}
      </span>
      <span className="grow">
        <span className="row-title block">
          {item.friend?.name} sent {game?.name}
        </span>
        <span className="row-sub block">
          {game?.verb} · {timeLeft(item.expires_at)}
        </span>
      </span>
      <span style={{ color: 'var(--text-2)', display: 'flex' }}>
        <ChevronIcon />
      </span>
    </Link>
  )
}

function Feed({ feed }) {
  if (!feed) return null
  if (feed.length === 0) return <p className="muted small">No dost lines yet. Play a game and they show up here.</p>
  return (
    <div className="stack">
      {feed.slice(0, 5).map((m) => (
        <FeedItem key={m.id} moment={m} />
      ))}
    </div>
  )
}

// WaitingCard: coupons you owe and reward requests waiting for your answer.
function WaitingCard({ owe, asks }) {
  if (owe.length + asks.length === 0) return null
  const items = [
    ...asks.map((q) => ({
      key: `q${q.id}`,
      text:
        q.type === 'new' ? (
          <>
            {q.friend.name} wants to add <strong>{q.name} · {q.cost}</strong>
          </>
        ) : q.type === 'change' ? (
          <>
            {q.friend.name} wants <strong>{q.name}</strong> to cost {q.cost}
          </>
        ) : (
          <>
            {q.friend.name} wants to remove <strong>{q.name}</strong>
          </>
        ),
    })),
    ...owe.map((c) => ({
      key: `c${c.id}`,
      text:
        c.kind === 'dare' ? (
          <>
            Dare from {c.friend.name}: <strong>{c.note}</strong>
          </>
        ) : (
          <>
            Udhaar baaki: <strong>{c.friend.name} ki {c.name.toLowerCase()}</strong>
          </>
        ),
    })),
  ]
  return (
    <section className="aside-card cream waiting-card">
      <h2 className="h-section">Waiting for you</h2>
      {items.slice(0, 3).map((it) => (
        <p key={it.key} className="muted" style={{ color: 'var(--text)' }}>
          {it.text}
        </p>
      ))}
      <Link to="/rewards" className="pill-btn pill-ink" style={{ alignSelf: 'flex-start', display: 'inline-flex', alignItems: 'center' }}>
        Review
      </Link>
    </section>
  )
}

// Streaks: one chip per dost with a streak, and a nudge to play today
// when today does not count yet.
function Streaks() {
  const [friends, setFriends] = useState([])
  useEffect(() => {
    api
      .friends()
      .then((r) => setFriends(r.friends.filter((f) => f.streak?.days > 0)))
      .catch(() => {})
  }, [])
  if (friends.length === 0) return null
  return (
    <div className="streak-row" data-tour="streak">
      {friends.map((f) => (
        <Link key={f.id} to={`/dost/${f.id}`} className={`streak-chip${f.streak.today ? '' : ' at-risk'}`}>
          <span aria-hidden="true">🔥</span>
          <strong>{f.streak.days}</strong>
          <span>
            din with {f.name}
            {!f.streak.today && (f.streak.played_today ? ` · ${f.name} ki baari aaj` : ' · aaj khelna baaki')}
          </span>
        </Link>
      ))}
    </div>
  )
}
