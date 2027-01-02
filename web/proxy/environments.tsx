import type { FormEvent, ReactNode } from 'react'
import type { Environment, EnvironmentEdit, EnvironmentReceipt, User } from './api'
import type { LiveBus } from './live'
import { ArrowLeft, ArrowRight, Globe, Layers, Monitor, Network, Pencil, RefreshCw, ScrollText, Server, Users } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Button } from '../shared/components/ui/button'
import { Input } from '../shared/components/ui/input'
import * as api from './api'
import LeavePrompt from './leave'
import { connectEvents } from './live'
import Members from './members'

const roles = { viewer: '只读者', editor: '配置编辑者', administrator: '环境管理员' }
const issues: Record<string, string> = {
  invalid_environment_name: '请输入有效的环境名称，不能只含空白或含有控制字符。',
  environment_name_taken: '环境名称已被使用。请更换名称，本机与远端不能重名。',
  invalid_request: '请检查名称和描述，请求内容不能超过 8192 字节。',
  idempotency_conflict: '请求标识已用于其他操作，请先核对原请求。',
  user_not_found: '初始管理员用户名不存在，请核对已有用户的准确用户名。',
  duplicate_administrator: '初始管理员用户名不能重复。',
}

interface Props {
  user: User
  csrf: string
  refresh: () => Promise<void>
  bus: LiveBus
  paused?: boolean
  children: ReactNode
}

const panel = 'min-w-0 rounded-xl border border-zinc-200 bg-white shadow-sm dark:border-zinc-800 dark:bg-zinc-900'
const muted = 'text-sm leading-6 text-zinc-600 dark:text-zinc-400'
const link = 'flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium hover:bg-zinc-100 dark:hover:bg-zinc-800 aria-current:bg-teal-50 aria-current:text-teal-800 dark:aria-current:bg-teal-950 dark:aria-current:text-teal-300'

export default function Environments({ user, csrf, refresh, bus, paused, children }: Props) {
  const path = window.location.pathname
  const [, id, host] = path.match(/^\/environments\/([\w-]+)\/hosts(?:\/([\w-]+))?$/) ?? []
  const [, membersId] = path.match(/^\/environments\/([\w-]+)\/members$/) ?? []
  const environmentId = id ?? membersId
  const members = !!membersId
  const directory = path === '/' || path === '/environments'
  const [environment, setEnvironment] = useState<Environment>()
  const [missing, setMissing] = useState(false)
  const [editing, setEditing] = useState(false)
  const [list, setList] = useState<Environment[]>()
  const [offline, setOffline] = useState(false)
  const [mode, setMode] = useState<'local' | 'remote'>()
  const [receipt, setReceipt] = useState<EnvironmentReceipt>()
  const [streamEpoch, setStreamEpoch] = useState(0)
  const sequence = useRef(0)
  const streamClosed = useRef(false)
  const blocked = offline || !!paused

  async function load() {
    const version = ++sequence.current
    try {
      const result = environmentId ? await api.getEnvironment(environmentId) : await api.listEnvironments()
      if (sequence.current !== version)
        return
      if ('environment' in result) {
        setEnvironment(result.environment)
        if (streamClosed.current) {
          streamClosed.current = false
          setStreamEpoch(previous => previous + 1)
        }
      }
      else {
        setList(result.environments)
      }
      setMissing(false)
      setOffline(false)
    }
    catch (error) {
      if (sequence.current !== version)
        return
      setOffline(true)
      setList(undefined)
      if (!(error instanceof api.SessionError) || error.message === 'session_unavailable')
        return
      setEnvironment(undefined)
      setEditing(false)
      setReceipt(undefined)
      if (error.message === 'environment_not_found') {
        streamClosed.current = false
        setMissing(true)
        setOffline(false)
        return
      }
      void refresh()
    }
  }

  useEffect(() => {
    if (paused)
      setOffline(true)
    else if (directory || environmentId)
      void load()
    return () => {
      ++sequence.current
    }
  }, [user.userId, user.administrator, directory, environmentId, paused])

  useEffect(() => {
    if (!user.administrator) {
      setEditing(false)
      setMode(undefined)
    }
  }, [user.administrator])

  useEffect(() => {
    return bus.subscribe(() => {
      if (directory || environmentId)
        void load()
    })
  }, [bus, directory, environmentId])

  const liveEnvironment = environment?.environmentId
  useEffect(() => {
    if (!liveEnvironment || liveEnvironment !== environmentId)
      return
    let active = true
    const stop = connectEvents(`/api/v1/environments/${liveEnvironment}/events`, {
      onNotify() {
        bus.emit()
      },
      onReconnect() {
        bus.emit()
      },
      onDisconnect(closed) {
        if (!active)
          return
        if (closed) {
          streamClosed.current = true
          void load()
          return
        }
        setOffline(true)
      },
    }, { environmentId: liveEnvironment })
    return () => {
      active = false
      stop()
    }
  }, [bus, liveEnvironment, environmentId, streamEpoch])

  function start(kind: 'local' | 'remote') {
    setMode(kind)
    setReceipt(undefined)
  }

  function saved(result: EnvironmentReceipt) {
    setMode(undefined)
    setEditing(false)
    setReceipt(result)
    void load()
  }

  const unavailable = blocked && (
    <section role="alert" className="flex flex-wrap items-center gap-3 rounded-xl bg-amber-50 p-4 text-sm text-amber-950 dark:bg-amber-950 dark:text-amber-100">
      无法核实环境权限，已暂停编辑。请检查连接。
      <Button onClick={refresh}>重新检查</Button>
    </section>
  )

  if (environmentId && !environment && !missing) {
    return (
      <main className="mx-auto grid max-w-md gap-4 p-6">
        {unavailable || <p role="status">正在核对环境权限…</p>}
        <a href="/environments" data-destination="总控 · 环境管理">返回总控</a>
      </main>
    )
  }

  if (environment) {
    const hosts = `/environments/${environment.environmentId}/hosts`
    return (
      <main className="min-h-dvh bg-zinc-50 text-zinc-950 dark:bg-zinc-950 dark:text-zinc-50">
        <header className="sticky top-0 z-10 border-b border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
          <div className="mx-auto flex max-w-6xl items-center gap-3 px-4 py-4">
            <Layers className="shrink-0 text-teal-600" size={20} aria-hidden />
            <strong className="truncate" title={environment.name}>{environment.name}</strong>
            <span className="text-zinc-400">/</span>
            <span className="shrink-0 text-sm">{editing ? '环境设置' : members ? '环境成员' : 'Hosts'}</span>
          </div>
        </header>
        <div className="mx-auto grid max-w-6xl gap-5 px-4 py-6 lg:grid-cols-[12rem_minmax(0,1fr)]">
          <nav aria-label="环境工作区" className="flex flex-wrap gap-1 self-start lg:grid">
            <a className={link} href="/environments" data-destination="总控 · 环境管理">
              <ArrowLeft size={16} />
              返回总控
            </a>
            <a className={link} href={hosts} data-destination={`${environment.name} · Hosts`} aria-current={!editing && !members ? 'page' : undefined}>
              <Server size={16} />
              Hosts
            </a>
            {environment.role === 'administrator' && (
              <a className={link} href={`/environments/${environment.environmentId}/members`} data-destination={`${environment.name} · 环境成员`} aria-current={members && !editing ? 'page' : undefined}>
                <Users size={16} />
                环境成员
              </a>
            )}
            {user.administrator && (
              <button id="editEnvironment" disabled={blocked} className={link} type="button" aria-current={editing ? 'page' : undefined} onClick={() => setEditing(true)}>
                <Pencil size={16} />
                环境设置
              </button>
            )}
          </nav>
          <div className="grid min-w-0 content-start gap-5">
            {unavailable}
            {editing && user.administrator
              ? <EnvironmentForm mode="edit" environment={environment} csrf={csrf} disabled={blocked} onSave={saved} cancel={() => setEditing(false)} refresh={refresh} />
              : members
                ? <Members environment={environment} user={user} csrf={csrf} disabled={blocked} refresh={refresh} onChanged={load} bus={bus} />
                : (
                    <>
                      <h1 className="text-2xl font-semibold">Hosts</h1>
                      {receipt && <Saved receipt={receipt} label={receipt.changed ? '已更新环境' : '环境信息未变化'} />}
                      <section className={`${panel} grid gap-3 p-5 wrap-anywhere`}>
                        <h2 className="font-semibold">{environment.name}</h2>
                        <Summary environment={environment} />
                      </section>
                      <section className={`${panel} grid justify-items-center gap-3 px-4 py-14 text-center`}>
                        <Server aria-hidden className="text-teal-600" size={28} />
                        {host
                          ? (
                              <>
                                <h2>Host 不存在或无权访问。</h2>
                                <a href={hosts} className={link}>返回 Hosts</a>
                              </>
                            )
                          : (
                              <>
                                <h2>暂无 Host</h2>
                                <p className={muted}>此环境尚未配置转发规则。</p>
                              </>
                            )}
                      </section>
                    </>
                  )}
          </div>
        </div>
      </main>
    )
  }

  return (
    <main className="min-h-dvh bg-zinc-50 text-zinc-950 dark:bg-zinc-950 dark:text-zinc-50">
      <header className="border-b border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
        <div className="mx-auto flex max-w-6xl items-center gap-3 px-4 py-4">
          <Network aria-hidden size={22} className="shrink-0 text-teal-600" />
          <span className="font-mono text-sm font-semibold tracking-widest">HACKYCY CLI</span>
          <span className="text-zinc-400">/</span>
          <span className="text-sm font-medium">总控</span>
        </div>
      </header>
      <div className="mx-auto grid max-w-6xl gap-5 px-4 py-6 lg:grid-cols-[12rem_minmax(0,1fr)]">
        <nav aria-label="总控" className="flex flex-wrap gap-1 self-start lg:grid">
          <a className={link} href="/environments" aria-current={directory ? 'page' : undefined}>
            <Layers size={16} />
            环境管理
          </a>
          {user.administrator && (
            <>
              <a className={link} href="/users">
                <Users size={16} />
                用户管理
              </a>
              <a className={link} href="/audit" aria-current={path === '/audit' ? 'page' : undefined}>
                <ScrollText size={16} />
                全局审计
              </a>
            </>
          )}
        </nav>
        <div className="grid min-w-0 content-start gap-5">
          {directory
            ? (
                <>
                  <div className="flex items-center justify-between">
                    <h1 className="text-2xl font-semibold">环境管理</h1>
                    <Button variant="ghost" disabled={paused} onClick={load}>
                      <RefreshCw size={15} />
                      刷新列表
                    </Button>
                  </div>
                  {unavailable}
                  {user.administrator && list && !mode && !blocked && (
                    <section className={`${panel} grid gap-3 p-5`}>
                      <h2 className="font-semibold">{list.length ? '创建环境' : '创建第一个环境'}</h2>
                      <p className={muted}>创建后可以长期保持未绑定。主控不会自动连接或接管 Caddy。</p>
                      <div className="flex flex-wrap gap-3">
                        <Button id="local" variant="default" onClick={() => start('local')}>
                          <Monitor size={16} />
                          本机接入
                        </Button>
                        <Button id="remote" onClick={() => start('remote')}>
                          <Globe size={16} />
                          添加远端
                        </Button>
                      </div>
                    </section>
                  )}
                  {user.administrator && mode && (
                    <EnvironmentForm mode={mode} csrf={csrf} disabled={!list || blocked} onSave={saved} cancel={() => setMode(undefined)} refresh={refresh} />
                  )}
                  {receipt && <Saved receipt={receipt} label="已创建环境" />}
                  {list && !list.length && !user.administrator && <p>暂无获权环境，请联系管理员。</p>}
                  {!!list?.length && (
                    <ul className={`${panel} divide-y divide-zinc-200 dark:divide-zinc-800`}>
                      {list.map(e => (
                        <li key={e.environmentId} className="grid gap-2 p-5 wrap-anywhere">
                          <a className="flex w-fit items-center gap-2 font-semibold text-teal-800 hover:underline dark:text-teal-300" href={`/environments/${e.environmentId}/hosts`} data-destination={`${e.name} · Hosts`}>
                            {e.name}
                            <ArrowRight className="shrink-0" size={16} />
                          </a>
                          <Summary environment={e} />
                        </li>
                      ))}
                    </ul>
                  )}
                </>
              )
            : (
                <section className={`${panel} grid gap-3 p-5`}>
                  <h1 className="text-xl font-semibold">{path === '/audit' && user.administrator ? '全局审计' : '代理管理台'}</h1>
                  <p role="status">{missing ? '环境不存在或无权访问。请选择获权环境。' : user.administrator ? '账号、会话和环境创建操作由主控记录。审计查询尚未开放。' : '此页面仅对总控管理员开放。'}</p>
                </section>
              )}
          {children}
        </div>
      </div>
    </main>
  )
}

function Summary({ environment }: { environment: Environment }) {
  return (
    <>
      <p className={muted}>
        {roles[environment.role]}
        {' '}
        ·
        {' '}
        {environment.bound ? '已绑定' : '未绑定'}
      </p>
      {environment.description && <p className="text-sm whitespace-pre-wrap">{environment.description}</p>}
      <code className="text-xs text-zinc-500 dark:text-zinc-400">{environment.environmentId}</code>
    </>
  )
}

function Saved({ label, receipt }: { label: string, receipt: EnvironmentReceipt }) {
  return (
    <p role="status" className="text-sm wrap-anywhere text-teal-800 dark:text-teal-300">
      {label}
      {receipt.replayed && '（原请求结果）'}
      {' '}
      · 请求 ID
      {' '}
      <code>{receipt.requestId}</code>
    </p>
  )
}

interface FormProps {
  csrf: string
  disabled: boolean
  mode: 'local' | 'remote' | 'edit'
  environment?: Environment
  onSave: (result: EnvironmentReceipt) => void
  cancel: () => void
  refresh: Props['refresh']
}

function EnvironmentForm({ mode, environment, csrf, disabled, onSave, cancel, refresh }: FormProps) {
  const [dirty, setDirty] = useState(false)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [pending, setPending] = useState<EnvironmentEdit>()
  const form = useRef<HTMLFormElement>(null)
  const active = useRef(true)
  useEffect(() => () => {
    active.current = false
  }, [])

  async function send(change: EnvironmentEdit) {
    if (busy || disabled)
      return
    setBusy(true)
    setError('')
    try {
      const receipt = await api.saveEnvironment(csrf, change)
      if (active.current)
        onSave(receipt)
    }
    catch (error) {
      if (!active.current)
        return
      if (error instanceof api.SessionError && error.message !== 'session_unavailable') {
        const issue = issues[error.message]
        setPending(undefined)
        if (issue) {
          setError(`${issue} 请求 ID 为 ${error.requestId}。`)
          form.current?.querySelector('input')?.focus()
        }
        else {
          void refresh()
        }
      }
      else {
        setPending(change)
        setError('无法确认保存结果，请检查主控和审计状态，再用原请求核对。')
      }
    }
    finally {
      setBusy(false)
    }
  }

  function track(event: FormEvent<HTMLFormElement>) {
    const fields = new FormData(event.currentTarget)
    setDirty(fields.get('name') !== (environment?.name ?? '') || fields.get('description') !== (environment?.description ?? '')
      || (!environment && fields.get('administrators') !== ''))
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const change: EnvironmentEdit = { environmentId: environment?.environmentId, name: String(fields.get('name')), description: String(fields.get('description')), key: crypto.randomUUID() }
    if (!environment) {
      change.administrators = String(fields.get('administrators') ?? '').split(/\r?\n/).map(name => name.trim()).filter(Boolean)
    }
    void send(pending ?? change)
  }

  return (
    <form ref={form} onInput={track} onSubmit={submit} className={`${panel} grid gap-4 p-5`}>
      <h2 className="font-semibold">{environment ? '编辑环境信息' : mode === 'local' ? '本机接入' : '添加远端'}</h2>
      {!environment && (
        <p className={muted}>
          {mode === 'local' ? '之后由主控在本机检查 Caddy，无需 Agent。' : '之后在远端主机启动 Agent，主动连接主控。'}
          本次只创建未绑定环境。
        </p>
      )}
      <label className="grid min-w-0 gap-2 text-sm font-medium">
        环境名称
        <Input defaultValue={environment?.name} name="name" id="environmentName" required autoComplete="off" readOnly={disabled || busy || !!pending} className="h-10 border-zinc-300 dark:border-zinc-600" />
      </label>
      <label className="grid min-w-0 gap-2 text-sm font-medium">
        描述（选填）
        <textarea defaultValue={environment?.description} name="description" id="description" rows={2} readOnly={disabled || busy || !!pending} className="rounded-md border border-zinc-300 p-3 dark:border-zinc-600" />
      </label>
      {!environment && (
        <label className="grid min-w-0 gap-2 text-sm font-medium">
          初始环境管理员（选填）
          <textarea name="administrators" id="administrators" rows={2} autoComplete="off" readOnly={disabled || busy || !!pending} placeholder="已有用户名，每行一个" className="rounded-md border border-zinc-300 p-3 dark:border-zinc-600" />
          <span className="text-xs font-normal leading-5 text-zinc-500 dark:text-zinc-400">创建者凭总控身份管理新环境，不另增加显式角色。此处按准确用户名授予已有用户本环境管理员角色，多个用户名每行一个。</span>
        </label>
      )}
      {error && <p role="alert" className="text-sm wrap-anywhere text-red-700 dark:text-red-300">{error}</p>}
      <div className="flex flex-wrap gap-2">
        <Button variant="default" type="submit" id="saveEnvironment" disabled={busy || disabled}>{pending ? '核对原请求' : environment ? '保存修改' : '创建环境'}</Button>
        <Button variant="ghost" data-destination={environment ? `${environment.name} · Hosts` : '总控 · 环境管理'} onClick={cancel} disabled={busy}>取消</Button>
      </div>
      <LeavePrompt form={form} dirty={dirty} origin={environment?.name ?? '总控 · 创建环境'} />
    </form>
  )
}
