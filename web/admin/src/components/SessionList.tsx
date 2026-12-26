import { time, type Session } from '../api'
import { Badge } from './ui'

export function SessionList({ sessions, onRevoke }: { sessions: Session[]; onRevoke?: (id: string) => void }) {
  if (sessions.length === 0) return <p className="muted">No active sessions.</p>
  return (
    <ul className="list">
      {sessions.map((s) => (
        <li key={s.id} className="row between">
          <div>
            <div>{s.user_agent || 'Unknown device'} {s.current && <Badge tone="ok">This device</Badge>}</div>
            <div className="muted">{s.ip} · signed in {time(s.created_at)} · last used {time(s.last_used_at)}</div>
          </div>
          {onRevoke && !s.current && <button className="button" onClick={() => onRevoke(s.id)}>Sign out</button>}
        </li>
      ))}
    </ul>
  )
}
