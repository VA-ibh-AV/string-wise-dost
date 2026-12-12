import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { useAuth } from '../App.jsx'
import { useData } from '../data.jsx'
import { Avatar, Button, EmptyState, Sheet, feedback, flyCoins } from '../kit/index.js'
import { ChevronDownIcon } from '../components/Icons.jsx'
import { ago } from '../format.js'

const FRIEND_KEY = 'dost.rewardsFriend'

// Rewards, as in the "Rewards" mockup: pick a dost, see your credits,
// spend them on that dost's rewards, and settle what you owe.
export default function Rewards() {
  const { me } = useAuth()
  const { coupons, refresh } = useData()
  const [friends, setFriends] = useState(null)
  const [friendId, setFriendId] = useState(() => Number(localStorage.getItem(FRIEND_KEY)) || 0)
  const [rewards, setRewards] = useState([])
  const [dare, setDare] = useState(null) // the dare reward being written
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(0)

  useEffect(() => {
    api.friends().then((r) => setFriends(r.friends))
  }, [])

  const friend = friends?.find((f) => f.id === friendId) || friends?.[0] || null

  useEffect(() => {
    if (!friend) return
    api
      .rewards(friend.id)
      .then((r) => setRewards(r.rewards))
      .catch((e) => setError(errorLine(e)))
  }, [friend])

  function pickFriend(id) {
    setFriendId(id)
    localStorage.setItem(FRIEND_KEY, String(id))
  }

  async function redeem(reward, e, extra = {}) {
    setError('')
    setBusy(reward.id)
    try {
      await api.redeem({ friend_id: friend.id, reward_id: reward.id, ...extra })
      feedback('success')
      await refresh()
      return true
    } catch (err) {
      setError(errorLine(err))
      feedback('error')
      return false
    } finally {
      setBusy(0)
    }
  }

  async function settle(c, action, e) {
    setError('')
    const btn = e.currentTarget
    try {
      await (action === 'done' ? api.couponDone(c.id) : api.couponSkip(c.id))
      feedback(action === 'done' ? 'success' : 'tap')
      if (action === 'done') flyCoins(btn, 3)
      refresh()
    } catch (err) {
      setError(errorLine(err))
    }
  }

  const iOwe = coupons?.i_owe || []
  const owedToMe = coupons?.owed_to_me || []

  return (
    <main className="page page-narrow">
      <header className="page-header">
        <h1 className="h-page">Rewards</h1>
        {friend && (
          <label className="friend-switch">
            <Avatar person={friend} size="xs" />
            With {friend.name}
            <ChevronDownIcon />
            <select value={friend.id} aria-label="Pick a dost" onChange={(e) => pickFriend(Number(e.target.value))}>
              {friends.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name}
                </option>
              ))}
            </select>
          </label>
        )}
      </header>

      <section className="credits-card">
        <div>
          <div className="label">Your credits</div>
          <div className="big credit-target">{me.credits}</div>
        </div>
        <div className="label">+{me.credits_week || 0} this week</div>
      </section>

      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}

      {friends && friends.length === 0 && (
        <EmptyState line="Rewards come from your dosts. Invite one first!">
          <Link to="/play" className="btn btn-soft">
            Invite a dost
          </Link>
        </EmptyState>
      )}

      {friend && (
        <section className="section">
          <h2 className="h-section">Your reward list</h2>
          {rewards.map((r) => (
            <div key={r.id} className="reward-row">
              <div className="grow">
                <div className="row-title">{r.name}</div>
                <div className="row-sub">{r.kind === 'dare' ? 'You write it and set the cost' : r.built_in ? 'Built in' : 'Added by you'}</div>
              </div>
              {r.kind === 'dare' ? (
                <button type="button" className="pill-btn pill-coral" onClick={() => setDare(r)}>
                  Write one
                </button>
              ) : (
                <button
                  type="button"
                  className="pill-btn pill-marigold"
                  disabled={busy === r.id}
                  onClick={(e) => redeem(r, e)}
                  aria-label={`Redeem ${r.name} for ${r.cost} credits`}
                >
                  {r.cost} · Redeem
                </button>
              )}
            </div>
          ))}
        </section>
      )}

      {iOwe.length > 0 && (
        <section className="section">
          <h2 className="h-section">I owe</h2>
          {iOwe.map((c) => (
            <div key={c.id} className="reward-row owed">
              <div className="grow">
                <div className="row-title">{c.kind === 'dare' ? `Dare: ${c.note}` : `Udhaar baaki: ${c.friend.name} ki ${c.name.toLowerCase()}`}</div>
                <div className="row-sub dark">
                  {c.kind === 'dare' ? `From ${c.friend.name} · ` : ''}Redeemed {ago(c.created_at)}
                </div>
              </div>
              <div className="row">
                {c.kind === 'dare' && (
                  <button type="button" className="pill-btn pill-outline" onClick={(e) => settle(c, 'skip', e)}>
                    Skip for {Math.ceil(c.cost / 2)}
                  </button>
                )}
                <button type="button" className="pill-btn pill-ink" onClick={(e) => settle(c, 'done', e)}>
                  Done
                </button>
              </div>
            </div>
          ))}
        </section>
      )}

      {owedToMe.length > 0 && (
        <section className="section">
          <h2 className="h-section">Owed to me</h2>
          {owedToMe.map((c) => (
            <div key={c.id} className="reward-row">
              <Avatar person={c.friend} size="sm" />
              <div className="grow">
                <div className="row-title">{c.kind === 'dare' ? c.note : `${c.friend.name} owes you a ${c.name.toLowerCase()}`}</div>
                <div className="row-sub">{c.kind === 'dare' ? `Dare for ${c.friend.name} · ${c.cost} credits` : `Redeemed ${ago(c.created_at)}`}</div>
              </div>
            </div>
          ))}
        </section>
      )}

      <DareSheet
        reward={dare}
        friend={friend}
        credits={me.credits}
        onClose={() => setDare(null)}
        onSend={async (note, cost, e) => {
          if (await redeem(dare, e, { note, cost })) setDare(null)
        }}
      />
    </main>
  )
}

function DareSheet({ reward, friend, credits, onClose, onSend }) {
  const [note, setNote] = useState('')
  const [cost, setCost] = useState(20)
  const [busy, setBusy] = useState(false)
  const n = Number(cost) || 0
  const ok = note.trim().length > 0 && n >= 1
  return (
    <Sheet open={!!reward} onClose={onClose} title={`A dare for ${friend?.name || 'your dost'}`}>
      <form
        className="stack"
        onSubmit={async (e) => {
          e.preventDefault()
          if (!ok) return
          setBusy(true)
          await onSend(note.trim(), n, e)
          setBusy(false)
          setNote('')
        }}
      >
        <label className="field">
          <span className="field-label">The dare</span>
          <textarea className="input" rows={3} maxLength={140} value={note} placeholder="Sing one Kishore Kumar song on a voice note." onChange={(e) => setNote(e.target.value)} />
        </label>
        <label className="field">
          <span className="field-label">Cost in credits (they can skip by paying half)</span>
          <input className="input" type="number" inputMode="numeric" min={1} max={10000} value={cost} onChange={(e) => setCost(e.target.value)} style={{ maxWidth: 160 }} />
        </label>
        {n > credits && <p className="fact-warn">{lines.notEnough}</p>}
        <Button block type="submit" disabled={!ok || busy}>
          {busy ? 'Sending…' : `Send dare · ${n} credits`}
        </Button>
      </form>
    </Sheet>
  )
}
