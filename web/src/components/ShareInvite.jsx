import { useState } from 'react'
import { useAuth } from '../App.jsx'
import { inviteMessage, telegramURL, whatsappURL } from '../share.js'

// ShareInvite: send an invite link with the full Dost message on
// WhatsApp or Telegram, copy it, or use the phone's share sheet.
export default function ShareInvite({ url, game }) {
  const { me } = useAuth()
  const [copied, setCopied] = useState('')
  const msg = { from: me?.name || 'Your dost', game: game?.name || 'a game', url }
  const full = inviteMessage(msg)

  function open(link) {
    window.open(link, '_blank', 'noopener')
  }
  async function copy(what, text) {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(what)
    } catch {
      setCopied('')
    }
  }
  async function more() {
    try {
      await navigator.share({ title: 'Dost', text: full })
    } catch {
      // Share sheet closed.
    }
  }

  return (
    <div className="share-invite">
      <div className="share-buttons">
        <button type="button" className="share-btn share-wa" onClick={() => open(whatsappURL(full))}>
          <WhatsAppIcon />
          WhatsApp
        </button>
        <button type="button" className="share-btn share-tg" onClick={() => open(telegramURL(url, inviteMessage({ ...msg, withLink: false })))}>
          <TelegramIcon />
          Telegram
        </button>
      </div>
      <div className="row" style={{ gap: 8, flexWrap: 'wrap' }}>
        <button type="button" className="pill-btn pill-ink" onClick={() => copy('msg', full)}>
          {copied === 'msg' ? 'Message copied!' : 'Copy message'}
        </button>
        <button type="button" className="pill-btn" onClick={() => copy('link', url)}>
          {copied === 'link' ? 'Link copied!' : 'Copy link only'}
        </button>
        {typeof navigator !== 'undefined' && navigator.share && (
          <button type="button" className="pill-btn" onClick={more}>
            More…
          </button>
        )}
      </div>
      <details className="share-preview">
        <summary>See the message</summary>
        <p>{full}</p>
      </details>
    </div>
  )
}

function WhatsAppIcon() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M12 2a10 10 0 0 0-8.6 15.1L2 22l5-1.3A10 10 0 1 0 12 2zm0 18.2a8.2 8.2 0 0 1-4.2-1.2l-.3-.2-3 .8.8-2.9-.2-.3A8.2 8.2 0 1 1 12 20.2zm4.5-6.1c-.2-.1-1.5-.7-1.7-.8-.2-.1-.4-.1-.6.1l-.8 1c-.1.2-.3.2-.5.1a6.7 6.7 0 0 1-3.3-2.9c-.3-.4.2-.4.7-1.4.1-.2 0-.3 0-.4l-.8-1.8c-.2-.5-.4-.4-.6-.4h-.5a1 1 0 0 0-.7.3 3 3 0 0 0-.9 2.2 5.2 5.2 0 0 0 1.1 2.7 11.8 11.8 0 0 0 4.5 4c1.7.7 2.3.8 3.2.6.5-.1 1.5-.6 1.7-1.2.2-.6.2-1.1.1-1.2l-.4-.2z"
      />
    </svg>
  )
}

function TelegramIcon() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M21.9 4.3 18.7 19.4c-.2 1-.9 1.3-1.7.8l-4.8-3.5-2.3 2.2c-.3.3-.5.5-1 .5l.3-4.9 8.9-8c.4-.3-.1-.5-.6-.2l-11 6.9-4.7-1.5c-1-.3-1-1 .2-1.5L20.5 3c.9-.3 1.6.2 1.4 1.3z"
      />
    </svg>
  )
}
