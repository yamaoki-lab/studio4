// node_modules 内のパッケージをローカルリポジトリにリンクする.
// `pnpm link` と `overrides` は pnpm-lock.yaml などの追跡対象ファイルを変更してしまう.
import { lstatSync, mkdirSync, readdirSync, readFileSync, readlinkSync, realpathSync, symlinkSync, unlinkSync } from 'node:fs'
import { dirname, isAbsolute, join, relative, resolve } from 'node:path'

const nodeModules = join(import.meta.dirname, 'node_modules')

export function linkPackage(source: string, directory = nodeModules): string {
  const target = realpathSync(source)
  const { name } = JSON.parse(readFileSync(join(target, 'package.json'), 'utf8')) as { name: string }
  const path = join(directory, name)
  const existing = lstatSync(path, { throwIfNoEntry: false })
  if (existing?.isSymbolicLink() === false) throw new Error(`${path} はリンクではありません`)
  if (existing !== undefined) unlinkSync(path)
  mkdirSync(dirname(path), { recursive: true })
  // Windows ではジャンクションに管理者権限が不要である. 他のシステムではこのタイプは無視される.
  symlinkSync(target, path, 'junction')
  return name
}

export function localPackages(directory = nodeModules): { name: string; path: string; target: string }[] {
  return readdirSync(directory)
    .flatMap((name) => (name.startsWith('@') ? readdirSync(join(directory, name)).map((child) => join(name, child)) : name))
    .map((name) => ({ name: name.replaceAll('\\', '/'), path: join(directory, name) }))
    .filter(({ path }) => lstatSync(path).isSymbolicLink())
    .map((link) => ({ ...link, target: resolve(dirname(link.path), readlinkSync(link.path)) }))
    .filter(({ target }) => {
      // pnpm が作成するリンクは node_modules 内に留まる.
      const path = relative(directory, target)
      return path.startsWith('..') || isAbsolute(path)
    })
}

export function unlinkPackages(directory = nodeModules): void {
  for (const { path } of localPackages(directory)) unlinkSync(path)
}

if (import.meta.main) {
  const sources = process.argv.slice(2)
  if (sources[0] === '--undo') {
    unlinkPackages()
  } else {
    for (const source of sources) linkPackage(source)
    for (const { name, target } of localPackages()) console.log(`${name} -> ${target}`)
  }
}
