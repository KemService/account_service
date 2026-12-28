// Phần người chơi dùng chung cho trang Players, Bans và Game Data.
import { useState } from 'react'
import { createPortal } from 'react-dom'
import { Archive, Hash, LogOut, Mail, MonitorSmartphone, Trash2, Undo2, UserRound, UserSearch, X } from 'lucide-react'
import { api, time, type Identities, type List, type Player, type Session } from '../api'
import { DateRange, FilterButtons, SelectFilter, TextFilter, useFilters } from './filters'
import { SessionList } from './SessionList'
import { Badge, Drawer, Field, Form, Identity, Modal, Notice, Row, Table, Tabs, useAction, useLoad } from './ui'
import { InfiniteFooter, useInfinite } from './useInfinite'

const status = (p: Player) => (
  <>
    {p.is_guest && <Badge icon={UserRound}>Guest</Badge>}
    {p.archived_at && <Badge tone="warn" icon={Archive}>Archived</Badge>}
    {p.banned ? <Badge tone="bad">Banned</Badge> : !p.archived_at && <Badge tone="ok">Active</Badge>}
  </>
)

// usePlayerList giữ bộ lọc và danh sách người chơi; status cố định trạng thái cho cả danh sách.
export function usePlayerList(status = '') {
  const filters = useFilters()
  const players = useInfinite<Player>(`/players?${status && `status=${status}&`}${filters.query}`)
  return { filters, players }
}

type PlayerList = ReturnType<typeof usePlayerList>

export function PlayerFilters({ filters, fixedStatus }: Pick<PlayerList, 'filters'> & { fixedStatus?: boolean }) {
  return (
    <FilterButtons filters={filters}>
      {(draft) => (
        <>
          <TextFilter draft={draft} name="id" label="ID" icon={Hash} />
          <TextFilter draft={draft} name="name" label="Name" icon={UserRound} placeholder="Username or name" />
          <TextFilter draft={draft} name="email" label="Email" icon={Mail} />
          {!fixedStatus && (
            <SelectFilter draft={draft} name="status" label="Status" options={[
              ['active', 'Active'], ['banned', 'Banned'], ['archived', 'Archived'], ['deletable', 'Ready to delete']]} />
          )}
          <SelectFilter draft={draft} name="guest" label="Account type" options={[['true', 'Guests only']]} />
          <DateRange draft={draft} label="Joined" />
        </>
      )}
    </FilterButtons>
  )
}

export function PlayerTable({ filters, players, onOpen }: PlayerList & { onOpen: (p: Player) => void }) {
  return (
    <>
      <Table head={['User', 'Email', 'Joined', 'Status']}>
        {players.items.map((p) => (
          <Row key={p.id} onOpen={() => onOpen(p)}>
            <td><Identity name={p.username} sub={p.display_name} /></td>
            <td>{p.email || '—'}</td>
            <td>{time(p.created_at)}</td>
            <td>
              <span className="row">{status(p)}</span>
              {p.archived_at && <div className="muted">Archived {time(p.archived_at)}</div>}
            </td>
          </Row>
        ))}
      </Table>
      <InfiniteFooter list={players} empty={filters.active ? 'No players match these filters.' : 'No players found.'} />
    </>
  )
}

// Cửa sổ thông tin một người chơi; tải lại theo id nên mở được từ mọi trang.
export function PlayerDrawer({ id, canWrite, onChanged, onClose }: {
  id: string; canWrite: boolean; onChanged?: () => void; onClose: () => void
}) {
  const found = usePlayer(id)
  const changed = () => { found.reload(); onChanged?.() }
  const player = found.data
  // Portal ra body để nút bên trong không gửi form của trang đang mở.
  return createPortal(
    <Drawer onClose={onClose}
      title={player
        ? <><Identity large name={player.username} sub={player.display_name} src={`/api/admin/players/${player.id}/avatar`} />{status(player)}</>
        : <strong>Player</strong>}>
      {found.status}
      {player === null && <p className="muted">This player no longer exists.</p>}
      {player && (
        <Tabs tabs={[
          {
            label: 'Profile', icon: UserRound, view: (
              <>
              <dl className="facts">
                <dt>ID</dt><dd>{player.id}</dd>
                <dt>Name</dt><dd>{player.display_name || '—'}</dd>
                <dt>Email</dt>
                <dd>
                  <span className="row">
                    {player.email || '—'}
                    {player.email && (player.email_verified ? <Badge tone="ok">Verified</Badge> : <Badge>Not verified</Badge>)}
                  </span>
                </dd>
                <dt>Joined</dt><dd>{time(player.created_at)}</dd>
                <dt>Sign-in</dt><dd><SignInMethods id={player.id} /></dd>
                {player.archived_at && <><dt>Archived on</dt><dd>{time(player.archived_at)}</dd></>}
                {player.deletable_at && <><dt>Can be deleted from</dt><dd>{time(player.deletable_at)}</dd></>}
              </dl>
              {canWrite && player.archived_at && <ArchivedActions player={player} onChanged={changed} />}
              </>
            ),
          },
          { label: 'Sessions', icon: MonitorSmartphone, view: <Sessions id={player.id} canWrite={canWrite} /> },
        ]} />
      )}
    </Drawer>,
    document.body,
  )
}

// Khôi phục hoặc xóa hẳn tài khoản lưu trữ; server quyết định khi nào được xóa.
function ArchivedActions({ player, onChanged }: { player: Player; onChanged: () => void }) {
  const [deleting, setDeleting] = useState(false)
  const restore = useAction()
  return (
    <div className="danger-zone">
      <p className="muted">The player asked to delete this account. Restore it if they contact support to keep it.</p>
      {restore.status}
      <div className="row">
        <button type="button" className="button" disabled={restore.busy}
          onClick={() => void restore.run(() => api('POST', `/players/${player.id}/restore`).then(onChanged))}>
          <Undo2 size={16} />Restore
        </button>
        <button type="button" className="button danger" disabled={!player.deletable} onClick={() => setDeleting(true)}>
          <Trash2 size={16} />Delete permanently
        </button>
      </div>
      {deleting && createPortal(
        <Modal title={<strong>Delete {player.username} permanently</strong>} onClose={() => setDeleting(false)}>
          <p>The profile, sign-in methods, bans and game data will be deleted. This cannot be undone.</p>
          {player.banned && (
            <Notice tone="bad">This player is banned. Deleting the account also deletes the ban, so they can sign up again.</Notice>
          )}
          <Form submit="Delete permanently" icon={Trash2} onSubmit={async (d) => {
            if (d.get('username') !== player.username) throw new Error('The username does not match')
            await api('DELETE', `/players/${player.id}`)
            setDeleting(false)
            onChanged()
          }}>
            <Field label={`Type ${player.username} to confirm`} name="username" required autoComplete="off" />
          </Form>
        </Modal>,
        document.body,
      )}
    </div>
  )
}

// PlayerPicker chọn một người chơi bằng cửa sổ riêng; value là id, rỗng là chưa chọn.
export function PlayerPicker({ value, onChange }: { value: string; onChange: (id: string) => void }) {
  const [open, setOpen] = useState(false)
  const found = usePlayer(value)
  // Bỏ qua dữ liệu của lựa chọn trước trong lúc đang tải người mới.
  const player = found.data?.id === value ? found.data : undefined
  return (
    <div className="field">
      <span>Player</span>
      <div className="row between">
        {player ? <Identity name={player.username} sub={player.email || player.display_name} />
          : <span className="muted">{value ? 'Loading…' : 'No player chosen'}</span>}
        <span className="row">
          <button type="button" className="button" onClick={() => setOpen(true)}>
            <UserSearch size={16} />{value ? 'Change' : 'Choose player'}
          </button>
          {value && (
            <button type="button" className="icon-button" aria-label="Clear player" title="Clear player"
              onClick={() => onChange('')}><X size={16} /></button>
          )}
        </span>
      </div>
      {open && <PickerModal onClose={() => setOpen(false)} onPick={(id) => { onChange(id); setOpen(false) }} />}
    </div>
  )
}

function PickerModal({ onPick, onClose }: { onPick: (id: string) => void; onClose: () => void }) {
  const list = usePlayerList()
  return createPortal(
    <Modal title={<><strong>Choose player</strong><PlayerFilters filters={list.filters} /></>} onClose={onClose}>
      <PlayerTable {...list} onOpen={(p) => onPick(p.id)} />
    </Modal>,
    document.body,
  )
}

// usePlayer lấy một người chơi theo id; null là không tìm thấy.
function usePlayer(id: string) {
  return useLoad(
    async () => (id ? (await api<List<Player>>('GET', `/players?id=${id}`)).items[0] ?? null : null),
    [id])
}

const methodNames: Record<string, string> = { google: 'Google', facebook: 'Facebook', apple: 'Apple' }

function SignInMethods({ id }: { id: string }) {
  const found = useLoad(() => api<Identities>('GET', `/players/${id}/identities`), [id])
  if (!found.data) return found.status
  const { has_password, providers, is_guest } = found.data
  if (is_guest) return 'Guest'
  return <>{[...(has_password ? ['Password'] : []), ...providers.map((p) => methodNames[p] ?? p)].join(', ') || '—'}</>
}

function Sessions({ id, canWrite }: { id: string; canWrite: boolean }) {
  const sessions = useLoad(() => api<Session[]>('GET', `/players/${id}/sessions`), [id])
  const action = useAction()
  // Tải lại cả khi lỗi: phiên có thể đã hết từ trước.
  const signOut = (path: string) => void action.run(
    () => api('DELETE', `/players/${id}/sessions${path}`).finally(sessions.reload))
  return (
    <>
      {sessions.status}
      {action.status}
      {sessions.data && <SessionList sessions={sessions.data}
        onRevoke={canWrite ? (session) => signOut(`/${session}`) : undefined} />}
      {canWrite && !!sessions.data?.length && (
        <p>
          <button type="button" className="button" disabled={action.busy} onClick={() => signOut('')}>
            <LogOut size={16} />Sign out all devices
          </button>
        </p>
      )}
    </>
  )
}
