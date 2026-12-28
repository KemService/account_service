// Lớp duy nhất gọi API. Web không tự quyết định nghiệp vụ, chỉ hiển thị kết quả.
// Mã trong error_code mà web cần nhận ra; UNKNOWN_ERROR dùng khi phản hồi không có mã.
const UNAUTHENTICATED = 'UNAUTHENTICATED'
const UNKNOWN_ERROR = 'ERROR'

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) {
    super(message)
  }
}

export async function api<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api/admin' + path, {
    method,
    headers: { 'X-Requested-With': 'XMLHttpRequest', 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const json = await res.json().catch(() => null)
  if (!res.ok || !json?.success) {
    if (res.status === 401 && json?.error_code === UNAUTHENTICATED) window.dispatchEvent(new Event('signed-out'))
    throw new ApiError(res.status, json?.error_code || UNKNOWN_ERROR, json?.error_message || 'Request failed')
  }
  return json.data as T
}

export type Admin = {
  id: string; username: string; display_name: string; email: string; is_root: boolean
  status: 'pending' | 'active' | 'disabled'; can_read: boolean; can_write: boolean
  can_manage_keys: boolean; created_at: string; last_login_at: string | null
}
export type Player = {
  id: string; username: string; display_name: string; email: string; created_at: string; banned: boolean
  archived_at: string | null; deletable_at: string | null; deletable: boolean; is_guest: boolean
  email_verified: boolean
}
export type Game = { id: string; code: string; name: string; active: boolean; max_user_data_kb: number }
export type Ban = {
  id: string; game_id: string | null; reason: string; note: string; expires_at: string | null
  created_at: string; created_by: string; lifted_at: string | null; lifted_by: string; active: boolean
}
export type ServiceKey = { id: string; name: string; description: string; active: boolean; created_at: string }
export type SocialProvider = {
  provider: 'google' | 'facebook' | 'apple'; enabled: boolean; client_ids: string[]
  has_secret: boolean; team_id: string; key_id: string; updated_at: string | null
}
export type SmtpSettings = {
  enabled: boolean; host: string; port: number; security: 'starttls' | 'tls' | 'none'; username: string
  has_password: boolean; from_address: string; from_name: string; updated_at: string
}
export type Identities = { has_password: boolean; providers: string[]; is_guest: boolean }
export type Config = { guest_login_enabled: boolean; account_archive_days: number; updated_at: string }
export type Session = {
  id: string; ip: string; user_agent: string; created_at: string; last_used_at: string; current: boolean
}
export type BanEntry = Ban & { player_id: string; username: string }
export type GameData = {
  id: string; player_id: string; username: string; game_id: string; user_data: unknown; updated_at: string
}
export type AuditEntry = {
  id: number; actor_name: string; action: string; target_type: string; target_id: string
  details: unknown; ip: string; created_at: string
}
export type List<T> = { items: T[]; total: number; page: number; page_size: number }

export const time = (v: string | null) => (v ? new Date(v).toLocaleString('en-GB') : '—')


export const apiUrls = () => api<{ public_url: string; internal_url: string }>('GET', '/api-urls')

// allGames gom mọi trang game cho ô chọn phạm vi ban và tra tên game.
export async function allGames() {
  const games: Game[] = []
  for (let page = 1; ; page++) {
    const result = await api<List<Game>>('GET', `/games?page=${page}&page_size=100`)
    games.push(...result.items)
    if (result.items.length === 0 || games.length >= result.total) return games
  }
}
