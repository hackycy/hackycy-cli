import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'
import { verifyAssetGraph, verifyRequiredWorkerAssets } from './asset-graph.mjs'

const roots: string[] = []

afterEach(async () => {
  await Promise.all(roots.splice(0).map(root => rm(root, { force: true, recursive: true })))
})

async function graphFixture(): Promise<string> {
  const root = await mkdtemp(join(tmpdir(), 'ycy-asset-graph-'))
  roots.push(root)
  await Promise.all([
    mkdir(join(root, '.vite'), { recursive: true }),
    mkdir(join(root, 'assets'), { recursive: true }),
    mkdir(join(root, 'diff'), { recursive: true }),
    mkdir(join(root, 'fs'), { recursive: true }),
    mkdir(join(root, 'proxy'), { recursive: true }),
  ])
  await Promise.all([
    writeFile(join(root, '.vite/manifest.json'), JSON.stringify({
      'diff/index.html': { file: 'assets/diff.js' },
      'fs/index.html': { file: 'assets/fs.js' },
      'proxy/index.html': { file: 'assets/proxy.js', dynamicImports: ['proxy/app.tsx'] },
      'proxy/app.tsx': { file: 'assets/console.js', css: ['assets/console.css'] },
    })),
    writeFile(join(root, 'diff/index.html'), '<script src="/assets/diff.js"></script>'),
    writeFile(join(root, 'fs/index.html'), '<script src="/assets/fs.js"></script>'),
    writeFile(join(root, 'assets/diff.js'), 'new Worker("/assets/diff.worker.js")'),
    writeFile(join(root, 'assets/fs.js'), ''),
    writeFile(join(root, 'proxy/index.html'), '<script src="/assets/proxy.js"></script>'),
    writeFile(join(root, 'assets/proxy.js'), ''),
    writeFile(join(root, 'assets/console.js'), ''),
    writeFile(join(root, 'assets/console.css'), ''),
    writeFile(join(root, 'assets/diff.worker.js'), ''),
  ])
  return root
}

describe('vite asset graph', () => {
  it('accepts a complete three-entry graph including dynamic imports and worker assets', async () => {
    const root = await graphFixture()

    await expect(verifyAssetGraph(root)).resolves.toMatchObject({
      assets: ['assets/console.css', 'assets/console.js', 'assets/diff.js', 'assets/diff.worker.js', 'assets/fs.js', 'assets/proxy.js'],
      shells: ['diff/index.html', 'fs/index.html', 'proxy/index.html'],
    })
  })

  it.each(['diff', 'fs', 'proxy'])('requires the %s shell', async (app) => {
    const root = await graphFixture()
    await rm(join(root, app, 'index.html'))
    await expect(verifyAssetGraph(root)).rejects.toThrow(`missing required shell: dist/${app}/index.html`)
  })

  it('rejects missing dynamic dependencies of the console', async () => {
    const root = await graphFixture()
    await rm(join(root, 'assets/console.css'))
    await expect(verifyAssetGraph(root)).rejects.toThrow('asset is missing: assets/console.css')
  })

  it('fails closed for missing manifest output and stale assets', async () => {
    const root = await graphFixture()
    await rm(join(root, 'assets/fs.js'))
    await expect(verifyAssetGraph(root)).rejects.toThrow('asset is missing: assets/fs.js')

    await writeFile(join(root, 'assets/fs.js'), '')
    await writeFile(join(root, 'assets/stale.js'), '')
    await expect(verifyAssetGraph(root)).rejects.toThrow('unreferenced generated asset: assets/stale.js')
  })

  it('requires every current Monaco and Pierre worker artifact', () => {
    const assets = [
      'assets/css.worker-a.js',
      'assets/editor.worker-a.js',
      'assets/html.worker-a.js',
      'assets/json.worker-a.js',
      'assets/typescript.worker-a.js',
      'assets/editorWebWorkerMain-a.js',
      'assets/codicon-a.ttf',
      'assets/worker-portable-a.js',
    ]

    expect(() => verifyRequiredWorkerAssets({ assets })).not.toThrow()
    expect(() => verifyRequiredWorkerAssets({ assets: assets.slice(1) })).toThrow('Monaco CSS worker must appear exactly once')
  })
})
