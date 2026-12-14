import { fileURLToPath } from 'node:url'
import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

// O proxy encaminha /v1 para o backend, de modo que o front chame caminhos
// relativos e não exista CORS em desenvolvimento.
const API_TARGET = process.env.VITE_API_TARGET ?? 'http://localhost:8080'

function allowedHosts() {
  const raw = process.env.VITE_ALLOWED_HOSTS
  if (!raw) return ['localhost', '127.0.0.1', BACKOFFICE_DEV_HOST]
  return raw.split(',').map((s) => s.trim()).filter(Boolean)
}

// O backoffice é outro app, com build e deploy próprios (didax-backoffice.vercel.app),
// para que nada dele vá no bundle da escola. Em dev ele sai do mesmo servidor,
// escolhido pelo host: http://backoffice.localhost:5173.
const BACKOFFICE_DEV_HOST = 'backoffice.localhost'
const BACKOFFICE_HTML = 'backoffice.html'
const BACKOFFICE_OUT = fileURLToPath(new URL('../backoffice/dist', import.meta.url))

function isBackofficeHost(req) {
  return (req.headers.host ?? '').split(':')[0] === BACKOFFICE_DEV_HOST
}

/** Dev: no host do backoffice, toda navegação abre backoffice.html; nos outros, ele não existe. */
function backofficeDevHost() {
  return {
    name: 'didax-backoffice-host',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const path = (req.url ?? '/').split('?')[0]
        if (!isBackofficeHost(req)) {
          if (path === `/${BACKOFFICE_HTML}`) {
            res.statusCode = 404
            return res.end()
          }
          // O fallback do Vite serviria /backoffice como backoffice.html: aqui é rota da escola.
          if (path === '/backoffice' || path.startsWith('/backoffice/')) req.url = '/index.html'
          return next()
        }
        const navigation = req.method === 'GET' && (req.headers.accept ?? '').includes('text/html')
        if (navigation && !path.startsWith('/v1/') && !/\.[a-z0-9]+$/i.test(path)) {
          req.url = `/${BACKOFFICE_HTML}`
        }
        next()
      })
    },
  }
}

/** Build do backoffice: a página sai como index.html na pasta do projeto Vercel dele. */
function backofficeIndex() {
  return {
    name: 'didax-backoffice-index',
    enforce: 'post',
    generateBundle: {
      order: 'post',
      handler(_, bundle) {
        const page = bundle[BACKOFFICE_HTML]
        if (page) page.fileName = 'index.html'
      },
    },
  }
}

const securityHeaders = {
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'DENY',
  'Referrer-Policy': 'no-referrer',
  'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
}

const frontCSP =
  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

/**
 * CSP do app do professor: as telas vêm de capacitor://localhost (iOS) ou
 * https://localhost (Android) e chamam a API direto; a foto da câmera chega
 * como blob/data. Fora isso, o mesmo do site.
 */
function appCSP(apiURL) {
  const api = apiURL ? ` ${new URL(apiURL).origin}` : ''
  return frontCSP
    .replace("connect-src 'self'", `connect-src 'self'${api}`)
    .replace("img-src 'self' data:", "img-src 'self' data: blob:")
}

/** Pasta do build do app (webDir do capacitor.config.json). */
const APP_OUT = 'dist-app'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'VITE_')
  const csp = mode === 'app' ? appCSP(env.VITE_API_URL) : frontCSP
  return {
  plugins: [
    react(),
    backofficeDevHost(),
    ...(mode === 'backoffice' ? [backofficeIndex()] : []),
    // App: a página desenha por baixo das barras do sistema (viewport-fit=cover),
    // e o CSS do app afasta o conteúdo com env(safe-area-inset-*). Sem isso o
    // Android 15+ põe uma faixa cinza no lugar da barra de status. Web fica igual.
    ...(mode === 'app'
      ? [{
          name: 'didax-app-viewport',
          transformIndexHtml: (html) =>
            html.replace('initial-scale=1.0"', 'initial-scale=1.0, viewport-fit=cover"'),
        }]
      : []),
    {
      name: 'didax-csp',
      transformIndexHtml: {
        order: 'pre',
        handler(html, ctx) {
          if (ctx.server) return html
          return html.replace(
            '<head>',
            `<head>\n    <meta http-equiv="Content-Security-Policy" content="${csp}" />`,
          )
        },
      },
    },
  ],
  build:
    mode === 'backoffice'
      ? { outDir: BACKOFFICE_OUT, emptyOutDir: true, rollupOptions: { input: BACKOFFICE_HTML } }
      : mode === 'app'
        ? { outDir: APP_OUT, emptyOutDir: true }
        : {},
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
}
})
