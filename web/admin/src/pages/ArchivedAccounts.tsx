import { useState } from 'react'
import { Archive } from 'lucide-react'
import { time } from '../api'
import { PlayerDrawer, PlayerFilters, usePlayerList } from '../components/player'
import { Badge, Identity, PageHeader, Row, Switch, Table } from '../components/ui'
import { InfiniteFooter } from '../components/useInfinite'

// Tài khoản người chơi đã yêu cầu xóa; API xếp lưu trữ lâu nhất lên đầu.
export function ArchivedAccounts({ canWrite }: { canWrite: boolean }) {
  const [readyOnly, setReadyOnly] = useState(false)
  const [selected, setSelected] = useState('')
  const { filters, players } = usePlayerList(readyOnly ? 'deletable' : 'archived')
  return (
    <>
      <PageHeader icon={Archive} title="Archived accounts">
        <Switch label="Ready to delete only" checked={readyOnly} onChange={setReadyOnly} />
        <PlayerFilters filters={filters} fixedStatus />
      </PageHeader>
      <Table head={['User', 'Email', 'Archived on', 'Can be deleted from', 'Status']}>
        {players.items.map((p) => (
          <Row key={p.id} onOpen={() => setSelected(p.id)}>
            <td><Identity name={p.username} sub={p.display_name} /></td>
            <td>{p.email || '—'}</td>
            <td>{p.archived_at && time(p.archived_at)}</td>
            <td>{p.deletable_at && time(p.deletable_at)}</td>
            <td>
              <span className="row">
                {p.deletable ? <Badge tone="warn">Ready to delete</Badge> : <Badge icon={Archive}>Archived</Badge>}
                {p.banned && <Badge tone="bad">Banned</Badge>}
              </span>
            </td>
          </Row>
        ))}
      </Table>
      <InfiniteFooter list={players} empty={filters.active ? 'No accounts match these filters.'
        : readyOnly ? 'No accounts are ready to delete.' : 'No archived accounts.'} />
      {selected && <PlayerDrawer id={selected} canWrite={canWrite}
        onChanged={players.reload} onClose={() => setSelected('')} />}
    </>
  )
}
