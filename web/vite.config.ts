import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { VitePWA } from 'vite-plugin-pwa'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    VitePWA({
      registerType: 'autoUpdate',
      manifest: {
        name: 'Placard',
        short_name: 'Placard',
        description: 'Ce qu’il reste à la maison, et ce qu’il faut racheter.',
        lang: 'fr',
        display: 'standalone',
        start_url: '/',
        background_color: '#F4F8FB',
        theme_color: '#1F3FA8',
        icons: [
          { src: '/icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: '/icon-512.png', sizes: '512x512', type: 'image/png' },
          { src: '/icon-maskable-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
        ],
      },
      workbox: {
        globPatterns: ['**/*.{js,css,html,woff2,png,svg,webp}'],
        // The service worker must not answer for the API nor for PocketBase's admin UI.
        navigateFallbackDenylist: [/^\/api\//, /^\/_\//],
      },
    }),
  ],
  // Tests read the real styles: Vitest empties them otherwise.
  test: { css: true },
  server: { proxy: { '/api': 'http://127.0.0.1:8090' } },
})
