// Push alerts in the browser: service worker registration, permission
// and the subscription the server sends alerts to.
import { api } from './api.js'

export const pushSupported = () => 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window

export const permission = () => (pushSupported() ? Notification.permission : 'unsupported')

const DISMISS_KEY = 'dost.alertsCardDismissed'
export const cardDismissed = () => localStorage.getItem(DISMISS_KEY) === '1'
export const dismissCard = () => localStorage.setItem(DISMISS_KEY, '1')

// registerWorker runs once at startup.
export function registerWorker() {
  if (!('serviceWorker' in navigator)) return
  navigator.serviceWorker.register('/sw.js').catch(() => {})
}

function keyBytes(base64) {
  const pad = '='.repeat((4 - (base64.length % 4)) % 4)
  const raw = atob((base64 + pad).replace(/-/g, '+').replace(/_/g, '/'))
  return Uint8Array.from(raw, (c) => c.charCodeAt(0))
}

// subscribe asks for permission (must follow a tap) and saves this
// browser's subscription. Returns the permission result.
export async function subscribe() {
  if (!pushSupported()) return 'unsupported'
  const result = await Notification.requestPermission()
  if (result !== 'granted') return result
  await syncSubscription()
  return result
}

// syncSubscription makes sure the server has this browser's
// subscription when permission is already granted (for example after
// logging in on a phone that allowed alerts before).
export async function syncSubscription() {
  if (permission() !== 'granted') return
  const { key } = await api.pushKey()
  if (!key) return
  const reg = await navigator.serviceWorker.ready
  let sub = await reg.pushManager.getSubscription()
  if (!sub) sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(key) })
  await api.pushSubscribe(sub.toJSON())
}

export async function unsubscribe() {
  if (!pushSupported()) return
  const reg = await navigator.serviceWorker.ready
  const sub = await reg.pushManager.getSubscription()
  if (!sub) return
  await api.pushUnsubscribe({ endpoint: sub.endpoint }).catch(() => {})
  await sub.unsubscribe()
}
