import { api, type Game } from '../api'
import { Badge, Card, Field, Form, Switch, useAction, useLoad } from '../components/ui'

export function Games({ canWrite }: { canWrite: boolean }) {
  const games = useLoad(() => api<Game[]>('GET', '/games'), [])
  const toggle = useAction()
  return (
    <>
      <h1>Games</h1>
      {canWrite && (
        <Card title="Add a game">
          <Form reset submit="Add game" success="Game added."
            onSubmit={async (d) => { await api('POST', '/games', Object.fromEntries(d)); games.reload() }}>
            <Field label="Game code (same value as in Matchmaking)" name="code" required maxLength={64} />
            <Field label="Name" name="name" required maxLength={128} />
          </Form>
        </Card>
      )}
      {games.status}
      {toggle.status}
      {games.data?.length === 0 && <p className="muted">No games yet.</p>}
      {games.data?.map((g) => (
        <Card key={g.id} title={g.name}
          meta={<>{g.code} {g.active ? <Badge tone="ok">Active</Badge> : <Badge>Disabled</Badge>}</>}>
          {canWrite ? (
            <>
              <Switch label="Players can sign in to this game" checked={g.active} disabled={toggle.busy}
                onChange={(active) => void toggle.run(() => api('PATCH', `/games/${g.id}`, { active })).then(games.reload)} />
              <Form submit="Rename" success="Saved."
                onSubmit={async (d) => { await api('PATCH', `/games/${g.id}`, Object.fromEntries(d)); games.reload() }}>
                <Field label="Name" name="name" defaultValue={g.name} required maxLength={128} />
              </Form>
            </>
          ) : <p className="muted">You have read-only access.</p>}
        </Card>
      ))}
    </>
  )
}
