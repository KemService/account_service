import { StrictMode, useCallback, useEffect, useState, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import {
  Archive, Ban, Boxes, Clock, Database, Gamepad2, KeyRound, KeySquare, Link, LogIn, LogOut, Mail, MonitorSmartphone, RefreshCw, ScrollText, Settings, ShieldCheck, SlidersHorizontal,
  UserCog, UserRound, Users, type LucideIcon,
} from 'lucide-react'
import { api, type Admin } from './api'
import { Sidebar, type NavGroup } from './components/Sidebar'
import { Loading } from './components/ui'
import { MySessions, Password, Profile } from './pages/Account'
import { Admins } from './pages/Admins'
import { ApiUrls } from './pages/ApiUrls'
import { ArchivedAccounts } from './pages/ArchivedAccounts'
import { Audit } from './pages/Audit'
import { AuthPage } from './pages/Auth'
import { Bans } from './pages/Bans'
import { ConfigPage } from './pages/Config'
import { EmailPage } from './pages/Email'
import { GameDataPage } from './pages/GameData'
import { Games } from './pages/Games'
import { Players } from './pages/Players'
import { ServiceKeys } from './pages/ServiceKeys'
import { SocialLogin } from './pages/SocialLogin'
import './styles.css'

function useHash() {
  const [hash, setHash] = useState(location.hash.slice(1))
  useEffect(() => {
    const update = () => setHash(location.hash.slice(1))
    addEventListener('hashchange', update)
    return () => removeEventListener('hashchange', update)
  }, [])
  return hash
}

type Page = { id: string; label: string; icon: LucideIcon; view: ReactNode }

function App() {
  // undefined: đang tải; null: chưa đăng nhập.
  const [user, setUser] = useState<Admin | null>()
  const route = useHash()
  const refresh = useCallback(() => api<Admin>('GET', '/auth/me').then(setUser, () => setUser(null)), [])

  useEffect(() => {
    void refresh()
    const signedOut = () => setUser(null)
    addEventListener('signed-out', signedOut)
    return () => removeEventListener('signed-out', signedOut)
  }, [refresh])

  if (user === undefined) return <main className="auth"><Loading /></main>
  if (user === null) return <AuthPage onSignedIn={setUser} />

  const signOut = () => void api('POST', '/auth/logout').finally(() => setUser(null))

  if (user.status !== 'active') {
    return (
      <main className="auth">
        <div className="panel center">
          <span className="logo warn"><Clock size={24} /></span>
          <h2>Waiting for approval</h2>
          <p>Your account <strong>{user.username}</strong> must be approved by the root admin.</p>
          <div className="row">
            <button className="button primary" onClick={() => void refresh()}><RefreshCw size={16} />Check again</button>
            <button className="button" onClick={signOut}><LogOut size={16} />Sign out</button>
          </div>
        </div>
      </main>
    )
  }

  // Menu chỉ để tiện dùng; quyền thật do API kiểm tra.
  const groups: (Omit<NavGroup, 'items'> & { items: Page[] })[] = [
    {
      label: 'Management', icon: Boxes, items: [
        { id: 'players', label: 'Players', icon: Users, view: <Players canWrite={user.can_write} /> },
        { id: 'archived', label: 'Archived accounts', icon: Archive, view: <ArchivedAccounts canWrite={user.can_write} /> },
        { id: 'bans', label: 'Bans', icon: Ban, view: <Bans canWrite={user.can_write} /> },
        { id: 'game-data', label: 'Game data', icon: Database, view: <GameDataPage canWrite={user.can_write} /> },
        { id: 'games', label: 'Games', icon: Gamepad2, view: <Games canWrite={user.can_write} /> },
        ...(user.can_manage_keys ? [{ id: 'service-keys', label: 'Service keys', icon: KeySquare, view: <ServiceKeys /> }] : []),
      ],
    },
    {
      label: 'Administration', icon: Settings, items: [
        ...(user.is_root ? [{ id: 'admins', label: 'Admins', icon: ShieldCheck, view: <Admins /> }] : []),
        ...(user.can_manage_keys ? [{ id: 'social-login', label: 'Social login', icon: LogIn, view: <SocialLogin /> }] : []),
        ...(user.can_manage_keys ? [{ id: 'email', label: 'Email', icon: Mail, view: <EmailPage /> }] : []),
        ...(user.can_manage_keys ? [{ id: 'config', label: 'Config', icon: SlidersHorizontal, view: <ConfigPage /> }] : []),
        { id: 'api-urls', label: 'API URLs', icon: Link, view: <ApiUrls /> },
        { id: 'audit', label: 'Audit log', icon: ScrollText, view: <Audit /> },
      ],
    },
    {
      label: 'My account', icon: UserCog, items: [
        { id: 'profile', label: 'Profile', icon: UserRound, view: <Profile user={user} onChange={setUser} /> },
        { id: 'password', label: 'Change password', icon: KeyRound, view: <Password /> },
        { id: 'sessions', label: 'Sessions', icon: MonitorSmartphone, view: <MySessions /> },
      ],
    },
  ]
  const pages = groups.flatMap((g) => g.items)
  // #account là địa chỉ cũ của trang hồ sơ.
  const wanted = route === 'account' ? 'profile' : route
  const current = pages.find((p) => p.id === wanted) ?? pages[0]

  return (
    <div className="layout">
      <Sidebar groups={groups} current={current.id} user={user} onSignOut={signOut} />
      <main className="content">{current.view}</main>
    </div>
  )
}

createRoot(document.getElementById('root')!).render(<StrictMode><App /></StrictMode>)
