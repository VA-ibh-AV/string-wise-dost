// Dost service worker: shows push alerts and opens the right screen
// when one is tapped. It does no offline caching.

self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  let a = {}
  try {
    a = event.data ? event.data.json() : {}
  } catch {
    a = { title: 'Dost', body: event.data ? event.data.text() : '' }
  }
  event.waitUntil(
    self.registration.showNotification(a.title || 'Dost', {
      body: a.body || '',
      icon: '/icon-192.png',
      badge: '/badge-96.png',
      image: a.image || undefined,
      tag: a.tag || undefined,
      renotify: !!a.tag,
      actions: a.actions || [],
      data: { url: a.url || '/', answer: a.answer || null },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  const n = event.notification
  const { url, answer } = n.data || {}
  n.close()
  if (event.action === 'later') return

  event.waitUntil(
    (async () => {
      let target = url || '/'
      // Would You Rather: a choice button answers straight from the alert.
      if (answer && /^\d$/.test(event.action)) {
        try {
          await fetch(`/api/challenges/${answer.challenge_id}/respond`, {
            method: 'POST',
            credentials: 'include',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ response: Number(event.action) }),
          })
        } catch {
          // Offline: the challenge opens and can be answered there.
        }
      }
      const all = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
      for (const c of all) {
        if (new URL(c.url).origin === self.location.origin) {
          await c.focus()
          try {
            return await c.navigate(target)
          } catch {
            break // not controlled by this worker yet: open a new window
          }
        }
      }
      return self.clients.openWindow(target)
    })(),
  )
})
