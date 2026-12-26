import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    open: true,
    proxy: {
      '/tenant/api/v1/query': {
        target: 'http://127.0.0.1:8081',
        changeOrigin: true,
        secure: false
      },
      '/tenant/api/v1/query/history': {
        target: 'http://127.0.0.1:8081',
        changeOrigin: true,
        secure: false
      },
      '/tenant/api/v1/meta': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
        secure: false
      },
      '/tenant/api/v1/schema': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
        secure: false
      },
      '/tenant/api/v1/instance': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
        secure: false
      },
      '/tenant/api/v1/change': {
        target: 'http://127.0.0.1:8083',
        changeOrigin: true,
        secure: false
      },
      '/tenant/api/v1/auth': {
        target: 'http://127.0.0.1:8084',
        changeOrigin: true,
        secure: false
      }
    }
  }
})
