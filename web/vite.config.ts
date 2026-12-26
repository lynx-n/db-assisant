/// <reference types="vitest/config" />
import path from 'path'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import { playwright } from '@vitest/browser-playwright'

const proxy = (target: string) => ({
  target,
  changeOrigin: true,
  secure: false,
})

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    tanstackRouter({
      target: 'react',
      autoCodeSplitting: true,
    }),
    react(),
    tailwindcss(),
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      // 顺序敏感：更长的前缀必须排在前面
      '/tenant/api/v1/query/history': proxy('http://127.0.0.1:8081'),
      '/tenant/api/v1/query': proxy('http://127.0.0.1:8081'),
      '/tenant/api/v1/system': proxy('http://127.0.0.1:8080'),
      '/tenant/api/v1/logs': proxy('http://127.0.0.1:8080'),
      '/tenant/api/v1/meta': proxy('http://127.0.0.1:8080'),
      '/tenant/api/v1/schema': proxy('http://127.0.0.1:8080'),
      '/tenant/api/v1/instance': proxy('http://127.0.0.1:8080'),
      '/tenant/api/v1/account': proxy('http://127.0.0.1:8080'),
      '/tenant/api/v1/change': proxy('http://127.0.0.1:8083'),
      '/tenant/api/v1/auth': proxy('http://127.0.0.1:8084'),
      '/tenant/api/v1/user': proxy('http://127.0.0.1:8084'),
    },
  },
  test: {
    silent: 'passed-only',
    unstubEnvs: true,
    browser: {
      enabled: true,
      provider: playwright(),
      instances: [{ browser: 'chromium' }],
    },
    coverage: {
      exclude: [
        'src/components/ui/**',
        'src/assets/**',
        'src/tanstack-table.d.ts',
        'src/routeTree.gen.ts',
        'src/test-utils/**',
        'src/routes/**',
      ],
    },
  },
})
