import { readFileSync } from 'node:fs'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { VitePWA } from 'vite-plugin-pwa'
import { defineConfig } from 'vitest/config'

// The browser bar and the installed app cannot read CSS: they take the dark theme, the first of the file.
const theme = readFileSync(new URL('./src/theme.css', import.meta.url), 'utf8')
function colour(name: string): string {
  const value = new RegExp(`--color-${name}:\\s*([^;]+);`).exec(theme)?.[1]
  if (!value) throw new Error(`--color-${name} is missing from src/theme.css`)
  return value
}

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    { name: 'theme-colour', transformIndexHtml: (html) => html.replace('%SURFACE%', colour('surface')) },
    VitePWA({
      registerType: 'autoUpdate',
      manifest: {
        name: 'Placard',
        short_name: 'Placard',
        description: 'Ce qu’il reste à la maison, et ce qu’il faut racheter.',
        lang: 'fr',
        display: 'standalone',
        start_url: '/',
        background_color: colour('background'),
        theme_color: colour('surface'),
        icons: [
          { src: '/icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: '/icon-512.png', sizes: '512x512', type: 'image/png' },
          { src: '/icon-maskable-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
        ],
      },
      workbox: {
        globPatterns: ['**/*.{js,css,html,woff2,png,svg,webp}'],
        // Alphabets a French app does not show: the browser still loads them if needed.
        globIgnores: ['**/*-{cyrillic,cyrillic-ext,greek,greek-ext,vietnamese,math,symbols}-*.woff2'],
        // The service worker must not answer for the API nor for PocketBase's admin UI.
        navigateFallbackDenylist: [/^\/api\//, /^\/_\//],
      },
    }),
  ],
  // Tests read the real styles: Vitest empties them otherwise.
  test: { css: true },
  server: { proxy: { '/api': 'http://127.0.0.1:8090' } },
})
