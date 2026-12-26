import { useState } from 'react'
import { Users } from 'lucide-react'
import { PlayerDrawer, PlayerFilters, PlayerTable, usePlayerList } from '../components/player'
import { PageHeader } from '../components/ui'

export function Players({ canWrite }: { canWrite: boolean }) {
  const [selected, setSelected] = useState('')
  const list = usePlayerList()
  return (
    <>
      <PageHeader icon={Users} title="Players">
        <PlayerFilters filters={list.filters} />
      </PageHeader>
      <PlayerTable {...list} onOpen={(p) => setSelected(p.id)} />
      {selected && <PlayerDrawer id={selected} canWrite={canWrite}
        onChanged={list.players.reload} onClose={() => setSelected('')} />}
    </>
  )
}
