import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine } from '../voice.js'
import { gameBySlug } from '../games.jsx'
import { Avatar } from '../kit/index.js'
import { FlowHeader } from '../components/Layout.jsx'
import { ChevronIcon, PlusIcon } from '../components/Icons.jsx'

// Pick a friend: step one of "Play with a dost". With ?game= set (from a
// game card) it goes straight to making the challenge.
export default function PickFriend() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const game = gameBySlug[params.get('game')]
  const [friends, setFriends] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api
      .friends()
      .then((r) => setFriends(r.friends))
      .catch((e) => setError(errorLine(e)))
  }, [])

  const next = (q) => navigate(game ? `/new/${game.slug}?${q}` : `/play/game?${q}`)

  return (
    <main className="page">
      <FlowHeader title={game ? game.name : 'Play with a dost'} onBack={() => navigate(-1)} />
      <div>
        <h1 className="h-flow">Pick a dost</h1>
        <p className="muted small" style={{ marginTop: 4 }}>
          Who gets your challenge?
        </p>
      </div>

      {error && <p className="form-error">{error}</p>}

      <div className="stack">
        {friends?.map((f) => (
          <button key={f.id} type="button" className="list-row" onClick={() => next(`friend=${f.id}`)}>
            <Avatar person={f} size="md" />
            <span className="grow row-title">{f.name}</span>
            <span style={{ color: 'var(--text-2)', display: 'flex' }}>
              <ChevronIcon />
            </span>
          </button>
        ))}
        {friends && friends.length === 0 && <p className="muted">No dosts yet. Invite one with a challenge!</p>}

        <button type="button" className="list-row" style={{ background: 'var(--violet-soft)' }} onClick={() => next('invite=1')}>
          <span className="avatar avatar-md" style={{ background: 'var(--violet)', color: '#fff' }}>
            <PlusIcon />
          </span>
          <span className="grow">
            <span className="row-title block">Invite a new dost</span>
            <span className="row-sub block">Make your move, then share the link on WhatsApp</span>
          </span>
        </button>
      </div>
    </main>
  )
}
