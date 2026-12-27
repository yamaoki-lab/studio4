import react from '@vitejs/plugin-react'
import silica from 'silica/vite'
import { defineConfig, searchForWorkspaceRoot } from 'vite'
import { localPackages } from './local-packages.ts'
import packageJson from './package.json' with { type: 'json' }

const target = process.env.STUDIO4_API_URL ?? 'http://127.0.0.1:3579'
const local = localPackages()
const localNames = local.map(({ name }) => name)

export default defineConfig({
  plugins: [silica({ packages: localNames.filter((name) => name !== 'silica') }), react()],
  resolve: {
    // ローカルパッケージは独自の node_modules を持つが, silica, S2, および React は 1 度だけ読み込む必要がある.
    dedupe: [...Object.keys(packageJson.dependencies), ...localNames],
  },
  server: {
    host: true,
    fs: { allow: [searchForWorkspaceRoot(import.meta.dirname), ...local.map((link) => link.target)] },
    proxy: {
      '/lyell/': target,
      // Connect RPC のサービスパスは REST のパスプレフィックスの外にある.
      '^/lyell\\.api\\.v1alpha1\\.[^/]+/': target,
    },
  },
})
