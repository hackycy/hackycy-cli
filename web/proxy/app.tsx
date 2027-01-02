import type { FormEvent } from 'react'
import type { Session, User } from './api'
import { ArrowRight, KeyRound, LogOut, Network, ShieldCheck } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Button } from '../shared/components/ui/button'
import { Input } from '../shared/components/ui/input'
import * as api from './api'
import Environments from './environments'
import { connectEvents, createLiveBus } from './live'
import UserDirectory from './users'

type View = Session & { user?: User, paused?: boolean }

async function readSession(session?: Session): Promise<View> {
  const current = session ?? await api.initialize()
  if (current.status === 'authenticated')
    return { ...current, ...await api.me() }
  return current
}

function Field({ name, label, completion }: { name: string, label: string, completion: string }) {
  return (
    <label className="grid gap-1.5 text-sm font-medium">
      {label}
      <Input
        id={name}
        name={name}
        autoComplete={completion}
        required
        type={name === 'username' ? 'text' : 'password'}
        className="h-10 border-zinc-300 bg-transparent dark:border-zinc-600"
      />
    </label>
  )
}

const errors: Record<string, string> = {
  unauthorized: '用户名或密码不正确，请重新输入。',
  wrong_password: '当前密码不正确，请重新输入。',
  invalid_password: '请使用与当前密码不同的非空密码，最长 72 字节。',
  invalid_request: '请检查填写的内容。',
}

export default function Console() {
  const [view, setView] = useState<View>()
  const [change, setChange] = useState(false)
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)
  const sequence = useRef(0)
  const writing = useRef(false)
  const lastActivity = useRef(0)
  const bus = useRef(createLiveBus()).current
  const streamClosed = useRef(false)
  const [streamEpoch, setStreamEpoch] = useState(0)
  const user = view?.user
  const required = view?.status === 'password_change_required'
  const editing = required || (user && change)
  const signedOut = view?.status === 'signed_out'

  async function refresh() {
    if (writing.current)
      return
    const id = ++sequence.current
    try {
      const current = await readSession()
      if (id === sequence.current) {
        if (streamClosed.current && current.user) {
          streamClosed.current = false
          setStreamEpoch(previous => previous + 1)
        }
        setView(current)
        if (!current.user)
          setChange(false)
      }
    }
    catch (error) {
      if (id !== sequence.current)
        return
      const transient = !(error instanceof api.SessionError) || error.message === 'session_unavailable'
      setView(previous => transient && previous?.user ? { ...previous, paused: true } : undefined)
    }
  }

  const viewStatus = view?.status
  const csrfToken = view?.csrfToken
  const userId = user?.userId

  useEffect(() => {
    if (viewStatus !== 'authenticated' || !csrfToken || !userId)
      return
    streamClosed.current = false
    return connectEvents('/api/v1/me/events', {
      onNotify(event) {
        bus.emit(event)
        void refresh()
      },
      onReconnect() {
        bus.emit()
        void refresh()
      },
      onDisconnect(closed) {
        if (closed) {
          streamClosed.current = true
          void refresh()
          return
        }
        setView(previous => previous?.user ? { ...previous, paused: true } : previous)
      },
    })
  }, [viewStatus, csrfToken, userId, streamEpoch])

  useEffect(() => {
    function offline() {
      ++sequence.current
      setView(previous => previous?.user ? { ...previous, paused: true } : previous)
    }
    function resume() {
      bus.emit()
      void refresh()
    }
    void refresh()
    window.addEventListener('offline', offline)
    window.addEventListener('focus', resume)
    window.addEventListener('online', resume)
    return () => {
      sequence.current++
      window.removeEventListener('offline', offline)
      window.removeEventListener('focus', resume)
      window.removeEventListener('online', resume)
    }
  }, [])

  useEffect(() => {
    if (!user || !view || view.paused)
      return
    const token = view.csrfToken
    async function interact(event: Event) {
      if (!event.isTrusted || document.hidden || writing.current || Date.now() - lastActivity.current < 30_000)
        return
      lastActivity.current = Date.now()
      const id = ++sequence.current
      try {
        const { user } = await api.activity(token)
        if (sequence.current === id)
          setView({ status: 'authenticated', csrfToken: token, user })
      }
      catch {
        if (sequence.current === id)
          void refresh()
      }
    }
    const events = ['keydown', 'pointerdown', 'wheel']
    events.forEach(name => window.addEventListener(name, interact, { passive: true }))
    const timer = window.setTimeout(refresh, Math.max(1000, Date.parse(user.expiresAt) - Date.now()))
    return () => {
      events.forEach(name => window.removeEventListener(name, interact))
      window.clearTimeout(timer)
    }
  }, [view, user])

  async function submit(action: 'login' | 'password' | 'current' | 'all', form?: HTMLFormElement) {
    if (!view || writing.current)
      return
    writing.current = true
    ++sequence.current
    setBusy(true)
    setMessage('')
    const data = form && new FormData(form)
    const field = (name: string) => String(data?.get(name) ?? '')
    try {
      if (action === 'login') {
        const session = await api.login(view.csrfToken, field('username'), field('password'))
        setView(await readSession(session))
        lastActivity.current = 0
      }
      else {
        let notice: string
        if (action === 'password') {
          if (field('newPassword') !== field('confirmPassword')) {
            setMessage('两次输入的新密码不一致。')
            return
          }
          const result = await api.changePassword(view.csrfToken, field('currentPassword'), field('newPassword'))
          notice = result.cleanupPending
            ? '密码已更新，请使用新密码登录。请联系运维人员清理已失效的初始密码文件。'
            : '密码已更新，所有会话已退出。请使用新密码登录。'
        }
        else {
          await api.logout(view.csrfToken, action)
          notice = action === 'current' ? '已退出当前会话。' : '已退出全部会话。'
        }
        setChange(false)
        setView(await readSession())
        setMessage(notice)
      }
    }
    catch (error) {
      const code = error instanceof api.SessionError ? error.message : ''
      if (error instanceof api.SessionError && code === 'logout_pending') {
        setView(undefined)
        setMessage(`当前访问已阻断，尚未确认永久退出。请联系运维人员核查，请求 ID 为 ${error.requestId}。`)
      }
      else if (errors[code] && (code !== 'unauthorized' || action === 'login')) {
        setMessage(errors[code])
      }
      else {
        setView(undefined)
        setMessage('会话已变化或操作结果未确认，请重新检查。')
      }
    }
    finally {
      writing.current = false
      setBusy(false)
    }
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void submit(signedOut ? 'login' : 'password', event.currentTarget)
  }

  if (view && user?.administrator && window.location.pathname === '/users')
    return <UserDirectory key={view.csrfToken} user={user} csrf={view.csrfToken} refresh={refresh} bus={bus} paused={view.paused} />

  const sessionActions = (
    <div className="mt-4 flex flex-wrap justify-between gap-2 border-t border-zinc-200 pt-4 dark:border-zinc-700">
      <Button id="logout" data-destination="退出当前会话" variant="ghost" disabled={busy} onClick={() => submit('current')}>
        <LogOut aria-hidden size={15} />
        退出当前会话
      </Button>
      <Button id="logoutAll" data-destination="退出全部会话" variant="ghost" disabled={busy} onClick={() => submit('all')}>退出全部会话</Button>
    </div>
  )

  if (view && user && !editing) {
    return (
      <Environments key={view.csrfToken} user={user} csrf={view.csrfToken} refresh={refresh} bus={bus} paused={view.paused}>
        <section className="min-w-0 rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
          <div className="grid gap-4">
            <h2 className="flex flex-wrap items-center gap-2 font-medium wrap-anywhere">
              <ShieldCheck aria-hidden size={18} className="text-teal-600" />
              {user.username}
              <span className="text-sm text-zinc-500">{user.administrator ? '总控管理员' : '普通用户'}</span>
            </h2>
            <dl className="grid gap-2 rounded-lg bg-zinc-100 p-4 text-sm dark:bg-zinc-800">
              <div className="flex flex-wrap justify-between gap-2">
                <dt>用户 ID</dt>
                <dd className="break-all font-mono text-xs">{user.userId}</dd>
              </div>
              <div className="flex flex-wrap justify-between gap-2">
                <dt>空闲时限</dt>
                <dd>
                  {user.idleSeconds / 3600}
                  {' '}
                  小时
                </dd>
              </div>
              <div className="flex flex-wrap justify-between gap-2">
                <dt>最长会话</dt>
                <dd>
                  {user.lifetimeSeconds / 3600}
                  {' '}
                  小时
                </dd>
              </div>
              <div className="flex flex-wrap justify-between gap-2">
                <dt>当前到期时间</dt>
                <dd>{new Date(user.expiresAt).toLocaleString('zh-CN')}</dd>
              </div>
            </dl>
            <Button variant="default" className="h-10" data-destination="修改密码" onClick={() => setChange(true)} disabled={busy}>
              <KeyRound size={16} aria-hidden />
              修改密码
            </Button>
          </div>
          {sessionActions}
        </section>
      </Environments>
    )
  }

  return (
    <main className="grid min-h-dvh place-items-center bg-zinc-50 p-5 text-zinc-950 dark:bg-zinc-950 dark:text-zinc-50">
      <section className="w-full max-w-md rounded-2xl border border-zinc-200 bg-white p-7 shadow-sm sm:p-10 dark:border-zinc-800 dark:bg-zinc-900">
        <div className="flex items-center gap-2 font-mono text-sm font-semibold tracking-widest text-teal-700 dark:text-teal-400">
          <Network aria-hidden size={20} />
          HACKYCY CLI
        </div>
        <h1 className="mt-7 text-2xl font-semibold">代理管理台</h1>
        {message && <p role="status" className="mt-3 wrap-anywhere text-sm leading-6 text-teal-800 dark:text-teal-300">{message}</p>}
        {!view && <Button className="mt-5 w-full" onClick={refresh}>重新检查会话</Button>}
        {(signedOut || editing) && (
          <form key={view?.status} className="mt-6 grid gap-4" onSubmit={handleSubmit}>
            {signedOut
              ? (
                  <>
                    <Field name="username" label="用户名" completion="username" />
                    <Field name="password" label="密码" completion="current-password" />
                  </>
                )
              : (
                  <>
                    <p className="text-sm leading-6 text-zinc-600 dark:text-zinc-300">
                      {required && '首次登录，请先修改初始或临时密码。'}
                      改密后，所有设备都需要重新登录。
                    </p>
                    <Field name="currentPassword" label="当前密码" completion="current-password" />
                    <Field name="newPassword" label="新密码" completion="new-password" />
                    <Field name="confirmPassword" label="确认新密码" completion="new-password" />
                  </>
                )}
            <Button type="submit" variant="default" disabled={busy} className="mt-1 h-10">
              {signedOut ? '登录主控' : '修改密码'}
              <ArrowRight aria-hidden size={16} />
            </Button>
            {user && <Button disabled={busy} variant="ghost" onClick={() => setChange(false)}>取消</Button>}
          </form>
        )}
        {required && sessionActions}
      </section>
    </main>
  )
}
