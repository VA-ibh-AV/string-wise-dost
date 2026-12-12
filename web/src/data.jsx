import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react'
import { api } from './api.js'
import { useAuth } from './App.jsx'
import { syncSubscription } from './push.js'

const DataContext = createContext(null)

// useData gives { inbox, feed, coupons, refresh }. inbox and feed are
// null until the first load.
export const useData = () => useContext(DataContext)

const POLL_MS = 8000

// DataProvider polls the inbox, feed, coupons and balance every 8 seconds
// while the app is open and visible. Push alerts cover the rest (step 9).
export function DataProvider({ children }) {
  const { refresh: refreshMe } = useAuth()
  const [inbox, setInbox] = useState(null)
  const [feed, setFeed] = useState(null)
  const [coupons, setCoupons] = useState(null)
  const busy = useRef(false)

  const refresh = useCallback(async () => {
    if (busy.current) return
    busy.current = true
    try {
      const [ib, fd, cp] = await Promise.all([api.inbox(), api.feed(), api.coupons(), refreshMe()])
      setInbox(ib)
      setFeed(fd.moments)
      setCoupons(cp)
    } catch {
      // Keep the last good data; the next poll tries again.
    } finally {
      busy.current = false
    }
  }, [refreshMe])

  // A phone that allowed alerts before re-registers after logging in.
  useEffect(() => {
    syncSubscription().catch(() => {})
  }, [])

  useEffect(() => {
    refresh()
    const tick = () => document.visibilityState === 'visible' && refresh()
    const id = setInterval(tick, POLL_MS)
    document.addEventListener('visibilitychange', tick)
    return () => {
      clearInterval(id)
      document.removeEventListener('visibilitychange', tick)
    }
  }, [refresh])

  return <DataContext.Provider value={{ inbox, feed, coupons, refresh }}>{children}</DataContext.Provider>
}
