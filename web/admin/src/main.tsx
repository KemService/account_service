import { StrictMode, useCallback, useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { api, type Admin } from './api'
import { Account, MySessions } from './pages/Account'
import { Admins } from './pages/Admins'
import { Audit } from './pages/Audit'
import { AuthPage } from './pages/Auth'
import { Games } from './pages/Games'
import { Players } from './pages/Players'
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

  if (user === undefined) return <p className="auth muted">Loading…</p>
  if (user === null) return <AuthPage onSignedIn={setUser} />

  const signOut = () => void api('POST', '/auth/logout').finally(() => setUser(null))

  if (user.status !== 'active') {
    return (
      <main className="auth">
        <div className="panel">
          <h2>Waiting for approval</h2>
          <p>Your account <strong>{user.username}</strong> must be approved by the root admin.</p>
          <div className="row">
            <button className="button primary" onClick={() => void refresh()}>Check again</button>
            <button className="button" onClick={signOut}>Sign out</button>
          </div>
        </div>
      </main>
    )
  }

  // Menu chỉ để tiện dùng; quyền thật do API kiểm tra.
  const pages = [
    { id: 'players', label: 'Players', view: <Players canWrite={user.can_write} /> },
    { id: 'games', label: 'Games', view: <Games canWrite={user.can_write} /> },
    ...(user.is_root ? [{ id: 'admins', label: 'Admins', view: <Admins /> }] : []),
    { id: 'audit', label: 'Audit log', view: <Audit /> },
    { id: 'account', label: 'My account', view: <Account user={user} onChange={setUser} /> },
    { id: 'sessions', label: 'Sessions', view: <MySessions /> },
  ]
  const current = pages.find((p) => p.id === route) ?? pages[0]

  return (
    <>
      <header>
        <strong>Account Admin</strong>
        <nav>
          {pages.map((p) => (
            <a key={p.id} href={'#' + p.id} aria-current={p === current ? 'page' : undefined}>{p.label}</a>
          ))}
        </nav>
        <button className="button" onClick={signOut}>Sign out</button>
      </header>
      <main>{current.view}</main>
    </>
  )
}

createRoot(document.getElementById('root')!).render(<StrictMode><App /></StrictMode>)
