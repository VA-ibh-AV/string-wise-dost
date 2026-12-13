import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine } from '../voice.js'
import { useAuth } from '../App.jsx'
import { REASONS, ago } from '../format.js'
import { Avatar, Button, Sheet, feedback, setSoundOn, soundOn } from '../kit/index.js'
import { AvatarPicker } from '../components/Fields.jsx'
import { permission, pushSupported, subscribe, unsubscribe } from '../push.js'

// Profile: who you are, your credit history, sound, log out.
export default function Profile() {
  const { me, setMe } = useAuth()
  const navigate = useNavigate()
  const [error, setError] = useState('')
  const [sound, setSound] = useState(soundOn())
  const [history, setHistory] = useState(null)
  const [picking, setPicking] = useState(false)

  useEffect(() => {
    api
      .history()
      .then((r) => setHistory(r.history))
      .catch(() => setHistory([]))
  }, [])

  async function logout() {
    try {
      await api.logout()
      setMe(null)
      navigate('/login', { replace: true })
    } catch (err) {
      setError(errorLine(err))
    }
  }

  function toggleSound(on) {
    setSoundOn(on)
    setSound(on)
    if (on) feedback('success')
  }

  return (
    <main className="page page-narrow">
      <header className="page-header">
        <h1 className="h-page">Profile</h1>
      </header>

      <section className="card row" style={{ padding: 16, gap: 16 }}>
        <button type="button" className="avatar-edit" aria-label="Change avatar" onClick={() => setPicking(true)}>
          <Avatar person={me} size="lg" />
          <span className="avatar-edit-badge" aria-hidden="true">
            ✏️
          </span>
        </button>
        <div>
          <div className="row-title" style={{ fontSize: 20 }}>
            {me.name}
          </div>
          <div className="muted">{me.credits} credits</div>
        </div>
      </section>
      <AvatarSheet open={picking} me={me} onClose={() => setPicking(false)} onSaved={(m) => (setMe(m), setPicking(false))} />

      <section className="card" style={{ padding: '4px 16px' }}>
        <label className="toggle-row">
          <span>
            <span className="row-title block">Sound</span>
            <span className="row-sub block">Off by default for the office. The phone vibrates instead.</span>
          </span>
          <input type="checkbox" className="switch" checked={sound} onChange={(e) => toggleSound(e.target.checked)} />
        </label>
      </section>

      <section className="section">
        <button type="button" className="card toggle-row" style={{ width: '100%', border: 0, textAlign: 'left', padding: '12px 16px', cursor: 'pointer' }} onClick={() => navigate('/profile?tutorial=1')}>
          <span>
            <span className="row-title block">Replay tutorial</span>
            <span className="row-sub block">The 6-screen tour of Dost</span>
          </span>
          <span aria-hidden="true">›</span>
        </button>
        <button type="button" className="card toggle-row" style={{ width: '100%', border: 0, textAlign: 'left', padding: '12px 16px', cursor: 'pointer' }} onClick={() => navigate('/?tour=1')}>
          <span>
            <span className="row-title block">Replay walkthrough</span>
            <span className="row-sub block">Tips on the Home screen: games, feed, credits and rewards</span>
          </span>
          <span aria-hidden="true">›</span>
        </button>
      </section>

      <AlertSettings />

      <section className="section">
        <h2 className="h-section">Credit history</h2>
        <div className="card" style={{ padding: '4px 16px' }}>
          {history && history.length === 0 && <p className="muted small" style={{ padding: '12px 0' }}>No credits yet. Play a game!</p>}
          <ul className="history">
            {history?.map((h) => (
              <li key={h.id}>
                <span>
                  {REASONS[h.reason] || h.reason}
                  <span className="row-sub block">{ago(h.created_at)}</span>
                </span>
                <span className={h.amount >= 0 ? 'plus' : 'minus'}>
                  {h.amount >= 0 ? '+' : ''}
                  {h.amount}
                </span>
              </li>
            ))}
          </ul>
        </div>
      </section>

      {error && <p className="form-error">{error}</p>}
      <button type="button" className="btn btn-soft btn-block" onClick={logout}>
        Log out
      </button>
    </main>
  )
}

const TYPE_LABELS = {
  your_turn: ['Your turn', 'A dost sent a game or made a move'],
  result: ['Results', 'How a game you sent ended'],
  nudge: ['Nudges', 'A dost reminds you to play'],
  dare: ['Dares', 'A dost dared you'],
  approval: ['Rewards to approve', 'A dost wants to add or change a reward'],
  coupon: ['Coupons', 'A dost redeemed a reward you owe'],
  streak: ['Streak reminders', 'At 8 pm, if your streak would break tonight'],
  recap: ['Weekly recap', 'Sunday evening: who won the week'],
}

// AlertSettings: turn alerts on for this phone, choose which ones, and
// test them. Quiet hours are hidden for now.
function AlertSettings() {
  const [s, setS] = useState(null)
  const [perm, setPerm] = useState(permission())
  const [msg, setMsg] = useState('')
  const [help, setHelp] = useState(false)

  useEffect(() => {
    api.notifySettings().then(setS).catch(() => {})
  }, [])

  async function save(next) {
    setS(next)
    setMsg('')
    try {
      await api.saveNotifySettings({ off: next.off, quiet_start: next.quiet_start, quiet_end: next.quiet_end, weekends: next.weekends })
      setS(await api.notifySettings())
    } catch (err) {
      setMsg(errorLine(err))
    }
  }

  async function turnOn() {
    setMsg('')
    try {
      const r = await subscribe()
      setPerm(r)
      if (r === 'granted') {
        feedback('success')
        setS(await api.notifySettings())
      }
    } catch (err) {
      setMsg(errorLine(err))
    }
  }

  async function test() {
    setMsg('')
    try {
      const r = await api.pushTest()
      setMsg(r.devices ? `Sent to ${r.devices} ${r.devices === 1 ? 'device' : 'devices'}. Check your phone!` : 'No devices with alerts on yet.')
    } catch (err) {
      setMsg(errorLine(err))
    }
  }

  if (!s) return null
  return (
    <section className="section">
      <h2 className="h-section">Alerts</h2>
      <div className="card stack" style={{ padding: '12px 16px', gap: 4 }}>
        {!s.enabled ? (
          <p className="muted small">Alerts are not set up on the server yet.</p>
        ) : !pushSupported() ? (
          <p className="muted small">This browser cannot show alerts. On Android, open Dost in Chrome.</p>
        ) : perm === 'denied' ? (
          <p className="muted small">Alerts are blocked for Dost. Allow them in Chrome: tap the lock icon next to the address, then Notifications.</p>
        ) : perm !== 'granted' ? (
          <button type="button" className="pill-btn pill-ink" style={{ alignSelf: 'flex-start', margin: '6px 0' }} onClick={turnOn}>
            Turn on alerts on this phone
          </button>
        ) : (
          <div className="row" style={{ justifyContent: 'space-between', minHeight: 48 }}>
            <span className="row-sub">On for this phone · {s.devices} {s.devices === 1 ? 'device' : 'devices'} in all</span>
            <span className="row">
              <button type="button" className="chip-btn" onClick={test}>
                Send a test
              </button>
              <button
                type="button"
                className="chip-btn"
                onClick={async () => {
                  await unsubscribe()
                  setPerm('default')
                  setS(await api.notifySettings())
                }}
              >
                Turn off
              </button>
            </span>
          </div>
        )}
        {msg && <p className="muted small">{msg}</p>}
        {s.types.map((t) => (
          <label key={t} className="toggle-row">
            <span>
              <span className="row-title block">{TYPE_LABELS[t]?.[0] || t}</span>
              <span className="row-sub block">{TYPE_LABELS[t]?.[1]}</span>
            </span>
            <input
              type="checkbox"
              className="switch"
              checked={!s.off[t]}
              onChange={(e) => save({ ...s, off: { ...s.off, [t]: !e.target.checked } })}
            />
          </label>
        ))}


        <button type="button" className="btn btn-link" style={{ alignSelf: 'flex-start', padding: 0 }} onClick={() => setHelp((h) => !h)}>
          Alerts late or missing?
        </button>
        {help && (
          <ul className="help-list">
            <li>Xiaomi, Oppo, Vivo, Realme: open Settings, Apps, Chrome, Battery, and choose No restrictions. Also turn on Autostart for Chrome.</li>
            <li>Check that Chrome itself may show notifications: Settings, Apps, Chrome, Notifications.</li>
            <li>Install Dost: in Chrome, tap the menu, then Add to Home screen or Install app.</li>
          </ul>
        )}
      </div>
    </section>
  )
}

// AvatarSheet: pick a new emoji avatar.
function AvatarSheet({ open, me, onClose, onSaved }) {
  const [avatar, setAvatar] = useState(me.avatar || '')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  useEffect(() => {
    if (open) setAvatar(me.avatar || '')
  }, [open, me.avatar])
  async function save() {
    setBusy(true)
    setError('')
    try {
      onSaved(await api.setAvatar(avatar))
      feedback('success')
    } catch (err) {
      setError(errorLine(err))
    } finally {
      setBusy(false)
    }
  }
  return (
    <Sheet open={open} onClose={onClose} title="Change avatar">
      <div className="stack">
        <div className="row" style={{ gap: 12 }}>
          <Avatar person={{ ...me, avatar }} size="lg" />
          <span className="muted small">{avatar ? 'Looking good!' : 'No emoji: your initials show.'}</span>
        </div>
        <AvatarPicker value={avatar} onChange={setAvatar} label="Tap one (tap again for initials)" />
        {error && <p className="form-error">{error}</p>}
        <Button block onClick={save} disabled={busy || avatar === (me.avatar || '')}>
          {busy ? 'Saving…' : 'Save avatar'}
        </Button>
      </div>
    </Sheet>
  )
}
