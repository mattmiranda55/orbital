/// <reference types="vitest" />

import vue from '@vitejs/plugin-vue'
import path from 'path'
import { defineConfig, loadEnv } from 'vite'
import { VitePWA } from 'vite-plugin-pwa'

// https://vitejs.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')

  return {
    plugins: [
      vue(),
      VitePWA({
        strategies: 'injectManifest',
        srcDir: 'src',
        filename: 'sw.ts',
        registerType: 'autoUpdate',
        injectRegister: 'auto',
        injectManifest: {
          globPatterns: ['**/*.{js,css,html,json,woff2,svg,png,ico}'],
        },
        manifest: {
          id: '/',
          name: 'Orbital',
          short_name: 'Orbital',
          description: 'Upcoming US launches, spaceflight news and the ISS, live.',
          start_url: '/',
          scope: '/',
          display: 'standalone',
          background_color: '#141312',
          theme_color: '#141312',
          icons: [
            { src: 'pwa-64x64.png', sizes: '64x64', type: 'image/png' },
            { src: 'pwa-192x192.png', sizes: '192x192', type: 'image/png' },
            { src: 'pwa-512x512.png', sizes: '512x512', type: 'image/png' },
            { src: 'maskable-icon-512x512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
          ],
        },
      }),
    ],
    // satellite.js's WASM pthreads worker uses top-level await, which the default iife worker format can't bundle
    worker: {
      format: 'es',
    },
    resolve: {
      alias: {
        '@': path.resolve(__dirname, './src'),
      },
    },
    // same-origin /api in dev and `vite preview`, like production where Caddy serves the app and Laravel the API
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
