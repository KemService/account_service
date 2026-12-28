import { useCallback, useEffect, useRef, useState, type FormEvent, type InputHTMLAttributes, type KeyboardEvent, type ReactNode } from 'react'
import { Ban, CircleAlert, CircleCheck, Clock, Inbox, LoaderCircle, X, type LucideIcon } from 'lucide-react'

export function PageHeader({ icon: Icon, title, children }: { icon: LucideIcon; title: string; children?: ReactNode }) {
  return (
    <div className="page-header">
      <h1><span className="page-icon"><Icon size={20} /></span>{title}</h1>
      <div className="page-actions">{children}</div>
    </div>
  )
}

export function Table({ head, children }: { head: ReactNode[]; children: ReactNode }) {
  return (
    <div className="table-wrap">
      <table>
        <thead><tr>{head.map((h, i) => <th key={i}>{h}</th>)}</tr></thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  )
}

// Row bấm được bằng chuột lẫn bàn phím; nút bên trong dòng không kích hoạt dòng.
export function Row({ onOpen, children }: { onOpen: () => void; children: ReactNode }) {
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.target !== e.currentTarget || (e.key !== 'Enter' && e.key !== ' ')) return
    e.preventDefault()
    onOpen()
  }
  return <tr className="clickable" tabIndex={0} onClick={onOpen} onKeyDown={onKeyDown}>{children}</tr>
}

// Dùng <dialog> native để có sẵn phím Esc và giữ focus bên trong.
function Dialog({ className, title, onClose, children }: {
  className: string; title: ReactNode; onClose: () => void; children: ReactNode
}) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const dialog = ref.current!
    dialog.showModal()
    return () => dialog.close()
  }, [])
  return (
    <dialog ref={ref} className={className}
      // Sự kiện close đến trễ, bỏ qua nếu dialog đã được mở lại (StrictMode).
      onClose={(e) => { if (!e.currentTarget.open) onClose() }}
      onMouseDown={(e) => { if (e.target === e.currentTarget) onClose() }}>
      <div className="dialog-inner">
        <div className="dialog-head">
          <div className="dialog-title">{title}</div>
          <button type="button" className="icon-button" aria-label="Close" title="Close" onClick={onClose}><X size={18} /></button>
        </div>
        <div className="dialog-body">{children}</div>
      </div>
    </dialog>
  )
}

type DialogProps = { title: ReactNode; onClose: () => void; children: ReactNode }
export const Drawer = (props: DialogProps) => <Dialog className="drawer" {...props} />
export const Modal = (props: DialogProps) => <Dialog className="modal" {...props} />

export function Tabs({ tabs }: { tabs: { label: string; icon: LucideIcon; view: ReactNode }[] }) {
  const [active, setActive] = useState(0)
  return (
    <>
      <div className="tabs" role="tablist">
        {tabs.map(({ label, icon: Icon }, i) => (
          <button key={label} type="button" role="tab" aria-selected={i === active} onClick={() => setActive(i)}>
            <Icon size={16} />{label}
          </button>
        ))}
      </div>
      <div role="tabpanel">{tabs[active].view}</div>
    </>
  )
}

// Chưa có ảnh hoặc tải lỗi thì hiện chữ cái đầu.
export function Avatar({ name, large, src }: { name: string; large?: boolean; src?: string }) {
  const [failed, setFailed] = useState('')
  return (
    <span className={large ? 'avatar large' : 'avatar'} aria-hidden="true">
      {src && src !== failed ? <img src={src} alt="" onError={() => setFailed(src)} /> : name.slice(0, 1)}
    </span>
  )
}

// Ô đầu bảng: avatar, tên chính và dòng phụ.
export function Identity({ name, sub, large, src }: { name: string; sub?: ReactNode; large?: boolean; src?: string }) {
  return (
    <span className="identity">
      <Avatar name={name} large={large} src={src} />
      <span>
        <strong>{name}</strong>
        {sub && <span className="muted">{sub}</span>}
      </span>
    </span>
  )
}

export function EmptyState({ icon: Icon = Inbox, children }: { icon?: LucideIcon; children: ReactNode }) {
  return (
    <div className="empty">
      <Icon size={32} strokeWidth={1.5} />
      <p>{children}</p>
    </div>
  )
}

export const Loading = () => <p className="loading"><LoaderCircle size={16} className="spin" />Loading…</p>

export function Notice({ tone, children }: { tone: 'ok' | 'bad'; children: ReactNode }) {
  const Icon = tone === 'ok' ? CircleCheck : CircleAlert
  return (
    <p className={'notice ' + tone} role={tone === 'ok' ? 'status' : 'alert'}>
      <Icon size={16} />{children}
    </p>
  )
}

export function Switch({ label, checked, disabled, onChange }: {
  label: string; checked: boolean; disabled?: boolean; onChange: (v: boolean) => void
}) {
  return (
    <button type="button" role="switch" aria-checked={checked} disabled={disabled} className="switch"
      onClick={() => onChange(!checked)}>
      <span className="track" aria-hidden="true"><span className="thumb" /></span>
      <span>{label}</span>
    </button>
  )
}

const toneIcons = { neutral: null, ok: CircleCheck, warn: Clock, bad: Ban }

export function Badge({ tone = 'neutral', icon, children }: {
  tone?: keyof typeof toneIcons; icon?: LucideIcon; children: ReactNode
}) {
  const Icon = icon ?? toneIcons[tone]
  return <span className={'badge ' + tone}>{Icon && <Icon size={12} />}{children}</span>
}

export function Field({ label, icon: Icon, ...props }: { label: string; icon?: LucideIcon } & InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label className="field">
      <span>{label}</span>
      <span className={Icon ? 'input-icon' : undefined}>
        {Icon && <Icon size={16} />}
        <input {...props} />
      </span>
    </label>
  )
}

export const messageOf = (e: unknown) => (e instanceof Error ? e.message : 'Request failed')

// useAction chạy một thao tác, giữ trạng thái đang chạy, lỗi và thông báo thành công.
export function useAction() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [done, setDone] = useState('')
  const run = async (fn: () => Promise<unknown>, success = '') => {
    setBusy(true); setError(''); setDone('')
    try {
      await fn()
      setDone(success)
      return true
    } catch (e) {
      setError(messageOf(e))
      return false
    } finally {
      setBusy(false)
    }
  }
  const status = (
    <>
      {error && <Notice tone="bad">{error}</Notice>}
      {done && <Notice tone="ok">{done}</Notice>}
    </>
  )
  return { busy, run, status }
}

// useLoad tải dữ liệu từ API và cho phép tải lại.
export function useLoad<T>(load: () => Promise<T>, deps: unknown[]) {
  const [data, setData] = useState<T>()
  const [error, setError] = useState('')
  const [version, setVersion] = useState(0)
  useEffect(() => {
    let current = true
    load().then(
      (v) => { if (current) { setData(v); setError('') } },
      (e) => { if (current) setError(messageOf(e)) },
    )
    return () => { current = false }
  }, [...deps, version])
  const reload = useCallback(() => setVersion((v) => v + 1), [])
  const status = error ? <Notice tone="bad">{error}</Notice>
    : data === undefined ? <Loading /> : null
  return { data, reload, status }
}

// Form gửi một lần, khóa nút khi đang chạy.
export function Form({ submit, icon: Icon, onSubmit, success, reset, children }: {
  submit: string; icon?: LucideIcon; onSubmit: (data: FormData) => Promise<unknown>
  success?: string; reset?: boolean; children: ReactNode
}) {
  const { busy, run, status } = useAction()
  const handle = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const element = e.currentTarget
    const form = new FormData(element)
    // reset: xóa ô nhập sau khi thành công để không gửi trùng.
    void run(() => onSubmit(form), success).then((ok) => { if (ok && reset) element.reset() })
  }
  return (
    <form onSubmit={handle} className="form">
      {children}
      {status}
      <div>
        <button className="button primary" disabled={busy}>
          {busy ? <LoaderCircle size={16} className="spin" /> : Icon && <Icon size={16} />}{submit}
        </button>
      </div>
    </form>
  )
}
