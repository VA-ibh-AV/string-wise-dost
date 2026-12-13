import Logo from '../kit/Logo.jsx'
import { Link, NavLink, Outlet } from 'react-router-dom'
import { useAuth } from '../App.jsx'
import { useData } from '../data.jsx'
import { Avatar, CoinLayer } from '../kit/index.js'
import { BackIcon, CloseIcon, GiftIcon, HomeIcon, InboxIcon, InfoIcon, PacksIcon } from './Icons.jsx'

// Layout: the side menu on wide screens and, with tabs, the bottom tab
// bar on phones. Flow screens (make a challenge, answer, result) use
// tabs={false}, as in the mockups.
export default function Layout({ tabs = true }) {
  const { me } = useAuth()
  const { inbox, coupons } = useData()
  const count = (inbox?.your_turn.length || 0) + (inbox?.pack_requests?.length || 0)
  const rewardsCount = (inbox?.reward_requests || []).filter((q) => !q.mine).length + (coupons?.i_owe.length || 0)

  return (
    <div className={`shell${tabs ? '' : ' no-tabs'}`}>
      <nav className="side-menu" aria-label="Main">
        <Link to="/" className="logo" aria-label="Dost home">
          <Logo />
        </Link>
        <NavLink to="/" end className="side-link">
          <HomeIcon size={22} />
          Home
        </NavLink>
        <NavLink to="/inbox" className="side-link" data-tour="nav-inbox">
          <InboxIcon size={22} />
          Inbox
          {count > 0 && <span className="side-count">{count}</span>}
        </NavLink>
        <NavLink to="/rewards" className="side-link" data-tour="nav-rewards">
          <GiftIcon size={22} />
          Rewards
          {rewardsCount > 0 && <span className="side-count">{rewardsCount}</span>}
        </NavLink>
        <NavLink to="/packs" className="side-link">
          <PacksIcon />
          Theme packs
        </NavLink>
        <Link to="/profile" className="side-profile" data-tour="profile">
          <Avatar person={me} size="sm" />
          <span>{me.name}</span>
        </Link>
      </nav>

      <Outlet />

      {tabs && (
        <nav className="tab-bar" aria-label="Main">
          <NavLink to="/" end className="tab">
            <HomeIcon />
            Home
          </NavLink>
          <NavLink to="/inbox" className="tab" data-tour="nav-inbox">
            <InboxIcon />
            {count > 0 ? `Inbox · ${count}` : 'Inbox'}
          </NavLink>
          <NavLink to="/rewards" className="tab" data-tour="nav-rewards">
            <GiftIcon />
            {rewardsCount > 0 ? `Rewards · ${rewardsCount}` : 'Rewards'}
          </NavLink>
        </nav>
      )}

      <CoinLayer />
    </div>
  )
}

// FlowHeader: back (or close) button, title, optional "i" button.
export function FlowHeader({ title, onBack, close, onInfo, infoLabel }) {
  const Icon = close ? CloseIcon : BackIcon
  return (
    <header className="flow-header">
      <button type="button" className="icon-btn" aria-label={close ? 'Close' : 'Back'} onClick={onBack}>
        <Icon />
      </button>
      <div className="flow-title">{title}</div>
      {onInfo && (
        <button type="button" className="icon-btn filled" data-tour="info" aria-label={infoLabel || 'How to play'} onClick={onInfo}>
          <InfoIcon />
        </button>
      )}
    </header>
  )
}
