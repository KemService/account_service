import { useCallback, useEffect, useRef, useState } from 'react'
import { RefreshCw } from 'lucide-react'
import { api, type List } from '../api'
import { EmptyState, Loading, messageOf, Notice } from './ui'

// Offset phân trang có thể trả lại bản ghi cũ khi có bản ghi mới chen vào, nên lọc trùng theo id.
function unique<T extends { id: string | number }>(items: T[]) {
  return [...new Map(items.map((item) => [item.id, item])).values()]
}

// useInfinite nối dần các trang của một API danh sách. url đã có sẵn dấu "?".
export function useInfinite<T extends { id: string | number }>(url: string) {
  const [state, setState] = useState({ items: [] as T[], total: 0, more: true })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const pages = useRef(0)
  const busy = useRef(false)
  const generation = useRef(0)
  const retry = useRef(() => {})

  // fetchPages tải các trang from..to; replace thay toàn bộ danh sách thay vì nối thêm.
  const fetchPages = useCallback(async (from: number, to: number, replace: boolean) => {
    const mine = ++generation.current
    busy.current = true
    setLoading(true)
    setError('')
    try {
      const found: T[] = []
      let last = from
      let result: List<T>
      for (;;) {
        result = await api<List<T>>('GET', `${url}&page=${last}`)
        if (mine !== generation.current) return
        found.push(...result.items)
        if (last >= to || result.items.length === 0) break
        last++
      }
      pages.current = last
      const more = result.items.length > 0 && last * result.page_size < result.total
      const total = result.total
      setState((old) => ({ items: unique(replace ? found : [...old.items, ...found]), total, more }))
    } catch (e) {
      if (mine !== generation.current) return
      retry.current = () => void fetchPages(from, to, replace)
      setError(messageOf(e))
    } finally {
      if (mine === generation.current) {
        busy.current = false
        setLoading(false)
      }
    }
  }, [url])

  useEffect(() => {
    pages.current = 0
    setState({ items: [], total: 0, more: true })
    void fetchPages(1, 1, true)
    return () => { generation.current++ }
  }, [fetchPages])

  const loadMore = useCallback(() => {
    if (!busy.current) void fetchPages(pages.current + 1, pages.current + 1, false)
  }, [fetchPages])
  // reload tải lại đúng số trang đang hiển thị để giữ vị trí cuộn.
  const reload = useCallback(() => void fetchPages(1, Math.max(1, pages.current), true), [fetchPages])

  return { ...state, loading, error, loadMore, reload, retry: () => retry.current() }
}

type Infinite = ReturnType<typeof useInfinite<{ id: string | number }>>

// Cuối danh sách: tự tải trang kế khi cuộn tới gần.
export function InfiniteFooter({ list, empty }: {
  list: Pick<Infinite, 'total' | 'more' | 'loading' | 'error' | 'loadMore' | 'retry'> & { items: unknown[] }
  empty: string
}) {
  const sentinel = useRef<HTMLDivElement>(null)
  const { items, total, more, loading, error, loadMore } = list
  useEffect(() => {
    if (!more || loading || error) return
    // Tạo lại sau mỗi trang: nếu mốc vẫn nằm trong màn hình thì tải tiếp.
    const observer = new IntersectionObserver(
      (entries) => { if (entries[0].isIntersecting) loadMore() }, { rootMargin: '200px' })
    observer.observe(sentinel.current!)
    return () => observer.disconnect()
  }, [items.length, more, loading, error, loadMore])

  return (
    <div ref={sentinel} className="list-footer">
      {error ? (
        <>
          <Notice tone="bad">{error}</Notice>
          <button type="button" className="button" onClick={list.retry}><RefreshCw size={16} />Retry</button>
        </>
      ) : loading ? <Loading />
        : !more && items.length === 0 ? <EmptyState>{empty}</EmptyState>
        : <span className="muted">Showing {items.length} of {total}</span>}
    </div>
  )
}
