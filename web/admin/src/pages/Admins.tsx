import { useState } from 'react'
import { api, time, type Admin, type List } from '../api'
import { Badge, Card, Pager, Switch, useAction, useLoad } from '../components/ui'

const tones = { pending: 'warn', active: 'ok', disabled: 'bad' } as const

export function Admins() {
  const [page, setPage] = useState(1)
  const admins = useLoad(() => api<List<Admin>>('GET', `/admins?page=${page}`), [page])
  const action = useAction()
  const act = (method: string, path: string, body?: unknown) =>
    void action.run(() => api(method, path, body)).then(admins.reload)

  return (
    <>
      <h1>Admins</h1>
      {admins.status}
      {action.status}
      {admins.data?.items.map((u) => (
        <Card key={u.id} title={u.username} open={u.status === 'pending'}
          meta={<>{u.display_name} {u.is_root && <Badge>Root</Badge>} <Badge tone={tones[u.status]}>{u.status}</Badge></>}>
          <p className="muted">{u.email || 'No email'} · created {time(u.created_at)} · last sign-in {time(u.last_login_at)}</p>
          {u.is_root ? <p className="muted">The root account cannot be changed.</p> : u.status === 'pending' ? (
            <div className="row">
              <button className="button primary" disabled={action.busy} onClick={() => act('POST', `/admins/${u.id}/approve`)}>Approve</button>
              <button className="button danger" disabled={action.busy}
                onClick={() => confirm(`Reject and delete "${u.username}"?`) && act('POST', `/admins/${u.id}/reject`)}>Reject</button>
            </div>
          ) : (
            <>
              <Switch label="Account enabled" checked={u.status === 'active'} disabled={action.busy}
                onChange={(on) => act('POST', `/admins/${u.id}/${on ? 'enable' : 'disable'}`)} />
              <Switch label="Can make changes" checked={u.can_write} disabled={action.busy}
                onChange={(can_write) => act('PATCH', `/admins/${u.id}/permissions`, { can_write })} />
            </>
          )}
        </Card>
      ))}
      {admins.data && <Pager page={page} size={admins.data.page_size} total={admins.data.total} onPage={setPage} />}
    </>
  )
}
