import { Network, ShieldCheck } from 'lucide-react'
import { useState } from 'react'
import { Button } from '../shared/components/ui/button'
import { checkSession } from './api'

const messages = {
  idle: '访问环境和 Host 配置前，需要确认当前会话。',
  checking: '正在检查当前会话…',
  available: '已连接主控，当前会话有效。',
  signedOut: '当前未登录，请先登录主控。',
  unavailable: '会话服务暂不可用，请稍后重试。',
}

export default function Console() {
  const [status, setStatus] = useState<keyof typeof messages>('idle')

  async function check() {
    setStatus('checking')
    setStatus(await checkSession())
  }

  return (
    <main className="grid min-h-dvh place-items-center bg-zinc-50 p-5 text-zinc-950 dark:bg-zinc-950 dark:text-zinc-50">
      <section className="w-full max-w-md rounded-2xl border border-zinc-200 bg-white p-7 shadow-sm sm:p-10 dark:border-zinc-800 dark:bg-zinc-900">
        <div className="flex items-center gap-2 font-mono text-sm font-semibold tracking-widest text-teal-700 dark:text-teal-400">
          <Network aria-hidden size={20} />
          HACKYCY CLI
        </div>
        <h1 className="mt-7 text-2xl font-semibold">代理管理台</h1>
        <p role="status" className="mt-2 text-sm leading-6 text-zinc-600 dark:text-zinc-400">{messages[status]}</p>
        <Button variant="default" className="mt-6 h-10 w-full" disabled={status === 'checking'} onClick={check}>
          <ShieldCheck aria-hidden size={16} />
          {status === 'unavailable' ? '重新检查' : '检查会话'}
        </Button>
      </section>
    </main>
  )
}
