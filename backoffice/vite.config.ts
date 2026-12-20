/// <reference types="vitest" />
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Backoffice DIDAX (DIDAX-BACKOFFICE-001): aplicação independente do produto
// principal. Em dev, /v1 vai por proxy para o backend, sem CORS.
const API_TARGET = process.env.VITE_API_TARGET ?? 'http://127.0.0.1:8080'

const securityHeaders = {
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'DENY',
  'Referrer-Policy': 'no-referrer',
  'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
}

const csp =
  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

export default defineConfig({
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  plugins: [
    react(),
    {
      name: 'didax-backoffice-csp',
      transformIndexHtml: {
        order: 'pre',
        handler(html, ctx) {
          if (ctx.server) return html
          return html.replace('<head>', `<head>\n    <meta http-equiv="Content-Security-Policy" content="${csp}" />`)
        },
      },
    },
  ],
  // "build" e não "dist": backoffice/dist é a saída do backoffice atual, que
  // segue no ar até a homologação deste (DIDAX-BACKOFFICE-001 §8, Fase 7).
  build: { outDir: 'build', emptyOutDir: true },
  server: {
    host: '127.0.0.1',
    port: 5174,
    strictPort: true,
    headers: securityHeaders,
    proxy: { '/v1': { target: API_TARGET, changeOrigin: true } },
  },
  preview: { host: '127.0.0.1', port: 4174, headers: { ...securityHeaders, 'Content-Security-Policy': csp } },
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    css: false,
  },
})
