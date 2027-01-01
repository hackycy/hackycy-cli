export interface User {
  username: string
  userId: string
  administrator: boolean
  idleSeconds: number
  lifetimeSeconds: number
  issuedAt: string
  expiresAt: string
}

export interface Session {
  status: 'signed_out' | 'password_change_required' | 'authenticated'
  csrfToken: string
}

export class SessionError extends Error {
  constructor(code: string, readonly requestId: string) {
    super(code)
  }
}

async function request<T>(path: string, csrfToken?: string, data?: object): Promise<T> {
  const response = await fetch(`/api/v1/${path}`, {
    mode: 'same-origin',
    credentials: 'same-origin',
    redirect: 'error',
    cache: 'no-store',
    signal: AbortSignal.timeout(10_000),
    method: data ? 'POST' : 'GET',
    headers: data
      ? { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken ?? '' }
      : { Accept: 'application/json' },
    body: data ? JSON.stringify(data) : undefined,
  })
  const result = await response.json()
  if (!response.ok)
    throw new SessionError(result.error?.code, result.requestId)
  return result
}

export const initialize = () => request<Session>('session')
export const login = (token: string, username: string, password: string) => request<Session>('login', token, { username, password })
export const me = () => request<{ user: User }>('me')
export const activity = (token: string) => request<{ user: User }>('activity', token, {})
export const changePassword = (token: string, currentPassword: string, newPassword: string) => request<{ cleanupPending: boolean }>('password', token, { currentPassword, newPassword })
export const logout = (token: string, scope: 'current' | 'all') => request('logout', token, { scope })
