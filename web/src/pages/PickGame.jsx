import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../api.js'
import { GAMES, isPlayable } from '../games.jsx'
import { Avatar, GameCard } from '../kit/index.js'
import { FlowHeader } from '../components/Layout.jsx'

// Pick a game for the chosen friend (or for a new dost being invited).
export default function PickGame() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const friendId = Number(params.get('friend')) || 0
  const invite = params.get('invite') === '1'
  const [friend, setFriend] = useState(null)

  useEffect(() => {
    if (!friendId) return
    api.friends().then((r) => setFriend(r.friends.find((f) => f.id === friendId) || null))
  }, [friendId])

  const q = invite ? 'invite=1' : `friend=${friendId}`

  return (
    <main className="page">
      <FlowHeader title="Play with a dost" onBack={() => navigate(-1)} />
      <div className="to-pill">
        {friend ? <Avatar person={friend} size="sm" /> : <span className="avatar avatar-sm dost-badge">+</span>}
        <span className="grow">
          With <strong>{friend ? friend.name : 'a new dost'}</strong>
        </span>
        <button type="button" className="chip-btn" onClick={() => navigate('/play')}>
          Change
        </button>
      </div>
      <h1 className="h-flow">Pick a game</h1>
      <div className="games-grid">
        {GAMES.map((g) => (
          <GameCard key={g.slug} game={g} size="large" soon={!isPlayable(g)} onPick={() => navigate(`/new/${g.slug}?${q}`)} />
        ))}
      </div>
    </main>
  )
}
