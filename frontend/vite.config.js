import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// O proxy encaminha /v1 para o backend, de modo que o front chame caminhos
// relativos e não exista CORS em desenvolvimento.
const API_TARGET = process.env.VITE_API_TARGET ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
    open: false,
    allowedHosts: true,
    proxy: {
      '/v1': { target: API_TARGET, changeOrigin: true },
    },
  },
})
