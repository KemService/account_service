import { useState } from 'react'
import { Check, Crown, KeySquare, Mail, ShieldCheck, UserRound, X } from 'lucide-react'
import { api, time, type Admin } from '../api'
import { FilterButtons, SelectFilter, TextFilter, useFilters } from '../components/filters'
import { Badge, Drawer, Identity, PageHeader, Row, Switch, Table, useAction } from '../components/ui'
import { InfiniteFooter, useInfinite } from '../components/useInfinite'

const tones = { pending: 'warn', active: 'ok', disabled: 'bad' } as const

const status = (u: Admin) => <Badge tone={tones[u.status]}>{u.status}</Badge>
const role = (u: Admin) =>
  u.is_root ? <Badge icon={Crown}>Root</Badge> : (
    <span className="row">
      <span className="muted">{u.can_write ? 'Editor' : 'Read-only'}</span>
      {u.can_manage_keys && <Badge icon={KeySquare}>Keys</Badge>}
    </span>
  )

export function Admins() {
  const filters = useFilters()
  const admins = useInfinite<Admin>(`/admins?${filters.query}`)
  const [selected, setSelected] = useState<Admin>()
  const action = useAction()
  const act = (method: string, path: string, body?: unknown) =>
    action.run(async () => {
      const updated = await api<Admin | null>(method, path, body)
      if (updated?.id) setSelected((s) => (s?.id === updated.id ? updated : s))
    }).then((ok) => { admins.reload(); return ok })
  const current = admins.items.find((u) => u.id === selected?.id) ?? selected

  // Nút duyệt/từ chối dùng chung cho dòng trong bảng và drawer.
  const review = (u: Admin) => (
    <div className="row" onClick={(e) => e.stopPropagation()}>
      <button type="button" className="button primary" disabled={action.busy}
        onClick={() => void act('POST', `/admins/${u.id}/approve`)}><Check size={16} />Approve</button>
      <button type="button" className="button danger" disabled={action.busy}
        onClick={() => {
          if (!confirm(`Reject and delete "${u.username}"?`)) return
          void act('POST', `/admins/${u.id}/reject`).then((ok) => { if (ok) setSelected(undefined) })
        }}><X size={16} />Reject</button>
    </div>
  )

  return (
    <>
      <PageHeader icon={ShieldCheck} title="Admins">
        <FilterButtons filters={filters}>
          {(draft) => (
            <>
              <TextFilter draft={draft} name="user" label="User" icon={UserRound} placeholder="Username or name" />
              <TextFilter draft={draft} name="email" label="Email" icon={Mail} />
              <SelectFilter draft={draft} name="role" label="Role"
                options={[['root', 'Root'], ['editor', 'Editor'], ['readonly', 'Read-only']]} />
              <SelectFilter draft={draft} name="status" label="Status"
                options={[['pending', 'Pending'], ['active', 'Active'], ['disabled', 'Disabled']]} />
            </>
          )}
        </FilterButtons>
      </PageHeader>
      {!current && action.status}
      <Table head={['User', 'Email', 'Role', 'Status', 'Last sign-in', '']}>
        {admins.items.map((u) => (
          <Row key={u.id} onOpen={() => setSelected(u)}>
            <td><Identity name={u.username} sub={u.display_name} /></td>
            <td>{u.email || '—'}</td>
            <td>{role(u)}</td>
            <td>{status(u)}</td>
            <td>{time(u.last_login_at)}</td>
            <td>{u.status === 'pending' && review(u)}</td>
          </Row>
        ))}
      </Table>
      <InfiniteFooter list={admins} empty={filters.active ? 'No admins match this filter.' : 'No admins yet.'} />
      {current && (
        <Drawer onClose={() => setSelected(undefined)}
          title={<><Identity large name={current.username} sub={current.display_name} />{status(current)}</>}>
          <dl className="facts">
            <dt>Email</dt><dd>{current.email || '—'}</dd>
            <dt>Role</dt><dd>{role(current)}</dd>
            <dt>Created</dt><dd>{time(current.created_at)}</dd>
            <dt>Last sign-in</dt><dd>{time(current.last_login_at)}</dd>
          </dl>
          {current.is_root ? <p className="muted">The root account cannot be changed.</p>
            : current.status === 'pending' ? review(current) : (
              <>
                <Switch label="Account enabled" checked={current.status === 'active'} disabled={action.busy}
                  onChange={(on) => void act('POST', `/admins/${current.id}/${on ? 'enable' : 'disable'}`)} />
                <Switch label="Can make changes" checked={current.can_write} disabled={action.busy}
                  onChange={(can_write) => void act('PATCH', `/admins/${current.id}/permissions`, { can_write })} />
                <Switch label="Can manage service keys and social login" checked={current.can_manage_keys} disabled={action.busy}
                  onChange={(can_manage_keys) => void act('PATCH', `/admins/${current.id}/permissions`, { can_manage_keys })} />
              </>
            )}
          {action.status}
        </Drawer>
      )}
    </>
  )
}
