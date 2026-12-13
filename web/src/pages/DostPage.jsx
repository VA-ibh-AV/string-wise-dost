import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine } from '../voice.js'
import { gameBySlug } from '../games.jsx'
import { ago } from '../format.js'
import { Avatar, Button } from '../kit/index.js'
import { FlowHeader } from '../components/Layout.jsx'
import { useAuth } from '../App.jsx'

// DostPage: the head-to-head record with one friend.
export default function DostPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { me } = useAuth()
  const [data, setData] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api
      .stats(id)
      .then(setData)
      .catch((err) => setError(errorLine(err)))
  }, [id])

  if (error) {
    return (
      <main className="page">
        <FlowHeader title="Dost" onBack={() => navigate(-1)} />
        <p className="form-error">{error}</p>
      </main>
    )
  }
  if (!data) return <main className="page" aria-busy="true" />
  const { friend, stats: st, recent } = data
  const t = st.total

  return (
    <main className="page page-narrow">
      <FlowHeader title={friend.name} onBack={() => navigate(-1)} />

      <section className="score-card">
        <div className="score-side">
          <Avatar person={me} size="md" />
          <span>Aap</span>
        </div>
        <div className="score-big" aria-label={`You ${t.me}, ${friend.name} ${t.friend}`}>
          {t.me} <span>–</span> {t.friend}
        </div>
        <div className="score-side">
          <Avatar person={friend} size="md" />
          <span>{friend.name}</span>
        </div>
        <p className="score-sub">
          {t.played === 0
            ? 'Abhi tak koi game nahi. Chaliye, shuru karte hain!'
            : `${t.played} games · ${t.ties} ${t.ties === 1 ? 'tie' : 'ties'} · Aap ${st.win_rate}% jeete`}
        </p>
        {st.week.played > 0 && (
          <p className="score-week">
            Is hafte: {st.week.me} – {st.week.friend}
          </p>
        )}
      </section>

      <section className="stat-grid">
        <Stat label="🔥 Streak" value={`${st.streak} din`} />
        <Stat label="🏆 Longest streak" value={`${st.best_streak} din`} />
        <Stat label="Aapka best" value={best(st.best_mine)} />
        <Stat label={`${friend.name} ka best`} value={best(st.best_friend)} />
      </section>

      {st.per_game.length > 0 && (
        <section className="card" style={{ padding: '6px 16px' }}>
          <h2 className="h-section" style={{ margin: "10px 0 4px" }}>
            Game by game
          </h2>
          <ul className="per-game">
            {st.per_game.map((g) => {
              const game = gameBySlug[g.game]
              return (
                <li key={g.game}>
                  <span className="game-tile small" style={{ background: game?.color }}>
                    {game && <game.Icon />}
                  </span>
                  <span className="grow">{game?.name}</span>
                  <strong>
                    {g.me} – {g.friend}
                  </strong>
                  {g.ties > 0 && <span className="muted small"> · {g.ties} tie</span>}
                </li>
              )
            })}
          </ul>
        </section>
      )}

      {recent.length > 0 && (
        <section className="stack" style={{ gap: 8 }}>
          <h2 className="h-section">Recent games</h2>
          {recent.map((c) => {
            const game = gameBySlug[c.game]
            const how = { won: 'You won', lost: `${friend.name} won`, tie: 'Tie' }[c.result] || 'Played'
            return (
              <Link key={c.id} to={`/c/${c.id}`} className="list-row">
                <span className="game-tile" style={{ background: game?.color }}>
                  {game && <game.Icon />}
                </span>
                <span className="grow">
                  <span className="row-title block">{game?.name}</span>
                  <span className="row-sub block">
                    {how} · {ago(c.finished_at)}
                  </span>
                </span>
              </Link>
            )
          })}
        </section>
      )}

      <div className="sticky-cta">
        <Button block onClick={() => navigate(`/play/game?friend=${friend.id}`)}>
          Play with {friend.name}
        </Button>
      </div>
    </main>
  )
}

function best(b) {
  if (!b) return '—'
  const game = gameBySlug[b.game]
  return `${game?.name || b.game} (${b.wins}/${b.played})`
}

function Stat({ label, value }) {
  return (
    <div className="stat">
      <span className="stat-label">{label}</span>
      <span className="stat-value">{value}</span>
    </div>
  )
}
