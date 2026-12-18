import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { getSession } from '@/auth/session'
import { routes } from '@/app/router/routes'
import { can } from '@/permissions/permissions'
import { RequirePermission } from '@/permissions/RequirePermission'
import { ApiError } from '@/services/errors'
import { buildQuery, http } from '@/services/http'
import { HttpError, mockApi, operatorFor, renderPage, renderRoutes, signIn } from '@/test/utils'

describe('cliente HTTP', () => {
  it('envia o token do operador e monta a query sem vazios', async () => {
    signIn()
    const api = mockApi({ 'GET /schools': { items: [] } })
    await http.get('/schools', { q: 'abc', empty: '', none: undefined })
    const [url, init] = api.fetch.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v1/backoffice/schools?q=abc')
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer tok')
    expect(buildQuery({})).toBe('')
  })

  it('padroniza o erro da API', async () => {
    signIn()
    mockApi({ 'GET /x': new HttpError(409, 'versão antiga', 'conflict') })
    const err = (await http.get("/x").catch((e: unknown) => e)) as ApiError
    expect(err).toBeInstanceOf(ApiError)
    expect(err.status).toBe(409)
    expect(err.message).toBe('versão antiga')
  })

  it('401 derruba a sessão', async () => {
    signIn()
    mockApi({ 'GET /x': new HttpError(401) })
    await http.get('/x').catch(() => undefined)
    expect(getSession()).toBeNull()
  })
})

describe('permissões', () => {
  it('segue a matriz do documento', () => {
    expect(can(operatorFor('operacional'), 'financeiro')).toBe(false)
    expect(can(operatorFor('financeiro'), 'operacao')).toBe(false)
    expect(can(operatorFor('super_admin'), 'administracao')).toBe(true)
  })

  it('RequirePermission bloqueia a página', () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': operatorFor('financeiro') })
    renderPage(
      <RequirePermission permission="operacao">
        <p>conteúdo</p>
      </RequirePermission>,
    )
    expect(screen.getByText('Acesso negado')).toBeInTheDocument()
    expect(screen.queryByText('conteúdo')).not.toBeInTheDocument()
  })
})

describe('navegação e login', () => {
  it('sem sessão, manda para o login', async () => {
    mockApi({})
    renderRoutes(routes, '/escolas')
    expect(await screen.findByRole('heading', { name: 'Backoffice' })).toBeInTheDocument()
  })

  it('o menu mostra só as áreas do perfil', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': operatorFor('operacional'), 'GET /dashboard': {} })
    renderRoutes(routes, '/')
    const nav = await screen.findByRole('complementary', { name: 'Navegação principal' })
    const links = within(nav).getAllByRole('link').map((a) => a.textContent)
    expect(links).toEqual(['Dashboard', 'Operação', 'Suporte e Diagnóstico'])
    // As páginas da área não ficam no menu: viram abas.
    expect(nav).not.toHaveTextContent('Escolas')
  })

  it('as páginas da área aparecem como abas, com a atual marcada', async () => {
    signIn('super_admin')
    mockApi({ 'GET /auth/me': operatorFor('super_admin'), 'GET /fx-rates': { current: null, items: [] } })
    renderRoutes(routes, '/financeiro/cambio')
    const tabs = await screen.findByRole('navigation', { name: 'Páginas de Financeiro e Custos' })
    const names = within(tabs).getAllByRole('link').map((a) => a.textContent)
    expect(names).toEqual(['Visão geral', 'Câmbio', 'Consumo de IA', 'Custos por funcionalidade', 'Custos por escola', 'Rentabilidade'])
    expect(within(tabs).getByRole('link', { name: 'Câmbio' })).toHaveAttribute('aria-current', 'page')
    const nav = screen.getByRole('complementary', { name: 'Navegação principal' })
    expect(within(nav).getByRole('link', { name: 'Financeiro e Custos' })).toHaveAttribute('aria-current', 'page')
  })

  it('a área abre na primeira aba que o perfil pode ver', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': operatorFor('financeiro'), 'GET /dashboard': {} })
    renderRoutes(routes, '/')
    const nav = await screen.findByRole('complementary', { name: 'Navegação principal' })
    expect(within(nav).getByRole('link', { name: 'Comercial' })).toHaveAttribute('href', '/comercial/contratos')
    expect(within(nav).queryByRole('link', { name: 'Operação' })).toBeNull()
  })

  it('login com sucesso entra no backoffice', async () => {
    mockApi({
      'POST /auth/login': { access_token: 't', expires_at: new Date(Date.now() + 1800_000).toISOString(), operator: operatorFor('financeiro') },
      'GET /dashboard': {},
    })
    renderRoutes(routes, '/login')
    await userEvent.type(screen.getByLabelText(/E-mail/), 'fin@didax.com.br')
    await userEvent.type(screen.getByLabelText(/Senha/), 'segredo')
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    await waitFor(() => expect(screen.getByText(/Admin Financeiro/)).toBeInTheDocument())
  })

  it('login inválido mostra o erro', async () => {
    mockApi({ 'POST /auth/login': new HttpError(401, 'e-mail ou senha inválidos') })
    renderRoutes(routes, '/login')
    await userEvent.type(screen.getByLabelText(/E-mail/), 'x@y.z')
    await userEvent.type(screen.getByLabelText(/Senha/), 'errada')
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('e-mail ou senha inválidos')
  })
})
