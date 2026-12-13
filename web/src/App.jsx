import DostPage from './pages/DostPage.jsx'
import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import { Navigate, Outlet, Route, Routes, useLocation, useNavigationType, useSearchParams } from 'react-router-dom'
import { api } from './api.js'
import { lines } from './voice.js'
import Layout from './components/Layout.jsx'
import Login from './pages/Login.jsx'
import Invite from './pages/Invite.jsx'
import Home from './pages/Home.jsx'
import Inbox from './pages/Inbox.jsx'
import Rewards from './pages/Rewards.jsx'
import Profile from './pages/Profile.jsx'
import Packs, { NewPack, PackPage } from './pages/Packs.jsx'
import Tutorial from './tutorial/Tutorial.jsx'
import { useSeen } from './tutorial/seen.js'
import PickFriend from './pages/PickFriend.jsx'
import PickGame from './pages/PickGame.jsx'
import NewChallenge from './pages/NewChallenge.jsx'
import Challenge from './pages/Challenge.jsx'
import { DataProvider } from './data.jsx'

const AuthContext = createContext(null)

// useAuth gives { me, refresh, setMe }. me is null when logged out.
export const useAuth = () => useContext(AuthContext)

export default function App() {
  // undefined = still loading, null = logged out, object = logged in.
  const [me, setMe] = useState(undefined)
  const [loadError, setLoadError] = useState(false)

  const refresh = useCallback(async () => {
    try {
      setMe(await api.me())
      setLoadError(false)
    } catch (err) {
      if (err.status === 401) setMe(null)
      else setLoadError(true)
    }
  }, [])

  useEffect(() => {
    refresh()
  }, [refresh])

  if (loadError && me === undefined) {
    return (
      <main className="center-screen">
        <p>{lines.somethingBroke}</p>
        <button className="btn btn-primary" onClick={refresh}>
          Try again
        </button>
      </main>
    )
  }
  if (me === undefined) return <main className="center-screen" aria-busy="true" />

  return (
    <AuthContext.Provider value={{ me, setMe, refresh }}>
      <ScrollToTop />
      <Routes>
        <Route path="/login" element={me ? <Navigate to="/" replace /> : <Login />} />
        <Route path="/i/:code" element={<Invite />} />
        <Route element={<RequireLogin />}>
          <Route element={<Layout />}>
            <Route index element={<Home />} />
            <Route path="inbox" element={<Inbox />} />
            <Route path="rewards" element={<Rewards />} />
            <Route path="packs" element={<Packs />} />
            <Route path="profile" element={<Profile />} />
          </Route>
          <Route element={<Layout tabs={false} />}>
            <Route path="play" element={<PickFriend />} />
            <Route path="play/game" element={<PickGame />} />
            <Route path="new/:game" element={<NewChallenge />} />
            <Route path="c/:id" element={<Challenge />} />
            <Route path="packs/new" element={<NewPack />} />
            <Route path="packs/:id" element={<PackPage />} />
            <Route path="dost/:id" element={<DostPage />} />
          </Route>
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </AuthContext.Provider>
  )
}

function RequireLogin() {
  const { me } = useAuth()
  const location = useLocation()
  const [params, setParams] = useSearchParams()
  const { markSeen } = useSeen()
  if (!me) return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />
  // First visit: the tutorial plays over whatever screen opened (for an
  // invite with a challenge, that challenge shows after it). Profile's
  // "Replay tutorial" opens it with ?tutorial=1.
  const replay = params.get('tutorial') === '1'
  const showTutorial = !me.tutorial_done || replay
  return (
    <DataProvider>
      <Outlet />
      {showTutorial && (
        <Tutorial
          onDone={() => {
            markSeen('tutorial')
            if (replay) {
              params.delete('tutorial')
              setParams(params, { replace: true })
            }
          }}
        />
      )}
    </DataProvider>
  )
}

// ScrollToTop starts every newly opened page at the top (a link or button
// keeps the old scroll position otherwise, like the result screen's
// rematch button opening the game picker scrolled down). Going back
// leaves the position alone, and so do changes to the query only.
function ScrollToTop() {
  const { pathname } = useLocation()
  const type = useNavigationType()
  useEffect(() => {
    if (type !== 'POP') window.scrollTo(0, 0)
  }, [pathname, type])
  return null
}
