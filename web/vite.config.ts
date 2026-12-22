import react from '@vitejs/plugin-react'
import silica from 'silica/vite'
import { defineConfig } from 'vite'

const target = process.env.STUDIO4_API_URL ?? 'http://127.0.0.1:3579'

export default defineConfig({
  plugins: [silica(), react()],
  server: {
    host: true,
    proxy: {
      '/lyell/': target,
      // Connect RPC のサービスパスは REST のパスプレフィックスの外にある.
      '^/lyell\\.api\\.v1alpha1\\.[^/]+/': target,
    },
  },
})
