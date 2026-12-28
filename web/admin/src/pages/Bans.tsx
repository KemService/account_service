import { useState } from 'react'
import { Ban as BanIcon, Plus, Undo2, UserRound } from 'lucide-react'
import { allGames, api, time, type BanEntry, type Game } from '../api'
import { DateRange, FilterButtons, SelectFilter, useFilters } from '../components/filters'
import { PlayerDrawer, PlayerPicker } from '../components/player'
import {
  Badge, Drawer, Field, Form, Identity, PageHeader, Row, Switch, Table, useAction, useLoad,
} from '../components/ui'
import { InfiniteFooter, useInfinite } from '../components/useInfinite'

const status = (b: BanEntry) => (
  <Badge tone={b.active ? 'bad' : 'neutral'}>{b.active ? 'In effect' : b.lifted_at ? 'Lifted' : 'Expired'}</Badge>
)
const until = (b: BanEntry) => (b.expires_at ? time(b.expires_at) : 'Permanent')

export function Bans({ canWrite }: { canWrite: boolean }) {
  const filters = useFilters()
  const bans = useInfinite<BanEntry>(`/bans?${filters.query}`)
  const games = useLoad(allGames, [])
  const [adding, setAdding] = useState(false)
  const [selected, setSelected] = useState<BanEntry>()
  const lift = useAction()
  const [viewing, setViewing] = useState('')
  const current = bans.items.find((b) => b.id === selected?.id) ?? selected
  const gameName = (id: string | null) => (id ? games.data?.find((g) => g.id === id)?.name ?? id : 'All games')

  // Giữ bản API trả về để drawer đúng cả khi lệnh ban rời khỏi bộ lọc.
  const liftBan = (ban: BanEntry) => void lift.run(async () => {
    const lifted = await api<BanEntry>('POST', `/bans/${ban.id}/lift`)
    setSelected({ ...lifted, username: ban.username })
    bans.reload()
  })

  return (
    <>
      <PageHeader icon={BanIcon} title="Bans">
        <FilterButtons filters={filters}>
          {(draft) => (
            <>
              <PlayerPicker value={draft.values.player_id ?? ''} onChange={(id) => draft.set('player_id', id)} />
              <SelectFilter draft={draft} name="game_id" label="Game"
                options={(games.data ?? []).map((g) => [g.id, g.name])} />
              <SelectFilter draft={draft} name="status" label="Status"
                options={[['active', 'In effect'], ['lifted', 'Lifted'], ['expired', 'Expired']]} />
              <DateRange draft={draft} label="Banned" />
            </>
          )}
        </FilterButtons>
        {canWrite && (
          <button type="button" className="button primary" onClick={() => setAdding(true)}><Plus size={16} />Ban player</button>
        )}
      </PageHeader>
      {games.data === undefined && games.status}
      <Table head={['Player', 'Scope', 'Reason', 'Created', 'Until', 'Status']}>
        {bans.items.map((b) => (
          <Row key={b.id} onOpen={() => setSelected(b)}>
            <td><Identity name={b.username} /></td>
            <td>{gameName(b.game_id)}</td>
            <td><div className="truncate" title={b.reason}>{b.reason}</div></td>
            <td>{time(b.created_at)}</td>
            <td>{until(b)}</td>
            <td>{status(b)}</td>
          </Row>
        ))}
      </Table>
      <InfiniteFooter list={bans} empty={filters.active ? 'No bans match these filters.' : 'No one has been banned yet.'} />

      {adding && (
        <Drawer title={<strong>Ban a player</strong>} onClose={() => setAdding(false)}>
          <BanForm games={games.data ?? []} onDone={() => { setAdding(false); bans.reload() }} />
        </Drawer>
      )}

      {current && (
        <Drawer title={<><Identity large name={current.username} />{status(current)}</>}
          onClose={() => setSelected(undefined)}>
          <dl className="facts">
            <dt>Scope</dt><dd>{gameName(current.game_id)}</dd>
            <dt>Reason</dt><dd>{current.reason}</dd>
            <dt>Internal note</dt><dd>{current.note || '—'}</dd>
            <dt>Created</dt><dd>{time(current.created_at)} by {current.created_by}</dd>
            <dt>Until</dt><dd>{until(current)}</dd>
            {current.lifted_at && <><dt>Lifted</dt><dd>{time(current.lifted_at)} by {current.lifted_by}</dd></>}
            <dt>Player ID</dt><dd>{current.player_id}</dd>
          </dl>
          <div className="row">
            <button type="button" className="button" onClick={() => setViewing(current.player_id)}>
              <UserRound size={16} />View player
            </button>
            {canWrite && current.active && (
              <button type="button" className="button" disabled={lift.busy} onClick={() => liftBan(current)}>
                <Undo2 size={16} />Lift ban
              </button>
            )}
          </div>
          {lift.status}
        </Drawer>
      )}
      {viewing && <PlayerDrawer id={viewing} canWrite={canWrite} onClose={() => setViewing('')} />}
    </>
  )
}

function BanForm({ games, onDone }: { games: Game[]; onDone: () => void }) {
  const [player, setPlayer] = useState('')
  const [permanent, setPermanent] = useState(false)
  return (
    <Form submit="Ban player" icon={BanIcon} onSubmit={async (d) => {
      if (!player) throw new Error('Choose a player first')
      await api('POST', `/players/${player}/bans`, {
        game_id: d.get('game_id') || null,
        reason: d.get('reason'),
        note: d.get('note'),
        duration_hours: permanent ? 0 : Number(d.get('hours')),
      })
      onDone()
    }}>
      <PlayerPicker value={player} onChange={setPlayer} />
      <label className="field">
        <span>Scope</span>
        <select name="game_id">
          <option value="">All games</option>
          {games.map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
        </select>
      </label>
      <Field label="Reason (shown to the player)" name="reason" required maxLength={500} />
      <Field label="Internal note" name="note" maxLength={2000} />
      <Switch label="Permanent ban" checked={permanent} onChange={setPermanent} />
      {!permanent && <Field label="Duration (hours)" name="hours" type="number" min={1} defaultValue={24} required />}
    </Form>
  )
}
