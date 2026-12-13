// Small fetch wrapper for the Go API. Errors come back as ApiError with
// the server's stable error code (see voice.js for the friendly lines).

export class ApiError extends Error {
  constructor(status, code, data) {
    super(code)
    this.status = status
    this.code = code
    this.data = data
  }
}

async function request(method, path, body) {
  let res
  try {
    res = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
  } catch {
    throw new ApiError(0, 'network_error', {})
  }
  if (res.status === 204) return null
  let data = {}
  try {
    data = await res.json()
  } catch {
    // Non-JSON reply, for example from nginx when the app is restarting.
  }
  if (!res.ok) throw new ApiError(res.status, data.error || 'server_error', data)
  return data
}

export const api = {
  me: () => request('GET', '/api/me'),
  login: (name, pin) => request('POST', '/api/login', { name, pin }),
  logout: () => request('POST', '/api/logout'),
  signup: (body) => request('POST', '/api/signup', body),
  checkInvite: (code) => request('GET', `/api/invites/${encodeURIComponent(code)}`),
  createInvite: () => request('POST', '/api/invites'),
  friends: () => request('GET', '/api/friends'),
  markSeen: (body) => request('POST', '/api/me/seen', body),
  setAvatar: (avatar) => request('PUT', '/api/me/avatar', { avatar }),

  inbox: () => request('GET', '/api/inbox'),
  createChallenge: (body) => request('POST', '/api/challenges', body),
  challenge: (id) => request('GET', `/api/challenges/${id}`),
  move: (id, cell) => request('POST', `/api/challenges/${id}/move`, { cell }),
  moveRaw: (id, move) => request('POST', `/api/challenges/${id}/move`, move.cell !== undefined ? { cell: move.cell } : { move }),
  uploadDrawing: async (blob) => {
    const res = await fetch('/api/drawings', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': blob.type }, body: blob }).catch(() => {
      throw new ApiError(0, 'network_error', {})
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new ApiError(res.status, data.error || 'server_error', data)
    return data
  },
  respond: (id, response) => request('POST', `/api/challenges/${id}/respond`, { response }),
  feed: () => request('GET', '/api/feed'),
  react: (id, kind) => request('POST', `/api/moments/${id}/react`, { kind }),
  reactGame: (id, emoji) => request('POST', `/api/challenges/${id}/react`, { emoji }),
  reply: (id, text) => request('POST', `/api/challenges/${id}/replies`, { text }),
  deleteReply: (id, rid) => request('DELETE', `/api/challenges/${id}/replies/${rid}`),
  stats: (friendId) => request('GET', `/api/friends/${friendId}/stats`),

  prompts: (game, friendId, skip = [], pack = 0) => {
    const q = new URLSearchParams({ game })
    if (friendId) q.set('friend', friendId)
    if (pack) q.set('pack', pack)
    skip.forEach((id) => q.append('skip', id))
    return request('GET', `/api/prompts?${q}`)
  },
  proposeReward: (friendId, name, cost) => request('POST', `/api/friends/${friendId}/rewards`, { name, cost }),
  changeReward: (id, cost) => request('POST', `/api/rewards/${id}/change`, { cost }),
  removeReward: (id) => request('POST', `/api/rewards/${id}/remove`),
  approveReward: (id) => request('POST', `/api/rewards/${id}/approve`),
  rejectReward: (id) => request('POST', `/api/rewards/${id}/reject`),

  packs: (friendId, game = '') => request('GET', `/api/friends/${friendId}/packs${game ? `?game=${game}` : ''}`),
  createPack: (friendId, game, theme) => request('POST', `/api/friends/${friendId}/packs`, { game, theme }),
  pack: (id) => request('GET', `/api/packs/${id}`),
  removePackItem: (id, item) => request('POST', `/api/packs/${id}/items/${item}/remove`),
  approvePack: (id) => request('POST', `/api/packs/${id}/approve`),
  rejectPack: (id) => request('POST', `/api/packs/${id}/reject`),

  pushKey: () => request('GET', '/api/push/key'),
  pushSubscribe: (sub) => request('POST', '/api/push/subscribe', sub),
  pushUnsubscribe: (body) => request('DELETE', '/api/push/subscribe', body),
  pushTest: () => request('POST', '/api/push/test'),
  notifySettings: () => request('GET', '/api/me/notifications'),
  saveNotifySettings: (s) => request('PUT', '/api/me/notifications', s),
  nudge: (id) => request('POST', `/api/challenges/${id}/nudge`),

  history: () => request('GET', '/api/credits/history'),
  rewards: (friendId) => request('GET', `/api/friends/${friendId}/rewards`),
  coupons: () => request('GET', '/api/coupons'),
  redeem: (body) => request('POST', '/api/coupons', body),
  couponDone: (id) => request('POST', `/api/coupons/${id}/done`),
  couponSkip: (id) => request('POST', `/api/coupons/${id}/skip`),
}
