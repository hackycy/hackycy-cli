import type { FormEvent } from 'react'
import type { Environment, EnvironmentRole, Member, MemberChange, MemberReceipt, User } from './api'
import type { LiveBus } from './live'
import { RefreshCw, UserPlus, Users } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Button } from '../shared/components/ui/button'
import { Input } from '../shared/components/ui/input'
import * as api from './api'
import LeavePrompt from './leave'

const roles: Record<EnvironmentRole, string> = { viewer: '只读者', editor: '配置编辑者', administrator: '环境管理员' }

const issues: Record<string, string> = {
  environment_forbidden: '仅环境管理员可变更本环境成员。',
  user_not_found: '未找到该准确用户名对应的账号。',
  invalid_role: '请选择只读者、配置编辑者或环境管理员。',
  invalid_request: '请检查填写的用户名和角色。',
  idempotency_conflict: '请求标识已用于其他操作，请先核对原请求。',
}

interface Props {
  environment: Environment
  user: User
  csrf: string
  disabled: boolean
  refresh: () => Promise<void>
  onChanged: () => Promise<void>
  bus: LiveBus
}

interface Confirm {
  username: string
  key: string
}

export default function Members({ environment, user, csrf, disabled, refresh, onChanged, bus }: Props) {
  const [members, setMembers] = useState<Member[]>()
  const [loadError, setLoadError] = useState('')
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [receipt, setReceipt] = useState<MemberReceipt>()
  const [pending, setPending] = useState<MemberChange>()
  const [confirm, setConfirm] = useState<Confirm>()
  const [busy, setBusy] = useState(false)
  const [dirty, setDirty] = useState(false)
  const form = useRef<HTMLFormElement>(null)
  const sequence = useRef(0)
  const action = useRef(0)
  const writing = useRef(false)
  const canManage = environment.role === 'administrator'

  async function load() {
    if (!canManage)
      return
    const id = ++sequence.current
    try {
      const { members } = await api.listMembers(environment.environmentId)
      if (id === sequence.current) {
        setMembers(members)
        setLoadError('')
      }
    }
    catch (err) {
      if (id !== sequence.current)
        return
      setMembers(undefined)
      setConfirm(undefined)
      const code = err instanceof api.SessionError ? err.message : ''
      if (code === 'environment_forbidden') {
        setLoadError('仅环境管理员可查看和变更本环境成员。')
      }
      else if (code === 'environment_not_found') {
        setLoadError('环境不存在或无权访问。')
      }
      else {
        setLoadError('无法核实成员列表，请检查会话后刷新。')
        if (code !== 'session_unavailable')
          await refresh()
      }
    }
  }

  useEffect(() => {
    if (canManage && !disabled && !writing.current)
      void load()
    return () => {
      ++sequence.current
    }
  }, [user.userId, user.administrator, environment.environmentId, environment.role, disabled, canManage])

  useEffect(() => {
    ++action.current
    return () => {
      ++action.current
      ++sequence.current
    }
  }, [environment.environmentId, environment.role, user.administrator])

  useEffect(() => {
    if (canManage)
      return
    setMembers(undefined)
    setConfirm(undefined)
    setPending(undefined)
    setReceipt(undefined)
    setNotice('')
    setError('')
    setDirty(false)
  }, [canManage, environment.environmentId])

  useEffect(() => {
    if (!canManage)
      return
    return bus.subscribe((event) => {
      if (disabled || writing.current)
        return
      if (!event || event.type === 'members')
        void load()
    })
  }, [bus, disabled, canManage])

  async function submit(change: MemberChange) {
    if (writing.current || disabled)
      return
    writing.current = true
    const id = ++action.current
    setBusy(true)
    setError('')
    setNotice('')
    setConfirm(undefined)
    try {
      const result = await api.saveMember(csrf, environment.environmentId, change)
      if (id !== action.current)
        return
      setPending(undefined)
      setReceipt(result)
      let message: string
      if (change.action === 'revoke')
        message = result.changed ? `已撤销 ${result.username} 的环境角色` : `${result.username} 没有显式环境角色`
      else
        message = result.changed ? `已设置 ${result.username} 的角色为${roles[result.role ?? 'viewer']}` : `${result.username} 的角色未变化`
      if (result.notice === 'last_environment_administrator')
        message += '。已撤销最后一位显式环境管理员，总控管理员仍负责管理本环境'
      if (result.replayed)
        message += '（原请求结果）'
      setNotice(`${message}。`)
      if (change.action === 'set') {
        form.current?.reset()
        setDirty(false)
      }
      await onChanged()
      await load()
    }
    catch (err) {
      if (id !== action.current)
        return
      const code = err instanceof api.SessionError ? err.message : ''
      if (err instanceof api.SessionError && code === 'environment_forbidden') {
        setMembers(undefined)
        setConfirm(undefined)
        setPending(undefined)
        setError(`${issues[code]} 请求 ID 为 ${err.requestId}。`)
        await refresh()
        await onChanged()
      }
      else if (err instanceof api.SessionError && issues[code]) {
        setPending(undefined)
        setError(`${issues[code]} 请求 ID 为 ${err.requestId}。`)
        if (code === 'user_not_found')
          form.current?.querySelector('input')?.focus()
      }
      else if (err instanceof api.SessionError && code !== 'session_unavailable') {
        setMembers(undefined)
        setPending(undefined)
        await refresh()
        await onChanged()
      }
      else {
        setPending(change)
        setError('无法确认保存结果，请检查主控和审计状态，再用原请求核对。')
      }
    }
    finally {
      writing.current = false
      setBusy(false)
    }
  }

  function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy || disabled || pending)
      return
    const data = new FormData(event.currentTarget)
    const username = String(data.get('username') ?? '')
    const role = String(data.get('role') ?? 'viewer') as EnvironmentRole
    void submit({ action: 'set', username, role, key: crypto.randomUUID() })
  }

  function setRole(member: Member, role: EnvironmentRole) {
    if (busy || disabled || pending || role === member.role)
      return
    void submit({ action: 'set', username: member.username, role, key: crypto.randomUUID() })
  }

  function remove(username: string) {
    if (busy || disabled || pending)
      return
    setConfirm({ username, key: crypto.randomUUID() })
  }

  const blocked = disabled || busy || !!pending

  if (!canManage) {
    return (
      <section className="grid min-w-0 content-start gap-5">
        <h1 className="text-2xl font-semibold">环境成员</h1>
        <p role="alert" className="text-sm wrap-anywhere text-red-700 dark:text-red-300">仅环境管理员可查看和变更本环境成员。</p>
      </section>
    )
  }

  return (
    <section className="grid min-w-0 content-start gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">环境成员</h1>
        <Button variant="ghost" disabled={blocked} onClick={() => load()}>
          <RefreshCw size={15} aria-hidden />
          刷新成员
        </Button>
      </div>
      <p className="text-sm leading-6 text-zinc-600 dark:text-zinc-400">
        这里只显示
        {' '}
        {environment.name}
        {' '}
        的显式成员与角色。环境管理员可按准确用户名为已有账号分配本环境角色，不影响其总控身份或其他环境。
      </p>
      {notice && (
        <section role="status" className="grid gap-2 rounded-xl border border-teal-600/30 bg-teal-50 p-4 text-sm wrap-anywhere text-teal-950 dark:bg-teal-950 dark:text-teal-100">
          <strong>{notice}</strong>
          {receipt && (
            <span className="text-xs">
              请求 ID
              <code id="memberRequestId">{receipt.requestId}</code>
            </span>
          )}
        </section>
      )}
      {error && (
        <section role="alert" className="grid gap-2 rounded-xl border border-red-300 bg-red-50 p-4 text-sm wrap-anywhere text-red-950 dark:border-red-900 dark:bg-red-950 dark:text-red-100">
          <strong>{error}</strong>
          {pending && <Button className="w-fit" disabled={busy || disabled} onClick={() => submit(pending)}>核对原请求</Button>}
        </section>
      )}
      {loadError && <p role="alert" className="text-sm wrap-anywhere text-red-700 dark:text-red-300">{loadError}</p>}
      {members && (
        <>
          <form
            ref={form}
            onSubmit={add}
            onInput={(event) => {
              const fields = new FormData(event.currentTarget)
              setDirty(String(fields.get('username') ?? '') !== '' || String(fields.get('role') ?? 'viewer') !== 'viewer')
            }}
            className="grid gap-3 rounded-xl border border-zinc-200 bg-white p-5 shadow-sm dark:border-zinc-800 dark:bg-zinc-900"
          >
            <h2 className="flex items-center gap-2 font-semibold">
              <UserPlus size={16} aria-hidden />
              授予或变更角色
            </h2>
            <div className="flex flex-wrap items-end gap-3">
              <label className="grid min-w-0 grow gap-2 text-sm font-medium">
                准确用户名
                <Input id="memberUsername" name="username" autoComplete="off" required className="h-10 border-zinc-300 bg-transparent dark:border-zinc-600" readOnly={blocked} placeholder="已有用户的准确用户名" />
              </label>
              <label className="grid gap-2 text-sm font-medium">
                环境角色
                <select id="memberRole" name="role" defaultValue="viewer" disabled={blocked} className="h-10 rounded-md border border-zinc-300 bg-transparent px-3 text-sm dark:border-zinc-600">
                  <option value="viewer">只读者</option>
                  <option value="editor">配置编辑者</option>
                  <option value="administrator">环境管理员</option>
                </select>
              </label>
              <Button variant="default" id="saveMember" type="submit" className="h-10" disabled={blocked}>
                {pending ? '核对原请求' : '授予角色'}
              </Button>
            </div>
            <p className="text-xs leading-5 text-zinc-500 dark:text-zinc-400">角色变更立即生效，不退出其他环境；撤销最后一位显式环境管理员时会提示由总控管理员负责。</p>
            <LeavePrompt form={form} dirty={dirty} origin={`${environment.name} · 环境成员`} />
          </form>
          {members.length === 0
            ? <p className="text-sm text-zinc-600 dark:text-zinc-400">本环境暂无显式成员。</p>
            : (
                <ul className="divide-y divide-zinc-200 rounded-xl border border-zinc-200 bg-white shadow-sm dark:divide-zinc-800 dark:border-zinc-800 dark:bg-zinc-900">
                  {members.map(member => (
                    <li key={`${member.userId}:${member.role}`} data-member-username={member.username} data-member-role={member.role} className="grid gap-3 p-5">
                      <div className="flex flex-wrap items-center gap-2 text-sm">
                        <Users size={16} aria-hidden className="text-teal-600" />
                        <strong className="text-base wrap-anywhere">{member.username}</strong>
                        {member.username === user.username && <span className="text-zinc-500">（本人）</span>}
                        <span className="rounded bg-zinc-100 px-2 py-1 text-xs dark:bg-zinc-800">{roles[member.role]}</span>
                        <code className="text-xs break-all text-zinc-500 dark:text-zinc-400">{member.userId}</code>
                      </div>
                      {confirm?.username === member.username
                        ? (
                            <div className="grid gap-3 rounded-lg bg-zinc-100 p-3 text-sm dark:bg-zinc-800">
                              <p>
                                {`确认撤销 ${member.username} 在 ${environment.name} 的环境角色？`}
                                {member.role === 'administrator' && '若这是最后一位显式环境管理员，总控管理员将接管管理职责。'}
                              </p>
                              <div className="flex flex-wrap gap-2">
                                <Button id="confirmMemberRemove" variant="default" disabled={busy || disabled} onClick={() => submit({ action: 'revoke', username: confirm.username, key: confirm.key })}>
                                  确认移除
                                </Button>
                                <Button variant="ghost" disabled={busy || disabled} onClick={() => setConfirm(undefined)}>取消</Button>
                              </div>
                            </div>
                          )
                        : (
                            <div className="flex flex-wrap items-center gap-2">
                              <select
                                aria-label={`${member.username} 的环境角色`}
                                data-member-role-select
                                defaultValue={member.role}
                                disabled={blocked}
                                className="h-9 rounded-md border border-zinc-300 bg-transparent px-2 text-sm dark:border-zinc-600"
                              >
                                <option value="viewer">只读者</option>
                                <option value="editor">配置编辑者</option>
                                <option value="administrator">环境管理员</option>
                              </select>
                              <Button
                                variant="ghost"
                                data-action="save-member-role"
                                disabled={blocked}
                                onClick={(event) => {
                                  const select = event.currentTarget.parentElement?.querySelector('select')
                                  if (select)
                                    setRole(member, select.value as EnvironmentRole)
                                }}
                              >
                                保存角色
                              </Button>
                              <Button variant="ghost" data-action="remove-member" disabled={blocked} className="text-red-600 dark:text-red-400" onClick={() => remove(member.username)}>
                                移除
                              </Button>
                            </div>
                          )}
                    </li>
                  ))}
                </ul>
              )}
        </>
      )}
    </section>
  )
}
