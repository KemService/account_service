import { useState, type ReactNode } from 'react'
import { Eye, ScrollText, UserRound } from 'lucide-react'
import { api, time, type AuditEntry } from '../api'
import { DateRange, FilterButtons, SelectFilter, TextFilter, useFilters } from '../components/filters'
import { Badge, Modal, PageHeader, Table, useLoad } from '../components/ui'
import { InfiniteFooter, useInfinite } from '../components/useInfinite'

const actor = (e: AuditEntry) => e.actor_name || 'anonymous'

export function Audit() {
  const filters = useFilters()
  const log = useInfinite<AuditEntry>(`/audit-logs?${filters.query}`)
  const actions = useLoad(() => api<string[]>('GET', '/audit-logs/actions'), [])
  const [selected, setSelected] = useState<AuditEntry>()
  return (
    <>
      <PageHeader icon={ScrollText} title="Audit log">
        <FilterButtons filters={filters}>
          {(draft) => (
            <>
              <SelectFilter draft={draft} name="action" label="Action" options={(actions.data ?? []).map((a) => [a, a])} />
              <TextFilter draft={draft} name="actor" label="Actor" icon={UserRound} placeholder="Name" />
              <DateRange draft={draft} label="Date" />
            </>
          )}
        </FilterButtons>
      </PageHeader>
      {actions.data === undefined && actions.status}
      <Table head={['Time', 'Actor', 'Action', 'Target', 'IP', '']}>
        {log.items.map((e) => (
          <tr key={e.id}>
            <td>{time(e.created_at)}</td>
            <td>{actor(e)}</td>
            <td><Badge>{e.action}</Badge></td>
            <td>{e.target_type}<div className="muted truncate" title={e.target_id}>{e.target_id}</div></td>
            <td>{e.ip}</td>
            <td>
              <button type="button" className="button" onClick={() => setSelected(e)}><Eye size={16} />View</button>
            </td>
          </tr>
        ))}
      </Table>
      <InfiniteFooter list={log} empty={filters.active ? 'No entries match these filters.' : 'No activity yet.'} />
      {selected && <AuditDetail entry={selected} onClose={() => setSelected(undefined)} />}
    </>
  )
}

// Giá trị lồng nhau hiện dạng JSON, giá trị đơn hiện nguyên văn.
const show = (value: unknown): ReactNode =>
  value !== null && typeof value === 'object' ? <pre>{JSON.stringify(value, null, 2)}</pre> : String(value)

function AuditDetail({ entry, onClose }: { entry: AuditEntry; onClose: () => void }) {
  const { details } = entry
  const extra: [string, unknown][] = details === null || details === undefined ? []
    : typeof details === 'object' && !Array.isArray(details) ? Object.entries(details) : [['details', details]]
  const rows: [string, ReactNode][] = [
    ['Time', time(entry.created_at)],
    ['Actor', actor(entry)],
    ['Action', entry.action],
    ['Target type', entry.target_type || '—'],
    ['Target ID', entry.target_id || '—'],
    ['IP', entry.ip || '—'],
  ]
  return (
    <Modal title={<strong>Audit entry #{entry.id}</strong>} onClose={onClose}>
      <Table head={['Field', 'Value']}>
        {rows.map(([name, value]) => <tr key={name}><th scope="row">{name}</th><td>{value}</td></tr>)}
        <tr className="section"><th colSpan={2}>Details</th></tr>
        {extra.map(([name, value]) => <tr key={'d.' + name}><th scope="row">{name}</th><td>{show(value)}</td></tr>)}
        {extra.length === 0 && <tr><td colSpan={2} className="muted">No extra details.</td></tr>}
      </Table>
    </Modal>
  )
}
