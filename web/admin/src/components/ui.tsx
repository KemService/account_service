import { useCallback, useEffect, useState, type FormEvent, type ReactNode } from 'react'

// Card mở/đóng được, mỗi card một dòng. Nội dung chỉ được tải khi mở.
export function Card({ title, meta, open: initial = false, children }: {
  title: ReactNode; meta?: ReactNode; open?: boolean; children: ReactNode
}) {
  const [open, setOpen] = useState(initial)
  return (
    <section className={open ? 'card open' : 'card'}>
      <button type="button" className="card-head" aria-expanded={open} onClick={() => setOpen(!open)}>
        <span className="chevron" aria-hidden="true">›</span>
        <span className="card-title">{title}</span>
        <span className="card-meta">{meta}</span>
      </button>
      {open && <div className="card-body">{children}</div>}
    </section>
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

export function Badge({ tone = 'neutral', children }: { tone?: 'neutral' | 'ok' | 'warn' | 'bad'; children: ReactNode }) {
  return <span className={'badge ' + tone}>{children}</span>
}

export function Field({ label, ...props }: { label: string } & React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label className="field">
      <span>{label}</span>
      <input {...props} />
    </label>
  )
}

const messageOf = (e: unknown) => (e instanceof Error ? e.message : 'Request failed')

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
      {error && <p className="notice bad" role="alert">{error}</p>}
      {done && <p className="notice ok" role="status">{done}</p>}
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
  const status = error ? <p className="notice bad" role="alert">{error}</p>
    : data === undefined ? <p className="muted">Loading…</p> : null
  return { data, reload, status }
}

// Form gửi một lần, khóa nút khi đang chạy.
export function Form({ submit, onSubmit, success, reset, children }: {
  submit: string; onSubmit: (data: FormData) => Promise<unknown>; success?: string; reset?: boolean; children: ReactNode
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
      <div><button className="button primary" disabled={busy}>{submit}</button></div>
    </form>
  )
}

export function Pager({ page, size, total, onPage }: { page: number; size: number; total: number; onPage: (p: number) => void }) {
  const pages = Math.max(1, Math.ceil(total / size))
  if (pages === 1) return null
  return (
    <div className="row pager">
      <button className="button" disabled={page <= 1} onClick={() => onPage(page - 1)}>Previous</button>
      <span className="muted">Page {page} of {pages}</span>
      <button className="button" disabled={page >= pages} onClick={() => onPage(page + 1)}>Next</button>
    </div>
  )
}
