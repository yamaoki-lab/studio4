import '@react-spectrum/s2/page.css'
import { mount } from 'silica'

const root = document.getElementById('root')
if (root === null) throw new Error('デスクトップのルート要素がありません')

await mount(root, {
  apps: [{
    app: {
      id: 'yamaoki.studio4.welcome',
      name: 'Studio4',
      load: () => import('./welcome.tsx'),
    },
    autostart: true,
  }],
})
