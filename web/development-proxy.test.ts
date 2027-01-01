import type { Server } from 'node:http'
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { createServer } from 'node:http'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { developmentApps } from './vite.config'

interface DevelopmentApp {
  mode: keyof typeof developmentApps
  defaultPort: number
  shellPaths: string[]
  title: string
  proxyPaths: string[]
}

const apps: DevelopmentApp[] = [
  { mode: 'diff', defaultPort: 5173, shellPaths: ['/', '/deep/link', '/proxy/deep/link'], title: 'HACKYCY CLI — DIFF SERVER', proxyPaths: ['/api/fixture', '/mcp/fixture'] },
  { mode: 'fs', defaultPort: 5174, shellPaths: ['/', '/browse/documents'], title: 'HACKYCY CLI - FILE BROWSER', proxyPaths: ['/api/fixture', '/files/fixture', '/thumbnails/fixture'] },
  { mode: 'proxy', defaultPort: 5175, shellPaths: ['/', '/users', '/audit', '/environments', '/environments/env_A/hosts', '/environments/env_A/hosts/h-42?tab=details'], title: 'HACKYCY CLI · 代理管理台', proxyPaths: ['/api', '/api?test=1', '/api/v1/me'] },
]

describe.sequential('development proxy modes', () => {
  it('preserves the browser origin, CSRF credentials and streamed user events', async () => {
    const port = await reservePort()
    const origin = `http://127.0.0.1:${port}`
    const backend = createServer((req, res) => {
      if (req.headers.origin !== `http://${req.headers.host}` || req.headers.cookie !== 'session=fixture') {
        res.writeHead(403).end('origin')
        return
      }
      if (req.method === 'POST') {
        if (req.headers['x-csrf-token'] !== 'bound') {
          res.writeHead(403).end('csrf')
          return
        }
        res.writeHead(204, { 'Set-Cookie': 'session=next; HttpOnly; SameSite=Strict' }).end()
        return
      }
      res.writeHead(200, { 'Content-Type': 'text/event-stream' })
      res.write(`id: ${req.headers['last-event-id']}\ndata: ${req.url}\n\n`)
    })
    const { vite } = await startWithBackend('proxy', backend, port)
    let output = ''
    for (const stream of [vite.stdout, vite.stderr]) {
      stream.on('data', (chunk) => {
        output += chunk
      })
    }
    try {
      await waitForServer(port)
      const headers = { origin, cookie: 'session=fixture' }
      const post = (extra: Record<string, string>) => request(port, '/api/v1/users', { method: 'POST', headers: { ...headers, ...extra } })
      const ok = await post({ 'X-CSRF-Token': 'bound' })
      expect(ok.status).toBe(204)
      expect(ok.headers.get('set-cookie')).toContain('session=next; HttpOnly; SameSite=Strict')
      const cross = await post({ 'origin': 'http://localhost:7777', 'X-CSRF-Token': 'bound' })
      expect(cross.status).toBe(403)
      expect(cross.headers.has('access-control-allow-origin')).toBe(false)
      expect(await cross.text()).toBe('origin')
      const missing = await post({})
      expect(missing.status).toBe(403)
      expect(await missing.text()).toBe('csrf')

      for (const path of ['/api/v1/me/events', '/api/v1/environments/env_A/events?since=16']) {
        const stream = await request(port, path, { headers: { ...headers, 'Last-Event-ID': '16' } })
        expect(stream.headers.get('content-type')).toBe('text/event-stream')
        const reader = stream.body!.getReader()
        const first = await reader.read()
        await reader.cancel()
        expect(new TextDecoder().decode(first.value)).toBe(`id: 16\ndata: ${path}\n\n`)
      }

      backend.close()
      backend.closeAllConnections()
      expect((await request(port, '/api/v1/me?token=sensitive-marker')).status).toBe(502)
    }
    finally {
      await stopProcess(vite)
      backend.close()
      backend.closeAllConnections()
    }
    expect(output).not.toContain('sensitive-marker')
  }, 30_000)

  for (const app of apps) {
    it(`serves ${app.mode} through its strict port, HMR shell, and reserved proxies`, async () => {
      expect(developmentApps[app.mode].port).toBe(app.defaultPort)
      const port = await reservePort()
      const backend = createServer((request, response) => {
        response.setHeader('Content-Type', 'application/json')
        response.end(JSON.stringify({ host: request.headers.host, path: request.url, origin: request.headers.origin ?? null }))
      })
      const { vite, backendURL } = await startWithBackend(app.mode, backend, port)

      try {
        await waitForServer(port)
        const second = startVite(app.mode, backendURL, port)
        const secondExit = await waitForExit(second, 5_000)
        expect(secondExit.code).toBe(1)

        for (const path of app.shellPaths) {
          const response = await request(port, path)
          expect(response.status).toBe(200)
          expect(response.headers.get('content-type')).toContain('text/html')
          const head = await request(port, path, { method: 'HEAD' })
          expect(head.status, path).toBe(200)
          expect(head.headers.get('content-type')).toContain('text/html')
          expect(await head.text()).toBe('')
          if (app.mode === 'proxy') {
            expect(head.headers.get('cache-control')).toBe('no-store')
            expect(response.headers.get('cache-control')).toBe('no-store')
            expect(response.headers.get('content-security-policy')).toContain('connect-src \'self\'')
            expect(response.headers.get('referrer-policy')).toBe('no-referrer')
            expect(response.headers.get('x-content-type-options')).toBe('nosniff')
          }
          const body = await response.text()
          expect(body).toContain(app.title)
          expect(body).toContain('/@vite/client')
        }

        for (const path of app.proxyPaths) {
          const response = await request(port, path)
          expect(response.status).toBe(200)
          await expect(response.json()).resolves.toEqual({ host: app.mode === 'proxy' ? `127.0.0.1:${port}` : new URL(backendURL).host, path, origin: null })
        }

        if (app.mode === 'proxy') {
          expect((await request(port, '/', { method: 'POST' })).status).toBe(405)
          for (const path of ['/proxy/', '/fs/', '/dist/proxy/index.html', '/unknown', '/apiary', '/environments/env_A/unknown', '/environments/env_A/hosts/missing.js', '/environments/a%2Fb/hosts'])
            expect((await request(port, path)).status, path).toBe(404)
        }
        expect((await request(port, '/proxy/index.html')).status).toBe(404)
        expect((await request(port, '/assets/missing.js')).status).toBe(404)
        expect((await request(port, '/diff/index.html')).status).toBe(app.mode === 'diff' ? 200 : 404)
      }
      finally {
        await stopProcess(vite)
        await new Promise<void>(resolve => backend.close(() => resolve()))
      }
    }, 30_000)
  }
})

async function startWithBackend(mode: DevelopmentApp['mode'], backend: Server, port: number) {
  backend.listen(0, '127.0.0.1')
  await once(backend, 'listening')
  const address = backend.address()
  if (!address || typeof address === 'string')
    throw new Error('development proxy backend did not expose a TCP address')
  const backendURL = `http://127.0.0.1:${address.port}`
  return { vite: startVite(mode, backendURL, port), backendURL }
}

function startVite(mode: DevelopmentApp['mode'], backend: string, port: number) {
  return spawn(process.execPath, [resolve(import.meta.dirname, 'node_modules/vite/bin/vite.js'), '--mode', mode, '--host', '127.0.0.1', '--port', String(port)], {
    cwd: import.meta.dirname,
    env: { ...process.env, YCY_WEB_BACKEND: backend },
    stdio: 'pipe',
  })
}

async function waitForServer(port: number): Promise<void> {
  const timeout = Date.now() + 10_000
  while (Date.now() < timeout) {
    try {
      const response = await request(port, '/')
      if (response.status !== 502)
        return
    }
    catch {
      // The Vite process has not bound its strict port yet.
    }
    await delay(50)
  }
  throw new Error(`Vite development server did not listen on ${port}`)
}

async function waitForExit(process: ReturnType<typeof spawn>, timeout: number): Promise<{ code: number | null }> {
  const exit = once(process, 'exit').then(([code]) => ({ code: code as number | null }))
  return Promise.race([
    exit,
    delay(timeout).then(() => {
      process.kill('SIGTERM')
      throw new Error('second Vite process did not reject an occupied strict port')
    }),
  ])
}

async function stopProcess(process: ReturnType<typeof spawn>): Promise<void> {
  if (process.exitCode !== null)
    return
  const exit = once(process, 'exit')
  process.kill('SIGTERM')
  await Promise.race([exit, delay(5_000)])
}

async function reservePort(): Promise<number> {
  const server = createServer()
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  const address = server.address()
  if (!address || typeof address === 'string')
    throw new Error('could not reserve a local development port')
  await new Promise<void>(resolve => server.close(() => resolve()))
  return address.port
}

function request(port: number, path: string, init?: RequestInit): Promise<Response> {
  return fetch(`http://127.0.0.1:${port}${path}`, { ...init, signal: AbortSignal.timeout(2_000) })
}

function delay(milliseconds: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, milliseconds))
}
