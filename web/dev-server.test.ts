import assert from 'node:assert/strict'
import { mkdirSync, mkdtempSync, realpathSync, rmSync, unlinkSync, writeFileSync } from 'node:fs'
import { createServer as createHttpServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { after, before, test } from 'node:test'
import { createServer, type ViteDevServer } from 'vite'
import { linkPackage } from './local-packages.ts'

const name = 'studio4-dev-server-test'
const upstream = createHttpServer((req, res) => res.end(`upstream ${req.method} ${req.url}`))
let linked: string
let vite: ViteDevServer
let origin: string

before(async () => {
  linked = realpathSync(mkdtempSync(join(tmpdir(), 'studio4-dev-server-')))
  writeFileSync(join(linked, 'package.json'), JSON.stringify({ name, exports: './index.js' }))
  writeFileSync(join(linked, 'index.js'), "import 'silica'")
  writeFileSync(join(linked, 'data.bin'), 'linked data')
  const silica = join(linked, 'node_modules', 'silica')
  mkdirSync(silica, { recursive: true })
  writeFileSync(join(silica, 'package.json'), JSON.stringify({ name: 'silica', main: 'index.js' }))
  writeFileSync(join(silica, 'index.js'), '')
  linkPackage(linked)

  await new Promise<void>((resolve) => upstream.listen(0, '127.0.0.1', resolve))
  process.env.STUDIO4_API_URL = `http://127.0.0.1:${(upstream.address() as AddressInfo).port}`
  vite = await createServer({
    root: import.meta.dirname,
    // 実行中の `pnpm dev` は既定のディレクトリを使用する.
    cacheDir: join(linked, 'cache'),
    logLevel: 'silent',
    server: { port: 0 },
  })
  await vite.listen()
  origin = `http://127.0.0.1:${(vite.httpServer!.address() as AddressInfo).port}`
})

after(async () => {
  await vite?.close()
  upstream.close()
  unlinkSync(join(import.meta.dirname, 'node_modules', name))
  rmSync(linked, { recursive: true })
})

for (const path of [
  '/lyell/api/v1alpha1/blobs/sha256/00',
  '/lyell.api.v1alpha1.ItemService/ListItems',
  '/lyell.api.v1alpha1.JobService/WatchJobs',
]) {
  test(`${path} が Go サーバにプロキシされる`, async () => {
    const res = await fetch(origin + path, { method: 'POST' })
    assert.equal(await res.text(), `upstream POST ${path}`)
  })
}

test('他のパスはプロキシされない', async () => {
  for (const path of ['/', '/lyellfoo']) {
    const body = await (await fetch(origin + path, { headers: { accept: 'text/html' } })).text()
    assert.doesNotMatch(body, /^upstream /)
  }
})

test('他のマシンからサーバを開ける', () => {
  assert.equal(vite.config.server.host, true)
})

test('リンクされたパッケージのファイルが配信される', async () => {
  const res = await fetch(new URL(`/@fs/${join(linked, 'data.bin').replace(/^\//, '')}`, origin))
  assert.equal(await res.text(), 'linked data')
})

test('リンクされたパッケージが studio4 の silica を使用する', async () => {
  const resolved = await vite.environments.client.pluginContainer.resolveId('silica', join(linked, 'index.js'))
  assert.ok(resolved !== null)
  assert.equal(resolved.id.startsWith(join(linked, 'node_modules')), false, resolved.id)
})
