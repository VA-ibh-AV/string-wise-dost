import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { useAuth } from '../App.jsx'
import { useData } from '../data.jsx'
import { Avatar, Button, EmptyState, Sheet, feedback, flyCoins } from '../kit/index.js'
import { ChevronDownIcon, MoreIcon } from '../components/Icons.jsx'
import { ago } from '../format.js'

const FRIEND_KEY = 'dost.rewardsFriend'

// Rewards, as in the "Rewards" mockup: pick a dost, see your credits,
// spend them on that dost's rewards, and settle what you owe.
export default function Rewards() {
  const { me } = useAuth()
  const { coupons, inbox, refresh } = useData()
  const [friends, setFriends] = useState(null)
  const [friendId, setFriendId] = useState(() => Number(localStorage.getItem(FRIEND_KEY)) || 0)
  const [rewards, setRewards] = useState([])
  const [requests, setRequests] = useState([])
  const [adding, setAdding] = useState(false)
  const [editing, setEditing] = useState(null) // custom reward whose menu is open
  const [dare, setDare] = useState(null) // the dare reward being written
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(0)

  useEffect(() => {
    api.friends().then((r) => setFriends(r.friends))
  }, [])

  const friend = friends?.find((f) => f.id === friendId) || friends?.[0] || null

  const friendKey = friend?.id
  const loadRewards = useCallback(async () => {
    if (!friendKey) return
    try {
      const r = await api.rewards(friendKey)
      setRewards(r.rewards)
      setRequests(r.requests)
    } catch (e) {
      setError(errorLine(e))
    }
  }, [friendKey])
  // Reload when the polled request list changes (a friend asked or answered).
  const requestsKey = (inbox?.reward_requests || []).map((q) => q.id).join(',')
  useEffect(() => {
    loadRewards()
  }, [loadRewards, requestsKey])

  // Reward actions: propose, change, remove, approve, reject.
  async function act(fn, ok) {
    setError('')
    try {
      await fn()
      feedback(ok || 'tap')
      await loadRewards()
      refresh()
      return true
    } catch (err) {
      setError(errorLine(err))
      feedback('error')
      return false
    }
  }
  const forMe = requests.filter((q) => !q.mine)
  const mine = requests.filter((q) => q.mine)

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
            {friend.streak?.days > 0 && <span aria-label={`${friend.streak.days} day streak`}>· 🔥 {friend.streak.days}</span>}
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
      {friend && <ScoreLine friend={friend} />}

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

      {forMe.length > 0 && (
        <section className="section">
          <h2 className="h-section">Waiting for you</h2>
          {forMe.map((q) => (
            <div key={q.id} className="reward-row owed">
              <div className="grow">
                <div className="row-title">{requestTitle(q)}</div>
                <div className="row-sub dark">{q.friend.name} asked</div>
              </div>
              <div className="row">
                <button type="button" className="pill-btn pill-outline" onClick={() => act(() => api.rejectReward(q.id))}>
                  Reject
                </button>
                <button type="button" className="pill-btn pill-ink" onClick={() => act(() => api.approveReward(q.id), 'success')}>
                  Approve
                </button>
              </div>
            </div>
          ))}
        </section>
      )}

      {friend && (
        <section className="section">
          <div className="section-head" style={{ alignItems: 'center' }}>
            <h2 className="h-section">Your reward list</h2>
            <button type="button" className="chip-btn chip-btn-soft" onClick={() => setAdding(true)}>
              + Add a reward
            </button>
          </div>
          {rewards.map((r) => (
            <div key={r.id} className="reward-row">
              <div className="grow">
                <div className="row-title">{r.name}</div>
                <div className="row-sub">
                  {r.kind === 'dare'
                    ? 'You write it and set the cost'
                    : r.built_in
                      ? 'Built in'
                      : r.pending === 'remove'
                        ? 'Removal waiting for an answer'
                        : r.pending === 'change'
                          ? 'New cost waiting for an answer'
                          : r.added_by_me
                            ? 'Added by you'
                            : `Added by ${friend.name}`}
                </div>
              </div>
              {r.kind === 'dare' ? (
                <button type="button" className="pill-btn pill-coral" onClick={() => setDare(r)}>
                  Write one
                </button>
              ) : (
                <>
                  {r.kind === 'custom' && !r.pending && (
                    <button type="button" className="icon-btn" aria-label={`Change or remove ${r.name}`} onClick={() => setEditing(r)}>
                      <MoreIcon />
                    </button>
                  )}
                  <button
                    type="button"
                    className="pill-btn pill-marigold"
                    disabled={busy === r.id || r.pending === 'remove'}
                    onClick={(e) => redeem(r, e)}
                    aria-label={`Redeem ${r.name} for ${r.cost} credits`}
                  >
                    {r.cost} · Redeem
                  </button>
                </>
              )}
            </div>
          ))}
          {mine.map((q) => (
            <div key={q.id} className="reward-row pending">
              <div className="grow">
                <div className="row-title">{requestTitle(q)}</div>
                <div className="row-sub">Waiting for {friend.name} to approve</div>
              </div>
              <span className="pending-label">Pending</span>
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

      <AddRewardSheet
        open={adding}
        friend={friend}
        onClose={() => setAdding(false)}
        onAdd={async (name, cost) => {
          if (await act(() => api.proposeReward(friend.id, name, cost), 'success')) setAdding(false)
        }}
      />
      <EditRewardSheet
        reward={editing}
        friend={friend}
        onClose={() => setEditing(null)}
        onChange={async (cost) => {
          if (await act(() => api.changeReward(editing.id, cost))) setEditing(null)
        }}
        onRemove={async () => {
          if (await act(() => api.removeReward(editing.id))) setEditing(null)
        }}
      />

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
  const ok = note.trim().length > 0 && n >= 20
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
          <span className="field-label">Cost in credits, at least 20 (they can skip by paying half)</span>
          <input className="input" type="number" inputMode="numeric" min={20} max={10000} value={cost} onChange={(e) => setCost(e.target.value)} style={{ maxWidth: 160 }} />
        </label>
        {n > credits && <p className="fact-warn">{lines.notEnough}</p>}
        <Button block type="submit" disabled={!ok || busy}>
          {busy ? 'Sending…' : `Send dare · ${n} credits`}
        </Button>
      </form>
    </Sheet>
  )
}

function requestTitle(q) {
  if (q.type === 'change') return `${q.name}: ${q.old_cost} → ${q.cost}`
  if (q.type === 'remove') return `Remove ${q.name}`
  return `${q.name} · ${q.cost}`
}

function AddRewardSheet({ open, friend, onClose, onAdd }) {
  const [name, setName] = useState('')
  const [cost, setCost] = useState(30)
  const [busy, setBusy] = useState(false)
  const n = Number(cost) || 0
  const ok = name.trim().length > 0 && n >= 20
  return (
    <Sheet open={open} onClose={onClose} title="Add a reward">
      <form
        className="stack"
        onSubmit={async (e) => {
          e.preventDefault()
          if (!ok) return
          setBusy(true)
          await onAdd(name.trim(), n)
          setBusy(false)
          setName('')
        }}
      >
        <label className="field">
          <span className="field-label">Reward</span>
          <input className="input" maxLength={30} value={name} placeholder="Samosa run" onChange={(e) => setName(e.target.value)} />
        </label>
        <label className="field">
          <span className="field-label">Cost in credits, at least 20 (about 6 wins)</span>
          <input className="input" type="number" inputMode="numeric" min={20} value={cost} onChange={(e) => setCost(e.target.value)} style={{ maxWidth: 160 }} />
        </label>
        <p className="muted small">{friend?.name || 'Your dost'} approves it first. Then either of you can redeem it.</p>
        <Button block type="submit" disabled={!ok || busy}>
          {busy ? 'Sending…' : `Ask ${friend?.name || 'dost'}`}
        </Button>
      </form>
    </Sheet>
  )
}

function EditRewardSheet({ reward, friend, onClose, onChange, onRemove }) {
  const [cost, setCost] = useState('')
  useEffect(() => setCost(reward ? String(reward.cost) : ''), [reward])
  const n = Number(cost) || 0
  return (
    <Sheet open={!!reward} onClose={onClose} title={reward?.name || ''}>
      <form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault()
          if (n >= 20 && n !== reward.cost) onChange(n)
        }}
      >
        <label className="field">
          <span className="field-label">New cost in credits</span>
          <input className="input" type="number" inputMode="numeric" min={20} value={cost} onChange={(e) => setCost(e.target.value)} style={{ maxWidth: 160 }} />
        </label>
        <Button block type="submit" disabled={n < 1 || n === reward?.cost}>
          Ask to change the cost
        </Button>
        <button type="button" className="btn btn-link btn-block" style={{ color: 'var(--danger)' }} onClick={onRemove}>
          Ask to remove this reward
        </button>
        <p className="muted small">{friend?.name || 'Your dost'} has to agree before anything changes.</p>
      </form>
    </Sheet>
  )
}

// ScoreLine: the head-to-head score with the picked dost, linking to
// their page.
function ScoreLine({ friend }) {
  const [score, setScore] = useState(null)
  useEffect(() => {
    api
      .stats(friend.id)
      .then((r) => setScore(r.stats.total))
      .catch(() => setScore(null))
  }, [friend.id])
  if (!score) return null
  return (
    <Link to={`/dost/${friend.id}`} className="score-link">
      <Avatar person={friend} size="xs" />
      {score.played ? `Aap ${score.me} – ${score.friend} ${friend.name}` : `No games with ${friend.name} yet`}
      <span className="muted">See the score →</span>
    </Link>
  )
}
