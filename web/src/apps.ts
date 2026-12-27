import type { AppEntry } from 'silica'

const idOf = (entry: AppEntry) => ('app' in entry ? entry.app.id : entry.id)

// silica は重複する ID を拒否するため, ローカルアプリは同じ ID のアプリを置き換える.
export function replaceApps(apps: readonly AppEntry[], localApps: readonly AppEntry[]): AppEntry[] {
  return [...new Map([...apps, ...localApps].map((entry) => [idOf(entry), entry])).values()]
}
