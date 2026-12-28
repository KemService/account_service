import { LogOut, Monitor, MonitorSmartphone, Smartphone } from 'lucide-react'
import { time, type Session } from '../api'
import { Badge, EmptyState } from './ui'

const deviceIcon = (agent: string) => (/Android|iPhone|iPad|Mobile/i.test(agent) ? Smartphone : Monitor)

export function SessionList({ sessions, onRevoke }: { sessions: Session[]; onRevoke?: (id: string) => void }) {
  if (sessions.length === 0) return <EmptyState icon={MonitorSmartphone}>No active sessions.</EmptyState>
  return (
    <ul className="list">
      {sessions.map((s) => {
        const Device = deviceIcon(s.user_agent)
        return (
          <li key={s.id} className="row between">
            <span className="avatar"><Device size={16} /></span>
            <div className="grow">
              <div>{s.user_agent || 'Unknown device'} {s.current && <Badge tone="ok">This device</Badge>}</div>
              <div className="muted">{s.ip} · signed in {time(s.created_at)} · last used {time(s.last_used_at)}</div>
            </div>
            {onRevoke && !s.current && (
              <button className="button" onClick={() => onRevoke(s.id)}><LogOut size={16} />Sign out</button>
            )}
          </li>
        )
      })}
    </ul>
  )
}
