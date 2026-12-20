import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import type { Role } from '@/types/auth'
import { usersRoutes } from '../routes'

const user = {
  id: 'usr_1',
  name: 'Carla Professora',
  email: 'carla@alfa.com',
  role: 'professor',
  status: 'active',
  school_id: 'sch_alfa',
  school_name: 'Colégio Alfa',
  created_at: '2026-03-01T10:00:00Z',
  last_login_at: '2026-12-17T15:30:00Z',
}

function setup(path: string, role: Role = 'operacional', routes: Record<string, unknown> = {}) {
  signIn(role)
  const api = mockApi({
    'GET /auth/me': operatorFor(role),
    'GET /users': { items: [user], total: 1, page: 1, page_size: 25 },
    'GET /schools': { items: [{ id: 'sch_alfa', name: 'Colégio Alfa' }] },
    ...routes,
  })
  renderRoutes([{ path: '/', children: usersRoutes }], path)
  return api
}

const searches = (api: ReturnType<typeof setup>) => api.calls.filter((c) => c.method === 'GET' && c.path === '/users')

describe('Usuários', () => {
  it('lista a busca global e filtra no servidor', async () => {
    const api = setup('/usuarios')
    expect(await screen.findByText('Carla Professora')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Colégio Alfa' })).toHaveAttribute('href', '/escolas/sch_alfa')
    await screen.findByRole('option', { name: 'Colégio Alfa' })
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Tipo' }), 'professor')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Escola' }), 'sch_alfa')
    await waitFor(() => {
      const last = searches(api).at(-1)!.url.searchParams
      expect(last.get('role')).toBe('professor')
      expect(last.get('school_id')).toBe('sch_alfa')
      expect(last.get('page')).toBe('1')
      expect(last.get('page_size')).toBe('25')
    })
  })

  it('busca por texto com espera de digitação', async () => {
    const api = setup('/usuarios')
    await screen.findByText('Carla Professora')
    await userEvent.type(screen.getByLabelText('Buscar usuário'), 'carla')
    await waitFor(() => expect(searches(api).at(-1)!.url.searchParams.get('q')).toBe('carla'))
  })

  it('mostra o erro da busca', async () => {
    setup('/usuarios', 'operacional', { 'GET /users': new HttpError(500, 'busca indisponível') })
    expect(await screen.findByText('busca indisponível')).toBeInTheDocument()
  })

  it('abre o detalhe sem senha e desativa depois de confirmar', async () => {
    const api = setup('/usuarios', 'operacional', { 'POST /users/usr_1/disable': { id: 'usr_1', status: 'disabled' } })
    await userEvent.click(await screen.findByText('Carla Professora'))
    const detail = screen.getByLabelText('Dados do usuário')
    expect(detail).toHaveTextContent('carla@alfa.com')
    expect(detail).toHaveTextContent('Professor')
    expect(detail).not.toHaveTextContent(/senha|hash/i)
    await userEvent.click(screen.getByRole('button', { name: 'Desativar acesso' }))
    await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Desativar' }))
    await waitFor(() => expect(api.calls.some((c) => c.method === 'POST' && c.path === '/users/usr_1/disable')).toBe(true))
    expect(await screen.findByRole('button', { name: 'Reativar acesso' })).toBeInTheDocument()
  })

  it('perfil sem operação não acessa', async () => {
    setup('/usuarios', 'financeiro')
    expect(await screen.findByText('Acesso negado')).toBeInTheDocument()
  })
})

describe('Atividade da plataforma', () => {
  it('mostra o uso das funcionalidades a partir do painel', async () => {
    setup('/atividade', 'operacional', {
      'GET /dashboard': {
        generated_at: '2026-12-18T12:00:00Z',
        active_7d: 40,
        ai_7d: 300,
        ai_30d: 1200,
        ai_by_day: [{ day: '2026-12-17', count: 50 }],
        ai_by_feature: [{ feature: 'chat', count: 70, errors: 1 }],
        per_school: [{ id: 'sch_alfa', name: 'Colégio Alfa', status: 'active', active: 9, pending: 1, activation_rate: 0.9, active_7d: 8, ai_7d: 30, ai_30d: 90 }],
        expiring_invites: [],
      },
    })
    expect(await screen.findByText('Chat do Tuco')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Colégio Alfa' })).toHaveAttribute('href', '/escolas/sch_alfa')
    expect(screen.getByText('Atividade recente detalhada')).toBeInTheDocument()
  })

  it('mostra o erro do painel', async () => {
    setup('/atividade', 'operacional', { 'GET /dashboard': new HttpError(503, 'painel fora') })
    expect(await screen.findByText('painel fora')).toBeInTheDocument()
  })
})
