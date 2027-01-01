import type { Plugin, ProxyOptions } from 'vite'
import { randomBytes } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import process from 'node:process'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

const userAPIPrefix = '/api'
const userAPI = new RegExp(`^${userAPIPrefix}(?:[/?]|$)`)

export const developmentApps = {
  diff: { entry: '/diff/index.html', port: 5173, proxy: ['/api', '/mcp'] },
  fs: { entry: '/fs/index.html', port: 5174, proxy: ['/api', '/files', '/thumbnails'] },
  proxy: { entry: '/proxy/index.html', port: 5175, proxy: [userAPIPrefix] },
} as const

type AppMode = keyof typeof developmentApps

function selectedApp(mode: string): AppMode {
  return mode in developmentApps ? mode as AppMode : 'diff'
}

function isReservedRoute(mode: AppMode, pathname: string): boolean {
  return developmentApps[mode].proxy.some(prefix => pathname === prefix || pathname.startsWith(`${prefix}/`))
}

function isShellRoute(mode: AppMode, pathname: string): boolean {
  if (mode === 'diff')
    return true
  return pathname === '/' || pathname === '/browse' || pathname.startsWith('/browse/')
}

const proxyPage = new RegExp(readFileSync(resolve(import.meta.dirname, 'proxy/pages.txt'), 'utf8').trim())
const noncePlaceholder = '__YCY_VITE_NONCE__'

function proxyDevelopmentShell(): Plugin {
  const entry = developmentApps.proxy.entry
  return {
    name: 'ycy-proxy-development-shell',
    configureServer(server) {
      server.middlewares.use(async (request, response, next) => {
        const url = request.url ?? ''
        if (userAPI.test(url))
          return next()

        response.setHeader('Referrer-Policy', 'no-referrer')
        response.setHeader('X-Content-Type-Options', 'nosniff')
        const path = url.split('?', 1)[0] ?? ''
        if (!proxyPage.test(path)) {
          // Let Vite transform source modules and serve HMR, never another HTML entry.
          if (/^\/(?:@|__|node_modules\/|(?:shared|proxy)\/.+\.(?:tsx?|css)$)/.test(path) && !path.endsWith('.html'))
            return next()
          response.writeHead(404).end()
          return
        }
        if (request.method !== 'GET' && request.method !== 'HEAD') {
          response.writeHead(405, { Allow: 'GET, HEAD' }).end()
          return
        }

        try {
          const source = await readFile(resolve(server.config.root, entry.slice(1)), 'utf8')
          const html = await server.transformIndexHtml(entry, source, request.url)
          const nonce = randomBytes(16).toString('base64')
          response.writeHead(200, {
            'Content-Type': 'text/html; charset=utf-8',
            'Cache-Control': 'no-store',
            'Content-Security-Policy': `default-src 'self'; script-src 'self' 'nonce-${nonce}'; style-src 'self' 'nonce-${nonce}'; connect-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'`,
          })
          response.end(html.replaceAll(noncePlaceholder, nonce))
        }
        catch (error) {
          next(error)
        }
      })
    },
  }
}

function developmentShellPlugin(mode: AppMode): Plugin {
  if (mode === 'proxy')
    return proxyDevelopmentShell()
  const app = developmentApps[mode]
  return {
    name: `ycy-${mode}-development-shell`,
    configureServer(server) {
      server.middlewares.use((request, response, next) => {
        if (!request.url || (request.method !== 'GET' && request.method !== 'HEAD')) {
          next()
          return
        }
        const url = new URL(request.url, 'http://vite.local')
        if (isReservedRoute(mode, url.pathname) || url.pathname.startsWith('/assets/') || url.pathname.startsWith('/@') || url.pathname.startsWith('/__') || url.pathname.startsWith('/node_modules/')) {
          next()
          return
        }
        if (url.pathname === developmentApps.proxy.entry || (mode === 'fs' && url.pathname.startsWith('/proxy/'))) {
          response.writeHead(404).end()
          return
        }
        if (url.pathname.startsWith('/diff/') || url.pathname.startsWith('/fs/')) {
          if (!url.pathname.startsWith(app.entry.slice(0, app.entry.lastIndexOf('/') + 1))) {
            response.statusCode = 404
            response.end()
            return
          }
          next()
          return
        }
        if (isShellRoute(mode, url.pathname))
          request.url = `${app.entry}${url.search}`
        next()
      })
    },
  }
}

export default defineConfig(({ mode, command }) => {
  const selected = selectedApp(mode)
  const app = developmentApps[selected]
  const isProxy = selected === 'proxy'
  const backend = process.env.YCY_WEB_BACKEND ?? `http://127.0.0.1:${isProxy ? 1206 : app.port + 1000}`
  const proxy: Record<string, ProxyOptions> = selected === 'fs'
    ? { '^/api/(?:directory|canvas/images|open-containing-folder)(?:\\?|$)': { target: backend } }
    : {}
  if (isProxy) {
    proxy[userAPI.source] = {
      target: backend,
      changeOrigin: false,
      configure(proxy) {
        // Vite logs the original URL on a failed connection, including the query.
        proxy.on('error', (_error, request) => {
          request.url = userAPIPrefix
        })
      },
    }
  }
  else {
    for (const path of app.proxy)
      proxy[path] = { target: backend, changeOrigin: true }
  }

  return {
    plugins: [developmentShellPlugin(selected), react(), tailwindcss()],
    appType: 'mpa',
    html: isProxy && command === 'serve' ? { cspNonce: noncePlaceholder } : undefined,
    base: '/',
    publicDir: false,
    build: {
      outDir: 'dist',
      emptyOutDir: true,
      manifest: true,
      assetsDir: 'assets',
      assetsInlineLimit: 0,
      rollupOptions: {
        input: {
          diff: resolve(import.meta.dirname, 'diff/index.html'),
          fs: resolve(import.meta.dirname, 'fs/index.html'),
          proxy: resolve(import.meta.dirname, 'proxy/index.html'),
        },
      },
    },
    server: {
      port: app.port,
      strictPort: true,
      cors: isProxy ? false : undefined,
      proxy,
    },
    test: {
      environment: 'node',
      include: ['**/*.test.ts', '**/*.test.tsx'],
    },
  }
})
