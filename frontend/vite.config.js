import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// O proxy encaminha /v1 para o backend, de modo que o front chame caminhos
// relativos e não exista CORS em desenvolvimento.
const API_TARGET = process.env.VITE_API_TARGET ?? 'http://localhost:8080'

function allowedHosts() {
  const raw = process.env.VITE_ALLOWED_HOSTS
  if (!raw) return ['localhost', '127.0.0.1']
  return raw.split(',').map((s) => s.trim()).filter(Boolean)
}

const securityHeaders = {
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'DENY',
  'Referrer-Policy': 'no-referrer',
  'Permissions-Policy': 'camera=(), microphone=(self), geolocation=()',
}

// blob: em img-src e media-src: foto de perfil, manuscrito e gravação da leitura
// chegam autenticados pela API e viram URL local. O servidor de desenvolvimento
// não aplica esta política; só o build e o preview mostram o que ela bloqueia.
export const frontCSP =
  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

export default defineConfig(() => ({
  plugins: [
    react(),
    {
      name: 'didax-csp',
      transformIndexHtml: {
        order: 'pre',
        handler(html, ctx) {
          if (ctx.server) return html
          return html.replace(
            '<head>',
            `<head>\n    <meta http-equiv="Content-Security-Policy" content="${frontCSP}" />`,
          )
        },
      },
    },
  ],
  server: {
    host: process.env.VITE_DEV_HOST ?? '127.0.0.1',
    port: 5173,
    strictPort: true,
    open: false,
    allowedHosts: allowedHosts(),
    headers: securityHeaders,
    proxy: {
      '/v1': { target: API_TARGET, changeOrigin: true },
    },
  },
  preview: {
    host: '127.0.0.1',
    headers: {
      ...securityHeaders,
      'Content-Security-Policy': frontCSP,
      'Strict-Transport-Security': 'max-age=31536000; includeSubDomains',
    },
  },
}))
