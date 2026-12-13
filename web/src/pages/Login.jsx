import Logo from '../kit/Logo.jsx'
import { useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { useAuth } from '../App.jsx'
import { Button } from '../kit/index.js'
import { NameField, PinField } from '../components/Fields.jsx'

export default function Login() {
  const { refresh } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [name, setName] = useState('')
  const [pin, setPin] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  async function submit(e) {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      await api.login(name, pin)
      await refresh()
      navigate(location.state?.from || '/', { replace: true })
    } catch (err) {
      setError(errorLine(err))
      setPin('')
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="auth-screen">
      <div className="auth-card">
        <div className="logo logo-big"><Logo /></div>
        <p className="auth-lead">
          {lines.homeGreeting[0]} <br />
          {lines.homeGreeting[1]}
        </p>
        <form onSubmit={submit} className="stack">
          <NameField value={name} onChange={setName} autoFocus />
          <PinField value={pin} onChange={setPin} />
          {error && (
            <p className="form-error" role="alert">
              {error}
            </p>
          )}
          <Button type="submit" block disabled={busy || pin.length !== 4 || !name.trim()}>
            {busy ? 'Checking…' : 'Log in'}
          </Button>
        </form>
        <p className="muted small">New here? Ask a dost for an invite link.</p>
      </div>
    </main>
  )
}
