import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine } from '../voice.js'
import { useAuth } from '../App.jsx'
import { REASONS, ago } from '../format.js'
import { Avatar, feedback, setSoundOn, soundOn } from '../kit/index.js'

// Profile: who you are, your credit history, sound, log out.
export default function Profile() {
  const { me, setMe } = useAuth()
  const navigate = useNavigate()
  const [error, setError] = useState('')
  const [sound, setSound] = useState(soundOn())
  const [history, setHistory] = useState(null)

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
        <Avatar person={me} size="lg" />
        <div>
          <div className="row-title" style={{ fontSize: 20 }}>
            {me.name}
          </div>
          <div className="muted">{me.credits} credits</div>
        </div>
      </section>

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
