import assert from 'node:assert/strict'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterEach, beforeEach, test } from 'node:test'
import { linkPackage, localPackages, unlinkPackages } from './local-packages.ts'

let root: string
let directory: string

function createPackage(path: string, name: string): string {
  mkdirSync(path, { recursive: true })
  writeFileSync(join(path, 'package.json'), JSON.stringify({ name }))
  return path
}

beforeEach(() => {
  root = realpathSync(mkdtempSync(join(tmpdir(), 'studio4-link-')))
  directory = join(root, 'node_modules')
  const installed = createPackage(join(directory, '.pnpm', 'installed'), 'installed')
  symlinkSync(installed, join(directory, 'installed'), 'junction')
})

afterEach(() => rmSync(root, { recursive: true }))

test('新しいパッケージをリンクし, インストール済みのものを置き換える', () => {
  const installed = createPackage(join(root, 'one'), 'installed')
  const scoped = createPackage(join(root, 'two'), '@scope/new')
  assert.deepEqual(localPackages(directory), [])
  for (const source of [installed, scoped, installed]) linkPackage(source, directory)
  assert.deepEqual(localPackages(directory), [
    { name: '@scope/new', path: join(directory, '@scope', 'new'), target: scoped },
    { name: 'installed', path: join(directory, 'installed'), target: installed },
  ])
  assert.equal(realpathSync(join(directory, 'installed')), installed)
})

test('リポジトリがなくなっていても, undo はリンクだけを削除する', () => {
  const kept = createPackage(join(root, 'kept'), 'kept')
  linkPackage(kept, directory)
  linkPackage(createPackage(join(root, 'gone'), 'gone'), directory)
  rmSync(join(root, 'gone'), { recursive: true })
  unlinkPackages(directory)
  assert.deepEqual(localPackages(directory), [])
  assert.equal(existsSync(join(directory, 'kept')), false)
  assert.equal(existsSync(join(directory, 'installed', 'package.json')), true)
  assert.equal(readFileSync(join(kept, 'package.json'), 'utf8'), '{"name":"kept"}')
})

test('実ディレクトリは置き換えない', () => {
  createPackage(join(directory, 'real'), 'real')
  assert.throws(() => linkPackage(createPackage(join(root, 'real'), 'real'), directory), /リンクではありません/)
  assert.equal(existsSync(join(directory, 'real', 'package.json')), true)
})
