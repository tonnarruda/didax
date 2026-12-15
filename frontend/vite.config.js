import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// SPEC-005 AR-13, AR-17. O front chama /api/v1 em caminho relativo: no dev, o
// proxy encaminha para a API local (make run-jwt-mock sobe em :8090); publicado,
// o rewrite do Vercel faz o mesmo. Sem CORS, e o cookie de refresh
// (Path=/api/v1/auth, SameSite=Lax) continua da mesma origem.
const API_TARGET = process.env.VITE_API_TARGET ?? 'http://127.0.0.1:8090'

// O backoffice é outro build (npm run build:backoffice), para nada dele ir no
// bundle da escola. No dev sai do mesmo servidor, pelo host
// http://backoffice.localhost:5173.
const BACKOFFICE_HOST = 'backoffice.localhost'
const BACKOFFICE_HTML = 'backoffice.html'
const BACKOFFICE_OUT = fileURLToPath(new URL('../backoffice/dist', import.meta.url))

const hostOf = (req) => (req.headers.host ?? '').split(':')[0]

/** Dev: no host do backoffice, toda navegação abre backoffice.html; no da escola, ele não existe. */
function backofficeDevHost() {
  return {
    name: 'didax-backoffice-host',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const path = (req.url ?? '/').split('?')[0]
        const isNavigation = req.method === 'GET' && (req.headers.accept ?? '').includes('text/html')
        if (hostOf(req) !== BACKOFFICE_HOST) {
          if (path === `/${BACKOFFICE_HTML}`) {
            res.statusCode = 404
            return res.end()
          }
          return next()
        }
        if (isNavigation && !path.startsWith('/api/') && !/\.[a-z0-9]+$/i.test(path)) req.url = `/${BACKOFFICE_HTML}`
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

const CSP =
  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
  "font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob:; connect-src 'self'; " +
  "frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

export default defineConfig(({ mode }) => ({
  plugins: [
    react(),
    backofficeDevHost(),
    ...(mode === 'backoffice' ? [backofficeIndex()] : []),
    {
      name: 'didax-csp',
      transformIndexHtml: {
        order: 'pre',
        handler: (html, ctx) =>
          ctx.server ? html : html.replace('<head>', `<head>\n    <meta http-equiv="Content-Security-Policy" content="${CSP}" />`),
      },
    },
  ],
  build:
    mode === 'backoffice'
      ? { outDir: BACKOFFICE_OUT, emptyOutDir: true, rollupOptions: { input: BACKOFFICE_HTML } }
      : {},
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    allowedHosts: ['localhost', '127.0.0.1', BACKOFFICE_HOST],
    headers: securityHeaders,
    proxy: { '/api': { target: API_TARGET, changeOrigin: true } },
  },
  preview: { host: '127.0.0.1', headers: { ...securityHeaders, 'Content-Security-Policy': CSP } },
}))
