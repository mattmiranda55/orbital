/// <reference types="vitest" />

import legacy from '@vitejs/plugin-legacy'
import vue from '@vitejs/plugin-vue'
import path from 'path'
import { defineConfig, loadEnv } from 'vite'

// https://vitejs.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')

  return {
    plugins: [
      vue(),
      legacy()
    ],
    resolve: {
      alias: {
        '@': path.resolve(__dirname, './src'),
      },
    },
    // same-origin /api in dev, like production where Laravel serves the built app
    server: {
      proxy: {
        '/api': env.API_PROXY_TARGET,
      },
    },
    test: {
      globals: true,
      environment: 'jsdom'
    }
  }
})
