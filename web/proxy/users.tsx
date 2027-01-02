import type { FormEvent } from 'react'
import type { Account, Receipt, User, UserAction, UserChange } from './api'
import type { LiveBus } from './live'
import { ArrowLeft, RefreshCw, ShieldCheck, UserPlus } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Button } from '../shared/components/ui/button'
import { Input } from '../shared/components/ui/input'
import * as api from './api'

const actions: Record<UserAction, { label: string, success: string, confirmation: string }> = {
  'create': { label: '新建用户', success: '已创建账号', confirmation: '' },
  'reset-password': { label: '重置密码', success: '已重置密码', confirmation: '旧密码及全部会话将失效。请及时交付新的临时密码。' },
  'grant-administrator': { label: '授予总控权限', success: '已授予总控权限', confirmation: '重新登录后可管理全部账号及所有环境。' },
  'revoke-administrator': { label: '撤销总控权限', success: '已撤销总控权限', confirmation: '全部会话将失效。重新登录后仅保留显式授予的环境角色。' },
  'disable': { label: '禁用账号', success: '已禁用账号', confirmation: '全部会话将失效。重新启用前无法登录。' },
  'enable': { label: '启用账号', success: '已启用账号', confirmation: '将恢复登录和原有权限，旧会话仍然失效。' },
  'force-logout': { label: '强制下线', success: '已强制下线', confirmation: '结束该用户的全部会话，用户可以重新登录。' },
  'delete': { label: '删除账号', success: '已删除账号', confirmation: '永久删除账号，撤销全部会话和授权。同名新用户不会继承历史或权限。' },
}

const errors: Record<string, string> = {
  last_administrator: '必须至少保留一位已启用且完成改密的总控管理员。',
  invalid_username: '用户名限 1 至 64 个字符，不能含控制字符或首尾空白。',
  invalid_request: '请检查填写的内容。',
  username_taken: '用户名已被使用，请选择其他名称。',
  user_not_found: '账号已不存在，请刷新列表。',
  idempotency_conflict: '请求键冲突，请先核对原操作结果。',
  restriction_pending: '账号访问已阻断，永久撤权待核实。请联系运维人员核查。',
}

function intent(action: UserAction, username: string, userId?: string): UserChange {
  return { action, username, userId, key: crypto.randomUUID() }
}

interface Props {
  user: User
  csrf: string
  refresh: () => Promise<void>
  bus: LiveBus
  paused?: boolean
}

export default function UserDirectory({ user, csrf, refresh, bus, paused }: Props) {
  const createForm = useRef<HTMLFormElement>(null)
  const [loadError, setLoadError] = useState(false)
  const [accounts, setAccounts] = useState<Account[]>()
  const [confirm, setConfirm] = useState<UserChange>()
  const [pending, setPending] = useState<UserChange>()
  const [receipt, setReceipt] = useState<Receipt>()
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const sequence = useRef(0)
  const action = useRef(0)
  const writing = useRef(false)
  const disabled = busy || !!pending || !!receipt?.temporaryPassword || !!paused

  async function load() {
    const id = ++sequence.current
    try {
      const { users } = await api.listUsers()
      if (id === sequence.current) {
        setAccounts(users)
        setLoadError(false)
      }
    }
    catch (error) {
      if (id === sequence.current) {
        setAccounts(undefined)
        setConfirm(undefined)
        setLoadError(true)
        if (error instanceof api.SessionError && error.message !== 'session_unavailable') {
          setReceipt(undefined)
          setNotice('')
          await refresh()
        }
      }
    }
  }

  useEffect(() => () => {
    ++sequence.current
    ++action.current
  }, [])

  useEffect(() => {
    return bus.subscribe(() => {
      if (!paused && !writing.current)
        void load()
    })
  }, [bus, paused])

  useEffect(() => {
    if (!paused && !writing.current)
      void load()
  }, [user.userId, user.administrator, paused])

  async function submit(change: UserChange) {
    if (writing.current)
      return
    const id = ++action.current
    writing.current = true
    setBusy(true)
    setConfirm(undefined)
    setNotice('')
    setReceipt(undefined)
    try {
      const result = await api.changeUser(csrf, change)
      if (id !== action.current)
        return
      setPending(undefined)
      setReceipt(result)
      if (change.action === 'create')
        createForm.current?.reset()
      const outcome = result.changed ? actions[change.action].success : '账号状态未变化'
      setNotice(`${change.username} · ${outcome}${result.replayed ? '（原请求结果）' : ''}`)
      if (change.userId === user.userId && result.changed) {
        setAccounts(undefined)
        if (!result.temporaryPassword)
          await refresh()
        return
      }
      await load()
    }
    catch (error) {
      if (id !== action.current)
        return
      const code = error instanceof api.SessionError ? error.message : ''
      if (error instanceof api.SessionError && errors[code]) {
        setPending(undefined)
        setNotice(`${errors[code]} 请求 ID 为 ${error.requestId}。`)
        if (change.action === 'create')
          createForm.current?.querySelector('input')?.focus()
      }
      else if (error instanceof api.SessionError && code !== 'session_unavailable') {
        setAccounts(undefined)
        await refresh()
      }
      else {
        setPending(change)
        setNotice('操作结果未确认。请使用原请求核对，临时密码无法再次显示。')
      }
    }
    finally {
      writing.current = false
      setBusy(false)
    }
  }

  function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const username = String(new FormData(form).get('username') ?? '')
    void submit(intent('create', username))
  }

  function controls(account: Account) {
    const options: UserAction[] = [
      'reset-password',
      account.administrator ? 'revoke-administrator' : 'grant-administrator',
      account.enabled ? 'disable' : 'enable',
    ]
    if (account.enabled && account.userId !== user.userId)
      options.push('force-logout')
    options.push('delete')
    return options.map(action => (
      <Button
        key={action}
        variant="ghost"
        className={`px-2 hover:bg-zinc-100 dark:hover:bg-zinc-800 ${action === 'delete' ? 'text-red-600 dark:text-red-400' : ''}`}
        disabled={disabled}
        data-action={action}
        onClick={() => setConfirm(intent(action, account.username, account.userId))}
      >
        {actions[action].label}
      </Button>
    ))
  }

  return (
    <main className="min-h-dvh bg-zinc-50 px-4 py-8 text-zinc-950 sm:py-14 dark:bg-zinc-950 dark:text-zinc-50">
      <div className="mx-auto grid max-w-5xl gap-6">
        <a href="/" className="flex w-fit items-center gap-2 text-sm font-medium text-teal-700 hover:underline dark:text-teal-400">
          <ArrowLeft size={16} aria-hidden />
          返回总控
        </a>
        <div className="flex items-center justify-between">
          <h1 className="text-2xl font-semibold">用户管理</h1>
          <Button variant="ghost" disabled={busy} onClick={() => load()}>
            <RefreshCw size={15} aria-hidden />
            刷新列表
          </Button>
        </div>
        <form ref={createForm} onSubmit={create} className="flex flex-wrap items-end gap-3">
          <label className="grid min-w-0 grow gap-2 text-sm font-medium">
            用户名
            <Input className="h-10 border-zinc-300 bg-white dark:border-zinc-700 dark:bg-zinc-900" id="newUsername" name="username" autoComplete="off" required disabled={!accounts} readOnly={disabled} placeholder="输入新用户的登录名" />
          </label>
          <Button variant="default" id="createUser" type="submit" className="h-10" disabled={disabled || !accounts}>
            <UserPlus size={16} aria-hidden />
            新建用户
          </Button>
        </form>
        {notice && (
          <section role="status" className="grid gap-2 rounded-xl border border-teal-600/30 bg-teal-50 p-4 text-sm wrap-anywhere text-teal-950 dark:bg-teal-950 dark:text-teal-100">
            <strong>{notice}</strong>
            {receipt && (
              <span className="text-xs">
                请求 ID
                <code id="requestId">{receipt.requestId}</code>
              </span>
            )}
            {receipt?.temporaryPassword && (
              <>
                <p>临时密码仅显示一次，请安全交付。首次登录须改密。</p>
                <code id="temporaryPassword" className="w-fit rounded bg-white px-2 py-1 text-base break-all select-all dark:bg-zinc-900">{receipt.temporaryPassword}</code>
                <Button
                  id="dismissReceipt"
                  className="w-fit"
                  onClick={() => {
                    setReceipt(undefined)
                    setNotice('')
                    void refresh()
                    void load()
                  }}
                >
                  我已保存
                </Button>
              </>
            )}
            {pending && <Button className="w-fit" disabled={busy} onClick={() => submit(pending)}>核对原请求</Button>}
          </section>
        )}
        {paused && <p role="alert">连接已中断，已暂停操作。请检查连接后刷新列表。</p>}
        {loadError && <p role="alert">无法核实账号列表，请检查会话后刷新。</p>}
        <ul className="divide-y divide-zinc-200 rounded-xl border border-zinc-200 bg-white shadow-sm dark:divide-zinc-800 dark:border-zinc-800 dark:bg-zinc-900">
          {accounts?.map(account => (
            <li key={account.userId} data-user-id={account.userId} className="grid gap-3 p-5">
              <div className="flex flex-wrap items-center gap-2 text-sm">
                <strong className="text-base wrap-anywhere">{account.username}</strong>
                {account.userId === user.userId && <span className="text-zinc-500">（本人）</span>}
                {account.administrator && <ShieldCheck size={16} aria-hidden className="text-teal-600" />}
                {account.administrator ? '总控管理员' : '普通用户'}
                <span className="rounded bg-zinc-100 px-2 py-1 text-xs dark:bg-zinc-800">{account.enabled ? '已启用' : '已禁用'}</span>
                {account.passwordChangeRequired && <span className="text-amber-700 dark:text-amber-400">待改密</span>}
              </div>
              <code className="text-xs break-all text-zinc-500 dark:text-zinc-400">{account.userId}</code>
              {confirm?.userId === account.userId
                ? (
                    <div className="grid gap-3 rounded-lg bg-zinc-100 p-3 text-sm dark:bg-zinc-800">
                      <p>{actions[confirm.action].confirmation}</p>
                      <div className="flex flex-wrap gap-2">
                        <Button id="confirmAction" variant="default" onClick={() => submit(confirm)}>
                          确认
                          {actions[confirm.action].label}
                        </Button>
                        <Button variant="ghost" onClick={() => setConfirm(undefined)}>取消</Button>
                      </div>
                    </div>
                  )
                : <div className="-mx-2 flex flex-wrap gap-1">{controls(account)}</div>}
            </li>
          ))}
        </ul>
      </div>
    </main>
  )
}
