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

async function request<T>(path: string, csrfToken?: string, data?: object, key?: string, method = data ? 'POST' : 'GET'): Promise<T> {
  const response = await fetch(`/api/v1/${path}`, {
    mode: 'same-origin',
    credentials: 'same-origin',
    redirect: 'error',
    cache: 'no-store',
    signal: AbortSignal.timeout(10_000),
    method,
    headers: {
      Accept: 'application/json',
      ...(data && { 'Content-Type': 'application/json' }),
      ...(method !== 'GET' && { 'X-CSRF-Token': csrfToken ?? '' }),
      ...(key && { 'Idempotency-Key': key }),
    },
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

export interface Account {
  userId: string
  username: string
  administrator: boolean
  enabled: boolean
  passwordChangeRequired: boolean
}

export type UserAction = 'create' | 'reset-password' | 'grant-administrator' | 'revoke-administrator' | 'disable' | 'enable' | 'force-logout' | 'delete'

export interface UserChange {
  action: UserAction
  username: string
  userId?: string
  key: string
}

export interface Receipt {
  requestId: string
  userId: string
  changed: boolean
  replayed: boolean
  temporaryPassword?: string
}

export const listUsers = () => request<{ users: Account[] }>('users')

export function changeUser(csrf: string, { action, userId, username, key }: UserChange) {
  if (action === 'create')
    return request<Receipt>('users', csrf, { username }, key)
  if (action === 'delete')
    return request<Receipt>(`users/${userId}`, csrf, undefined, key, 'DELETE')
  return request<Receipt>(`users/${userId}/${action}`, csrf, {}, key)
}

export interface Environment {
  environmentId: string
  name: string
  description: string
  role: 'viewer' | 'editor' | 'administrator'
  bound: boolean
}

export interface EnvironmentEdit {
  name: string
  description: string
  key: string
  environmentId?: string
}

export interface EnvironmentReceipt {
  requestId: string
  environmentId: string
  changed: boolean
  replayed: boolean
  deduplicateUntil: string
}

export const listEnvironments = () => request<{ environments: Environment[] }>('environments')

export function saveEnvironment(csrf: string, { name, description, key, environmentId }: EnvironmentEdit) {
  const path = environmentId ? `environments/${environmentId}` : 'environments'
  return request<EnvironmentReceipt>(path, csrf, { name, description }, key, environmentId ? 'PUT' : 'POST')
}

export const getEnvironment = (id: string) => request<{ environment: Environment }>(`environments/${id}`)
