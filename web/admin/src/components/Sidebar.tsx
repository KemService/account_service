import { useEffect, useState } from 'react'
import { ChevronRight, Eye, LogOut, ShieldCheck, type LucideIcon } from 'lucide-react'
import type { Admin } from '../api'
import { Avatar } from './ui'

export type NavGroup = {
  label: string; icon: LucideIcon
  items: { id: string; label: string; icon: LucideIcon }[]
}

const storageKey = 'sidebar.closed'

function readClosed(): string[] {
  try {
    const value = JSON.parse(localStorage.getItem(storageKey) ?? '[]')
    return Array.isArray(value) ? value : []
  } catch {
    return []
  }
}

export function Sidebar({ groups, current, user, onSignOut }: {
  groups: NavGroup[]; current: string; user: Admin; onSignOut: () => void
}) {
  const [closed, setClosed] = useState(readClosed)
  const activeGroup = groups.find((g) => g.items.some((i) => i.id === current))?.label

  useEffect(() => localStorage.setItem(storageKey, JSON.stringify(closed)), [closed])
  // Vào trang bằng URL thì mở nhóm chứa nó.
  useEffect(() => setClosed((c) => c.filter((label) => label !== activeGroup)), [current, activeGroup])

  const toggle = (label: string) =>
    setClosed((c) => (c.includes(label) ? c.filter((l) => l !== label) : [...c, label]))

  return (
    <aside className="sidebar">
      <div className="brand">
        <span className="logo"><ShieldCheck size={20} /></span>
        <strong>Account Admin</strong>
      </div>
      <nav>
        {groups.map(({ label, icon: GroupIcon, items }) => {
          const open = !closed.includes(label)
          return (
            <div key={label} className={open ? 'nav-group open' : 'nav-group'}>
              <button type="button" className="group-head" aria-expanded={open} onClick={() => toggle(label)}>
                <GroupIcon size={16} />
                <span>{label}</span>
                <ChevronRight size={14} className="chevron" />
              </button>
              <div className="group-items">
                {items.map(({ id, label: text, icon: Icon }) => (
                  <a key={id} href={'#' + id} title={text} aria-current={id === current ? 'page' : undefined}>
                    <Icon size={18} />
                    <span>{text}</span>
                  </a>
                ))}
              </div>
            </div>
          )
        })}
      </nav>
      <div className="sidebar-user">
        {!user.can_write && <span className="read-only" title="Read-only access"><Eye size={14} /><span>Read-only</span></span>}
        <div className="user-row">
          <a href="#profile" title="My profile">
            <Avatar name={user.username} />
            <span>{user.username}</span>
          </a>
          <button type="button" className="icon-button" aria-label="Sign out" title="Sign out" onClick={onSignOut}>
            <LogOut size={18} />
          </button>
        </div>
      </div>
    </aside>
  )
}
