import { useState } from 'react'
import { Copy, KeySquare, Plus, Save, Tag, Text, Trash2 } from 'lucide-react'
import { api, time, type ServiceKey } from '../api'
import { DateRange, FilterButtons, SelectFilter, TextFilter, useFilters } from '../components/filters'
import { Badge, Drawer, Field, Form, Notice, PageHeader, Row, Switch, Table, useAction } from '../components/ui'
import { InfiniteFooter, useInfinite } from '../components/useInfinite'

const status = (k: ServiceKey) => (k.active ? <Badge tone="ok">Active</Badge> : <Badge>Disabled</Badge>)

// Chỉ admin có quyền quản lý key mới vào được trang này nên không có chế độ chỉ đọc.
export function ServiceKeys() {
  const filters = useFilters()
  const keys = useInfinite<ServiceKey>(`/service-keys?${filters.query}`)
  const [adding, setAdding] = useState(false)
  const [selected, setSelected] = useState<ServiceKey>()
  const action = useAction()
  const current = keys.items.find((k) => k.id === selected?.id) ?? selected

  // Giữ bản API trả về để drawer đúng cả khi key rời khỏi bộ lọc.
  const update = async (id: string, body: unknown) => {
    setSelected(await api<ServiceKey>('PATCH', `/service-keys/${id}`, body))
    keys.reload()
  }

  const remove = (k: ServiceKey) => {
    if (!confirm(`Delete "${k.name}"? Services using this key will be rejected immediately.`)) return
    void action.run(() => api('DELETE', `/service-keys/${k.id}`)).then((ok) => {
      if (ok) setSelected(undefined)
      keys.reload()
    })
  }

  return (
    <>
      <PageHeader icon={KeySquare} title="Service keys">
        <FilterButtons filters={filters}>
          {(draft) => (
            <>
              <TextFilter draft={draft} name="name" label="Name" icon={Tag} />
              <TextFilter draft={draft} name="description" label="Description" icon={Text} />
              <SelectFilter draft={draft} name="status" label="Status" options={[['active', 'Active'], ['disabled', 'Disabled']]} />
              <DateRange draft={draft} label="Created" />
            </>
          )}
        </FilterButtons>
        <button type="button" className="button primary" onClick={() => setAdding(true)}><Plus size={16} />Create key</button>
      </PageHeader>
      <Table head={['Name', 'Description', 'Created', 'Status']}>
        {keys.items.map((k) => (
          <Row key={k.id} onOpen={() => setSelected(k)}>
            <td><span className="identity"><span className="avatar"><KeySquare size={16} /></span><strong>{k.name}</strong></span></td>
            <td>{k.description || '—'}</td>
            <td>{time(k.created_at)}</td>
            <td>{status(k)}</td>
          </Row>
        ))}
      </Table>
      <InfiniteFooter list={keys} empty={filters.active ? 'No keys match these filters.' : 'No service keys yet.'} />

      {adding && <CreateKey onClose={() => setAdding(false)} onCreated={keys.reload} />}

      {current && (
        <Drawer title={<><strong>{current.name}</strong>{status(current)}</>} onClose={() => setSelected(undefined)}>
          <dl className="facts">
            <dt>Created</dt><dd>{time(current.created_at)}</dd>
          </dl>
          <Switch label="Key is active" checked={current.active} disabled={action.busy}
            onChange={(active) => void action.run(() => update(current.id, { active }))} />
          <Form key={current.id} submit="Save" icon={Save} success="Saved."
            onSubmit={(d) => update(current.id, Object.fromEntries(d))}>
            <Field label="Name" icon={Tag} name="name" defaultValue={current.name} required maxLength={128} />
            <Field label="Description" icon={Text} name="description" defaultValue={current.description} maxLength={512} />
          </Form>
          {action.status}
          <div className="danger-zone">
            <button type="button" className="button danger" disabled={action.busy} onClick={() => remove(current)}>
              <Trash2 size={16} />Delete key
            </button>
          </div>
        </Drawer>
      )}
    </>
  )
}

// Giá trị key chỉ nằm trong state của drawer này; đóng là mất.
function CreateKey({ onClose, onCreated }: { onClose: () => void; onCreated: () => void }) {
  const [secret, setSecret] = useState('')
  const copy = useAction()
  return (
    <Drawer title={<strong>{secret ? 'Key created' : 'Create a service key'}</strong>} onClose={onClose}>
      {secret ? (
        <>
          <Notice tone="ok">Copy the key now. It will not be shown again.</Notice>
          <code className="secret">{secret}</code>
          <div className="row">
            <button type="button" className="button primary" disabled={copy.busy}
              onClick={() => void copy.run(() => navigator.clipboard.writeText(secret), 'Copied.')}>
              <Copy size={16} />Copy
            </button>
            <button type="button" className="button" onClick={onClose}>Done</button>
          </div>
          {copy.status}
        </>
      ) : (
        <Form submit="Create key" icon={Plus}
          onSubmit={async (d) => {
            const created = await api<ServiceKey & { secret_key: string }>('POST', '/service-keys', Object.fromEntries(d))
            setSecret(created.secret_key)
            onCreated()
          }}>
          <Field label="Name" icon={Tag} name="name" required maxLength={128} />
          <Field label="Description" icon={Text} name="description" maxLength={512} />
        </Form>
      )}
    </Drawer>
  )
}
