import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import { VitePWA } from 'vite-plugin-pwa'
import { resolve } from 'path'

export default defineConfig({
  plugins: [
    vue(),
    AutoImport({
      resolvers: [ElementPlusResolver()],
      imports: ['vue', 'vue-router', 'pinia'],
      dts: 'src/auto-imports.d.ts',
    }),
    Components({
      resolvers: [ElementPlusResolver({ importStyle: false })],
      dts: 'src/components.d.ts',
    }),
    VitePWA({
      registerType: 'autoUpdate',
      includeAssets: ['favicon.svg', 'icons.svg', 'offline.html'],
      manifest: {
        name: 'XinChao — 越南语 AI 陪练',
        short_name: 'XinChao',
        description: 'Vietnamese AI Learning Platform — 越南语 · 日语 · 英语 陪练',
        theme_color: '#6D5CE7',
        background_color: '#ffffff',
        display: 'standalone',
        start_url: '/?source=pwa',
        scope: '/',
        icons: [
          { src: 'favicon.svg', sizes: 'any', type: 'image/svg+xml', purpose: 'any' },
        ],
      },
      // Workbox strategy: cache the app shell + static assets for offline use.
      // API calls are network-first (fail fast when online, fall back to
      // IndexedDB-cached study data when offline — see src/utils/offline.ts).
      workbox: {
        globPatterns: ['**/*.{js,css,html,svg,woff2}'],
        runtimeCaching: [
          {
            // Network-first for API responses — online requests go through,
            // offline falls back to a 5-minute IndexedDB cache of study data.
            urlPattern: /^\/api\//i,
            handler: 'NetworkFirst',
            options: {
              cacheName: 'xinchao-api-cache',
              expiration: { maxEntries: 100, maxAgeSeconds: 60 * 60 },
              cacheableResponse: { statuses: [0, 200] },
            },
          },
        ],
        navigateFallback: undefined, // SPA handles its own 404; don't intercept nav.
      },
      devOptions: { enabled: false },
    }),
  ],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: process.env.VITE_API_TARGET || 'http://localhost:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: (process.env.VITE_WS_TARGET || 'ws://localhost:8080') as string,
        ws: true,
      },
    },
  },
})
