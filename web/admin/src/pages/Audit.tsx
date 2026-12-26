import { useState } from 'react'
import { api, time, type AuditEntry, type List } from '../api'
import { Card, Pager, useLoad } from '../components/ui'

export function Audit() {
  const [page, setPage] = useState(1)
  const log = useLoad(() => api<List<AuditEntry>>('GET', `/audit-logs?page=${page}`), [page])
  return (
    <>
      <h1>Audit log</h1>
      {log.status}
      {log.data?.items.map((e) => (
        <Card key={e.id} title={e.action} meta={`${e.actor_name || 'anonymous'} · ${time(e.created_at)}`}>
          <p className="muted">{e.target_type} {e.target_id} · from {e.ip}</p>
          <pre>{JSON.stringify(e.details, null, 2)}</pre>
        </Card>
      ))}
      {log.data && <Pager page={page} size={log.data.page_size} total={log.data.total} onPage={setPage} />}
    </>
  )
}
