import { CATALOG_RESPONSE } from './catalog'
import { render, type RenderResult } from '@testing-library/react'
import type { ReactElement } from 'react'
import { createMemoryRouter, RouterProvider, type RouteObject } from 'react-router-dom'
import { vi } from 'vitest'
import { AuthProvider } from '@/auth/AuthProvider'
import { getSession, setSession } from '@/auth/session'
import { ToastProvider } from '@/ui'
import { ROLE_MATRIX } from '@/permissions/permissions'
import type { Operator, Role } from '@/types/auth'

export function operatorFor(role: Role = 'super_admin'): Operator {
  return { id: 'opr_1', email: 'ops@didax.com.br', name: 'Ops', role, permissions: ROLE_MATRIX[role] }
}

/** Abre uma sessão de teste com o perfil dado (sem chamar a API). */
export function signIn(role: Role = 'super_admin'): Operator {
  const op = operatorFor(role)
  setSession({ token: 'tok', expiresAt: new Date(Date.now() + 30 * 60_000).toISOString(), issuedAt: Date.now(), operator: op }, false)
  return op
}

type Handler = (url: URL, init: RequestInit) => unknown

/**
 * Troca o fetch por respostas fixas, casadas por "MÉTODO /caminho" (sem
 * /v1/backoffice e sem query). Valor Error vira erro HTTP { status, body }.
 */
export function mockApi(routes: Record<string, unknown | Handler>) {
  const calls: { method: string; path: string; url: URL; body: unknown }[] = []
  const fn = vi.fn(async (input: RequestInfo | URL, init: RequestInit = {}) => {
    const url = new URL(String(input), 'http://localhost')
    const method = (init.method ?? 'GET').toUpperCase()
    const path = url.pathname.replace(/^\/v1\/backoffice/, '')
    const body = typeof init.body === 'string' ? JSON.parse(init.body) : undefined
    calls.push({ method, path, url, body })
    const key = `${method} ${path}`
    // /auth/me é chamado pelo AuthProvider ao restaurar a sessão: sem mock
    // (ou com null), devolve o operador da sessão de teste.
    if (key === 'GET /auth/me' && (routes[key] === undefined || routes[key] === null)) {
      return new Response(JSON.stringify(getSession()?.operator ?? null), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }
    // Catálogo de recursos (DIDAX-COM-004): fixo, servido em todo teste que não o troque.
    if (key === 'GET /module-catalog' && !(key in routes)) {
      return new Response(JSON.stringify(CATALOG_RESPONSE), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }
    if (!(key in routes)) {
      return new Response(JSON.stringify({ error: { code: 'not_found', message: `sem mock para ${key}` } }), { status: 404 })
    }
    let value = routes[key]
    if (typeof value === 'function') value = (value as Handler)(url, init)
    if (value instanceof HttpError) {
      return new Response(JSON.stringify({ error: { code: value.code, message: value.message } }), { status: value.status })
    }
    if (value === null) return new Response(null, { status: 204 })
    return new Response(JSON.stringify(value), { status: 200, headers: { 'Content-Type': 'application/json' } })
  })
  vi.stubGlobal('fetch', fn)
  // /auth/me é chamado pelo AuthProvider ao restaurar a sessão.
  return { fetch: fn, calls }
}

export class HttpError {
  constructor(
    readonly status: number,
    readonly message = 'erro',
    readonly code = 'error',
  ) {}
}

/** Renderiza rotas com os provedores reais (auth, toast) num roteador em memória. */
export function renderRoutes(routes: RouteObject[], path = '/'): RenderResult {
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  return render(
    <ToastProvider>
      <AuthProvider>
        <RouterProvider router={router} />
      </AuthProvider>
    </ToastProvider>,
  )
}

/** Renderiza um elemento solto dentro de uma rota "/". */
export function renderPage(ui: ReactElement, path = '/'): RenderResult {
  return renderRoutes([{ path: '*', element: ui }], path)
}
