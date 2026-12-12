import { useState } from 'react'
import { useData } from '../data.jsx'
import { cardDismissed, dismissCard, permission, subscribe } from '../push.js'
import { errorLine } from '../voice.js'
import { feedback } from '../kit/index.js'
import { BellIcon } from './Icons.jsx'

// AllowAlerts: the "Want to know when your dost replies?" card from the
// Inbox mockup. Shown after you have sent a challenge, until you allow
// alerts or tap "Not now".
export default function AllowAlerts() {
  const { inbox } = useData()
  const [state, setState] = useState(permission())
  const [hidden, setHidden] = useState(cardDismissed())
  const [error, setError] = useState('')
  const sentOne = inbox && [...inbox.waiting, ...inbox.done].some((c) => c.mine)
  if (hidden || state !== 'default' || !sentOne) return null

  async function allow() {
    setError('')
    try {
      const r = await subscribe()
      setState(r)
      if (r === 'granted') feedback('success')
    } catch (e) {
      setError(errorLine(e))
    }
  }

  return (
    <section className="alerts-card">
      <span className="alerts-bell" aria-hidden="true">
        <BellIcon />
      </span>
      <div className="stack" style={{ gap: 8, flex: 1 }}>
        <div>
          <div className="row-title">Want to know when your dost replies?</div>
          <div className="row-sub dark">Turn on alerts. You can switch them off anytime in Profile.</div>
        </div>
        {error && <div className="fact-warn">{error}</div>}
        <div className="row">
          <button type="button" className="pill-btn pill-ink" onClick={allow}>
            Allow alerts
          </button>
          <button
            type="button"
            className="btn btn-link"
            style={{ height: 40 }}
            onClick={() => {
              dismissCard()
              setHidden(true)
            }}
          >
            Not now
          </button>
        </div>
      </div>
    </section>
  )
}
