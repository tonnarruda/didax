import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { UserItem } from '@/api/users'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { usersRoutes } from '../routes'

const user = (over: Partial<UserItem> = {}): UserItem => ({
  id: 'usr_1', name: 'Bia Coord', email: 'bia@escola.com', role: 'coordenador', status: 'active', school_id: 'sch_um', school_name: 'Escola Um',
  created_at: '2026-02-01T00:00:00Z', last_login_at: null, ...over,
})

const routes = [{ path: '/', children: usersRoutes }]
const schools = { items: [{ id: 'sch_um', name: 'Escola Um' }] }

describe('Usuários (RF-004)', () => {
  it('busca global: lista, link da escola e filtros vão para o servidor', async () => {
    signIn('operacional')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /schools': schools,
      'GET /users': { items: [user(), user({ id: 'usr_2', name: 'Caio Prof', role: 'professor', status: 'pending', last_login_at: '2026-12-01T10:00:00Z' })], total: 2, page: 1, page_size: 50 },
    })
    renderRoutes(routes, '/usuarios')
    expect(await screen.findByText('Bia Coord')).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: 'Escola Um' })[0]).toHaveAttribute('href', '/escolas/sch_um')
    expect(screen.getByText('Nunca entrou')).toBeInTheDocument()
    expect(screen.getByText('Aguardando senha', { selector: '.badge' })).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Perfil' }), { target: { value: 'professor' } })
    await waitFor(() => expect(api.calls.some((c) => c.path === '/users' && c.url.searchParams.get('role') === 'professor')).toBe(true))
    await userEvent.type(screen.getByRole('searchbox', { name: 'Buscar por nome ou e-mail' }), 'caio')
    await waitFor(() => expect(api.calls.some((c) => c.path === '/users' && c.url.searchParams.get('q') === 'caio')).toBe(true))
  })

  it('desativar pede confirmação e chama a rota certa', async () => {
    signIn('operacional')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /schools': schools,
      'GET /users': { items: [user()], total: 1, page: 1, page_size: 50 },
      'POST /users/usr_1/disable': { id: 'usr_1', status: 'disabled' },
    })
    renderRoutes(routes, '/usuarios')
    await userEvent.click(await screen.findByRole('button', { name: 'Desativar Bia Coord' }))
    expect(api.calls.some((c) => c.path === '/users/usr_1/disable')).toBe(false)
    await userEvent.click(screen.getByRole('button', { name: 'Desativar' }))
    expect(api.calls.some((c) => c.method === 'POST' && c.path === '/users/usr_1/disable')).toBe(true)
    expect(await screen.findByRole('button', { name: 'Reativar Bia Coord' })).toBeInTheDocument()
    expect(screen.getByText('Desativado', { selector: '.badge' })).toBeInTheDocument()
  })

  it('Financeiro só consulta: sem ações', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /schools': schools, 'GET /users': { items: [user()], total: 1, page: 1, page_size: 50 } })
    renderRoutes(routes, '/usuarios')
    expect(await screen.findByText('Bia Coord')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Desativar/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /convite|nova senha/i })).not.toBeInTheDocument()
  })

  it('paginação no servidor', async () => {
    signIn('operacional')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /schools': schools,
      'GET /users': (url: URL) => ({ items: [user({ id: `u${url.searchParams.get('page')}`, name: `Pessoa página ${url.searchParams.get('page')}` })], total: 240, page: Number(url.searchParams.get('page')), page_size: 50 }),
    })
    renderRoutes(routes, '/usuarios')
    expect(await screen.findByText('Pessoa página 1')).toBeInTheDocument()
    expect(screen.getByText('1–50 de 240')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Próxima' }))
    expect(await screen.findByText('Pessoa página 2')).toBeInTheDocument()
    expect(api.calls.some((c) => c.url.searchParams.get('page') === '2')).toBe(true)
  })

  it('erro do servidor aparece com "Tentar de novo"', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /schools': schools, 'GET /users': new HttpError(500, 'banco fora') })
    renderRoutes(routes, '/usuarios')
    expect(await screen.findByText('banco fora')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })
})
