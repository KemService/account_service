import { useState } from 'react'
import { Database, UserRound } from 'lucide-react'
import { allGames, time, type GameData } from '../api'
import { DateRange, FilterButtons, SelectFilter, useFilters } from '../components/filters'
import { PlayerDrawer, PlayerPicker } from '../components/player'
import { Identity, Modal, PageHeader, Row, Table, useLoad } from '../components/ui'
import { InfiniteFooter, useInfinite } from '../components/useInfinite'

export function GameDataPage({ canWrite }: { canWrite: boolean }) {
  const filters = useFilters()
  const data = useInfinite<GameData>(`/game-data?${filters.query}`)
  const games = useLoad(allGames, [])
  const [selected, setSelected] = useState<GameData>()
  const [viewing, setViewing] = useState('')
  const game = (id: string) => games.data?.find((g) => g.id === id)

  return (
    <>
      <PageHeader icon={Database} title="Game data">
        <FilterButtons filters={filters}>
          {(draft) => (
            <>
              <PlayerPicker value={draft.values.player_id ?? ''} onChange={(id) => draft.set('player_id', id)} />
              <SelectFilter draft={draft} name="game_id" label="Game"
                options={(games.data ?? []).map((g) => [g.id, g.name])} />
              <DateRange draft={draft} label="Updated" />
            </>
          )}
        </FilterButtons>
      </PageHeader>
      {games.data === undefined && games.status}
      <Table head={['Player', 'Game', 'Updated']}>
        {data.items.map((d) => (
          <Row key={d.id} onOpen={() => setSelected(d)}>
            <td><Identity name={d.username} /></td>
            <td>{game(d.game_id)?.name ?? d.game_id}</td>
            <td>{time(d.updated_at)}</td>
          </Row>
        ))}
      </Table>
      <InfiniteFooter list={data} empty={filters.active ? 'No game data matches these filters.' : 'No game data yet.'} />
      {selected && (
        <Modal title={<strong>{selected.username} · {game(selected.game_id)?.name ?? selected.game_id}</strong>}
          onClose={() => setSelected(undefined)}>
          <pre>{JSON.stringify(selected.user_data, null, 2)}</pre>
          <p>
            <button type="button" className="button" onClick={() => setViewing(selected.player_id)}>
              <UserRound size={16} />View player
            </button>
          </p>
        </Modal>
      )}
      {viewing && <PlayerDrawer id={viewing} canWrite={canWrite} onClose={() => setViewing('')} />}
    </>
  )
}
