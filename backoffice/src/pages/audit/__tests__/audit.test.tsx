import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { AdminOperator } from '@/api/operators'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { auditRoutes } from '../routes'

const routes = [{ path: '/', children: auditRoutes }]

const items = [
  { at: '2026-12-20T10:00:00Z', operator_email: 'ops@didax.com.br', action: 'organizacao.editar', target: 'org_1', detail: 'nome: Alfa → Rede Alfa', origin: '10.0.0.1', result: 'sucesso' },
  { at: '2026-12-20T11:00:00Z', operator_email: 'fin@didax.com.br', action: 'acesso.negado', target: '/v1/backoffice/operators', result: 'negado' },
]

const op = (over: Partial<AdminOperator> = {}): AdminOperator => ({
  id: 'opr_2', email: 'ana@didax.com.br', name: 'Ana', role: 'operacional', status: 'active', created_at: '2026-12-01T00:00:00Z', last_login_at: null, ...over,
})

describe('Auditoria e segurança (RF-011)', () => {
  it('lista a trilha com antes → depois e badge de negado', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /audit': { items } })
    renderRoutes(routes, '/auditoria')
    expect(await screen.findByText('Editou organização')).toBeInTheDocument()
    expect(screen.getByText('nome: Alfa → Rede Alfa')).toBeInTheDocument()
    expect(screen.getAllByText('Negado').some((el) => el.classList.contains('badge--danger'))).toBe(true)
    expect(screen.getByRole('button', { name: 'Exportar CSV' })).toBeInTheDocument()
    // Financeiro não tem "administradores": aba escondida.
    expect(screen.queryByRole('button', { name: 'Administradores' })).not.toBeInTheDocument()
  })

  it('filtro envia resource, from e to para a API', async () => {
    signIn('super_admin')
    const api = mockApi({ 'GET /auth/me': null, 'GET /audit': { items } })
    renderRoutes(routes, '/auditoria')
    await screen.findByText('Editou organização')
    fireEvent.change(screen.getByRole('combobox', { name: 'Recurso' }), { target: { value: 'organizacao.' } })
    fireEvent.change(screen.getByLabelText('De'), { target: { value: '2026-12-01' } })
    fireEvent.change(screen.getByLabelText('Até'), { target: { value: '2026-12-20' } })
    await waitFor(() => {
      const last = api.calls.filter((c) => c.path === '/audit').at(-1)!
      expect(last.url.searchParams.get('resource')).toBe('organizacao.')
      expect(last.url.searchParams.get('from')).toBe('2026-12-01')
      expect(last.url.searchParams.get('to')).toBe('2026-12-20')
    })
  })

  it('criar administrador mostra a senha provisória uma única vez', async () => {
    signIn('super_admin')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /audit': { items: [] },
      'GET /operators': { items: [op({ id: 'opr_1', email: 'ops@didax.com.br', name: 'Ops', role: 'super_admin' })] },
      'POST /operators': { operator: op({ id: 'opr_3', name: 'Téo', email: 'teo@didax.com.br', role: 'tecnico' }), temporary_password: 'Xy7-secreta-42' },
    })
    renderRoutes(routes, '/auditoria?aba=administradores')
    await userEvent.click(await screen.findByRole('button', { name: 'Novo administrador' }))
    const dialog = within(screen.getByRole('dialog', { name: 'Novo administrador' }))
    await userEvent.type(dialog.getByLabelText(/Nome/), 'Téo')
    await userEvent.type(dialog.getByLabelText(/E-mail/), 'teo@didax.com.br')
    fireEvent.change(dialog.getByLabelText(/Perfil/), { target: { value: 'tecnico' } })
    await userEvent.click(dialog.getByRole('button', { name: 'Cadastrar' }))
    expect(api.calls.find((c) => c.method === 'POST')?.body).toEqual({ name: 'Téo', email: 'teo@didax.com.br', role: 'tecnico' })
    expect(await screen.findByText('Xy7-secreta-42')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Copiar senha' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Já anotei, fechar' }))
    expect(screen.queryByText('Xy7-secreta-42')).not.toBeInTheDocument()
    expect(screen.getByText('teo@didax.com.br')).toBeInTheDocument()
    expect(screen.getByText('teo@didax.com.br').closest('tr')).toHaveTextContent('Admin Técnico')
  })

  it('não oferece desativar a própria conta e mostra a recusa do backend', async () => {
    signIn('super_admin')
    mockApi({
      'GET /auth/me': null,
      'GET /audit': { items: [] },
      'GET /operators': { items: [op({ id: 'opr_1', email: 'ops@didax.com.br', name: 'Ops', role: 'super_admin' }), op({ role: 'super_admin' })] },
      'POST /operators/opr_2/disable': new HttpError(409, 'o último Super Admin ativo não pode sair', 'conflict'),
    })
    renderRoutes(routes, '/auditoria?aba=administradores')
    expect(await screen.findByText('Sua conta')).toBeInTheDocument()
    const buttons = screen.getAllByRole('button', { name: 'Desativar' })
    expect(buttons).toHaveLength(1)
    await userEvent.click(buttons[0])
    await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Desativar' }))
    expect(await screen.findByText('o último Super Admin ativo não pode sair')).toBeInTheDocument()
  })

  it('matriz de permissões em português, só leitura', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /audit': { items: [] } })
    renderRoutes(routes, '/auditoria?aba=permissoes')
    const table = await screen.findByRole('table', { name: 'Permissões por perfil e área' })
    const row = within(table).getByRole('rowheader', { name: 'Configurações globais' }).closest('tr')!
    expect(within(row).getByText('Ler e editar técnicas')).toBeInTheDocument()
    expect(within(table).getByRole('columnheader', { name: 'Admin Técnico' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Salvar' })).not.toBeInTheDocument()
  })
})
