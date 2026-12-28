import { useState } from 'react'
import { Gamepad2, Hash, Plus, Save } from 'lucide-react'
import { api, type Game } from '../api'
import { FilterButtons, SelectFilter, TextFilter, useFilters } from '../components/filters'
import { Badge, Drawer, Field, Form, PageHeader, Row, Switch, Table, useAction } from '../components/ui'
import { InfiniteFooter, useInfinite } from '../components/useInfinite'

const status = (g: Game) => (g.active ? <Badge tone="ok">Active</Badge> : <Badge>Disabled</Badge>)

// API nhận giới hạn ở dạng số, FormData chỉ có chuỗi.
const gameBody = (d: FormData) => ({ ...Object.fromEntries(d), max_user_data_kb: Number(d.get('max_user_data_kb')) })

const LimitField = ({ defaultValue }: { defaultValue: number }) => (
  <Field label="Max user data (KB)" name="max_user_data_kb" type="number" min={1} max={1024} required
    defaultValue={defaultValue} />
)

export function Games({ canWrite }: { canWrite: boolean }) {
  const filters = useFilters()
  const games = useInfinite<Game>(`/games?${filters.query}`)
  const [adding, setAdding] = useState(false)
  const [selected, setSelected] = useState<Game>()
  const toggle = useAction()
  const current = games.items.find((g) => g.id === selected?.id) ?? selected

  // Giữ bản API trả về để drawer đúng cả khi game rời khỏi bộ lọc.
  const update = async (id: string, body: unknown) => {
    setSelected(await api<Game>('PATCH', `/games/${id}`, body))
    games.reload()
  }

  return (
    <>
      <PageHeader icon={Gamepad2} title="Games">
        <FilterButtons filters={filters}>
          {(draft) => (
            <>
              <TextFilter draft={draft} name="name" label="Name" icon={Gamepad2} />
              <TextFilter draft={draft} name="code" label="Code" icon={Hash} />
              <SelectFilter draft={draft} name="status" label="Status" options={[['active', 'Active'], ['disabled', 'Disabled']]} />
            </>
          )}
        </FilterButtons>
        {canWrite && (
          <button type="button" className="button primary" onClick={() => setAdding(true)}><Plus size={16} />Add game</button>
        )}
      </PageHeader>
      <Table head={['Name', 'Code', 'Status']}>
        {games.items.map((g) => (
          <Row key={g.id} onOpen={() => setSelected(g)}>
            <td><span className="identity"><span className="avatar"><Gamepad2 size={16} /></span><strong>{g.name}</strong></span></td>
            <td><code>{g.code}</code></td>
            <td>{status(g)}</td>
          </Row>
        ))}
      </Table>
      <InfiniteFooter list={games} empty={filters.active ? 'No games match these filters.' : 'No games yet.'} />

      {adding && (
        <Drawer title={<strong>Add a game</strong>} onClose={() => setAdding(false)}>
          <Form reset submit="Add game" icon={Plus} success="Game added."
            onSubmit={async (d) => { await api('POST', '/games', gameBody(d)); games.reload() }}>
            <Field label="Game code (sent by clients and services, saved in lowercase)" icon={Hash} name="code" required maxLength={64} />
            <Field label="Name" icon={Gamepad2} name="name" required maxLength={128} />
            <LimitField defaultValue={512} />
          </Form>
        </Drawer>
      )}

      {current && (
        <Drawer title={<><strong>{current.name}</strong>{status(current)}</>} onClose={() => setSelected(undefined)}>
          <dl className="facts">
            <dt>Code</dt><dd><code>{current.code}</code></dd>
            <dt>Max user data</dt><dd>{current.max_user_data_kb} KB</dd>
          </dl>
          {canWrite ? (
            <>
              <Switch label="Players can sign in to this game" checked={current.active} disabled={toggle.busy}
                onChange={(active) => void toggle.run(() => update(current.id, { active }))} />
              {toggle.status}
              <Form key={current.id} submit="Save" icon={Save} success="Saved."
                onSubmit={(d) => update(current.id, gameBody(d))}>
                <Field label="Name" name="name" defaultValue={current.name} required maxLength={128} />
                <LimitField defaultValue={current.max_user_data_kb} />
              </Form>
            </>
          ) : <p className="muted">You have read-only access.</p>}
        </Drawer>
      )}
    </>
  )
}
