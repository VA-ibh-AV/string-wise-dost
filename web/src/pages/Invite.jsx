import Logo from '../kit/Logo.jsx'
import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine } from '../voice.js'
import { useAuth } from '../App.jsx'
import { Avatar, Button } from '../kit/index.js'
import { gameBySlug } from '../games.jsx'
import { AvatarPicker, NameField, PinField } from '../components/Fields.jsx'

// Invite welcome: "X invited you to Dost", then name, PIN and avatar.
// When the invite carries a challenge, signup opens it straight away.
export default function Invite() {
  const { code } = useParams()
  const { me, refresh } = useAuth()
  const navigate = useNavigate()

  const [from, setFrom] = useState(null)
  const [loadError, setLoadError] = useState('')
  const [name, setName] = useState('')
  const [pin, setPin] = useState('')
  const [avatar, setAvatar] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api
      .checkInvite(code)
      .then((res) => setFrom(res.from))
      .catch((err) => setLoadError(errorLine(err)))
  }, [code])

  async function submit(e) {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      const res = await api.signup({ name, pin, avatar, code })
      await refresh()
      navigate(res.challenge_id ? `/c/${res.challenge_id}` : '/', { replace: true })
    } catch (err) {
      setError(errorLine(err))
    } finally {
      setBusy(false)
    }
  }

  if (me) {
    return (
      <main className="auth-screen">
        <div className="auth-card">
          <div className="logo logo-big"><Logo /></div>
          <p className="auth-lead">You are already logged in as {me.name}.</p>
          <p className="muted">This invite is for a new player. Send the link to the friend it was meant for.</p>
          <Link to="/" className="btn btn-primary btn-block">
            Go home
          </Link>
        </div>
      </main>
    )
  }

  return (
    <main className="auth-screen">
      <div className="auth-card">
        <div className="logo logo-big"><Logo /></div>
        {loadError ? (
          <>
            <p className="auth-lead">{loadError}</p>
            <Link to="/login" className="btn btn-soft btn-block">
              I already have an account
            </Link>
          </>
        ) : !from ? (
          <p className="muted" aria-busy="true">
            Checking your invite…
          </p>
        ) : (
          <>
            <div className="invited-by">
              <Avatar person={from} size="lg" />
              <p className="auth-lead">
                <strong>{from.name}</strong> invited you to Dost
                {from.game && gameBySlug[from.game] && <> and sent you {gameBySlug[from.game].name}!</>}
              </p>
            </div>
            <form onSubmit={submit} className="stack">
              <NameField value={name} onChange={setName} autoFocus />
              <PinField value={pin} onChange={setPin} label="Choose a 4-digit PIN" isNew />
              <AvatarPicker value={avatar} onChange={setAvatar} />
              {error && (
                <p className="form-error" role="alert">
                  {error}
                </p>
              )}
              <Button type="submit" block disabled={busy || pin.length !== 4 || !name.trim()}>
                {busy ? 'Joining…' : 'Join Dost'}
              </Button>
            </form>
          </>
        )}
      </div>
    </main>
  )
}
