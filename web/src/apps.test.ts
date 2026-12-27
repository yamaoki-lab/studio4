import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { AppEntry } from 'silica'
import { replaceApps } from './apps.ts'

const app = (id: string, name: string) => ({ id, name, load: () => Promise.reject(new Error(name)) })

test('ローカルアプリは同じ ID のアプリを置き換え, 新しいアプリは末尾に来る', () => {
  const apps: AppEntry[] = [{ app: app('a', 'standard'), autostart: true }, app('b', 'standard')]
  const localApps: AppEntry[] = [app('c', 'local'), app('a', 'local')]
  assert.deepEqual(replaceApps(apps, localApps), [localApps[1], apps[1], localApps[0]])
  assert.deepEqual(replaceApps(apps, []), apps)
})
