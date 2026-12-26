import { useState } from 'react'
import { api, time, type Ban, type Game, type GameData, type List, type Player, type Session } from '../api'
import { SessionList } from '../components/SessionList'
import { Badge, Card, Field, Form, Pager, Switch, useAction, useLoad } from '../components/ui'

export function Players({ canWrite }: { canWrite: boolean }) {
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const players = useLoad(
    () => api<List<Player>>('GET', `/players?page=${page}&q=${encodeURIComponent(query)}`), [page, query])
  const games = useLoad(() => api<Game[]>('GET', '/games'), [])

  return (
    <>
      <h1>Players</h1>
      <input className="search" type="search" placeholder="Search username, name or email" aria-label="Search players"
        value={query} onChange={(e) => { setQuery(e.target.value); setPage(1) }} />
      {players.status}
      {players.data?.items.length === 0 && <p className="muted">No players found.</p>}
      {players.data?.items.map((p) => (
        <Card key={p.id} title={p.username}
          meta={<>{p.display_name} {p.banned ? <Badge tone="bad">Banned</Badge> : <Badge tone="ok">Active</Badge>}</>}>
          <PlayerDetail player={p} games={games.data ?? []} canWrite={canWrite} onChange={players.reload} />
        </Card>
      ))}
      {players.data && <Pager page={page} size={players.data.page_size} total={players.data.total} onPage={setPage} />}
    </>
  )
}

type DetailProps = { player: Player; games: Game[]; canWrite: boolean; onChange: () => void }

function PlayerDetail({ player, games, canWrite, onChange }: DetailProps) {
  const base = `/players/${player.id}`
  return (
    <>
      <p className="muted">ID {player.id} · joined {time(player.created_at)}</p>
      <Card title="Profile">
        <p>Name: {player.display_name || '—'}</p>
        <p>Email: {player.email || '—'}</p>
      </Card>
      <Card title="Bans"><Bans base={base} games={games} canWrite={canWrite} onChange={onChange} /></Card>
      <Card title="Game data"><Data base={base} games={games} /></Card>
      <Card title="Sessions"><Sessions base={base} /></Card>
    </>
  )
}

function Bans({ base, games, canWrite, onChange }: { base: string; games: Game[]; canWrite: boolean; onChange: () => void }) {
  const bans = useLoad(() => api<Ban[]>('GET', base + '/bans'), [base])
  const [permanent, setPermanent] = useState(false)
  const lift = useAction()
  const gameName = (id: string | null) => (id ? games.find((g) => g.id === id)?.name ?? id : 'All games')
  const changed = () => { bans.reload(); onChange() }

  return (
    <>
      {bans.status}
      {bans.data?.length === 0 && <p className="muted">This player has never been banned.</p>}
      <ul className="list">
        {bans.data?.map((b) => (
          <li key={b.id} className="row between">
            <div>
              <div>
                {gameName(b.game_id)} · {b.reason}{' '}
                <Badge tone={b.active ? 'bad' : 'neutral'}>{b.active ? 'In effect' : b.lifted_at ? 'Lifted' : 'Expired'}</Badge>
              </div>
              <div className="muted">
                {time(b.created_at)} by {b.created_by} · {b.expires_at ? 'until ' + time(b.expires_at) : 'permanent'}
                {b.note && ` · note: ${b.note}`}{b.lifted_at && ` · lifted by ${b.lifted_by}`}
              </div>
            </div>
            {canWrite && b.active && (
              <button className="button" disabled={lift.busy}
                onClick={() => void lift.run(() => api('POST', `/bans/${b.id}/lift`)).then(changed)}>Lift ban</button>
            )}
          </li>
        ))}
      </ul>
      {lift.status}
      {canWrite && (
        <Form reset submit="Ban player" success="Player banned." onSubmit={async (d) => {
          await api('POST', base + '/bans', {
            game_id: d.get('game_id') || null,
            reason: d.get('reason'),
            note: d.get('note'),
            duration_hours: permanent ? 0 : Number(d.get('hours')),
          })
          changed()
        }}>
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
      )}
    </>
  )
}

function Data({ base, games }: { base: string; games: Game[] }) {
  const data = useLoad(() => api<GameData[]>('GET', base + '/data'), [base])
  if (!data.data) return data.status
  if (data.data.length === 0) return <p className="muted">No game data yet.</p>
  return (
    <>
      {data.data.map((d) => {
        const game = games.find((g) => g.id === d.game_id)
        return (
          <Card key={d.game_id} title={game?.name ?? d.game_id} meta={game?.code}>
            <pre>{JSON.stringify(d.user_data, null, 2)}</pre>
          </Card>
        )
      })}
    </>
  )
}

function Sessions({ base }: { base: string }) {
  const sessions = useLoad(() => api<Session[]>('GET', base + '/sessions'), [base])
  return (
    <>
      {sessions.status}
      {sessions.data && <SessionList sessions={sessions.data} />}
    </>
  )
}
