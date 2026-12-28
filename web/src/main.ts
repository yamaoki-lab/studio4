import '@react-spectrum/s2/page.css'
import { mount, type AppEntry } from 'silica'
import { replaceApps } from './apps.ts'

const root = document.getElementById('root')
if (root === null) throw new Error('デスクトップのルート要素がありません')

// Git は local-apps.ts を無視するため, 通常は存在しない.
const localApps = import.meta.glob<readonly AppEntry[]>('../local-apps.ts', { eager: true, import: 'default' })

const apps: AppEntry[] = [{
  app: {
    id: 'yamaoki.studio4.welcome',
    name: 'Studio4',
    load: () => import('./welcome.tsx'),
  },
  autostart: true,
}]

await mount(root, { apps: replaceApps(apps, Object.values(localApps).flat()) })
