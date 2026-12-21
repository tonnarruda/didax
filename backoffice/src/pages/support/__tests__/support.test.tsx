import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { Ticket } from '@/api/support'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { supportRoutes } from '../routes'

const ticket = (over: Partial<Ticket> = {}): Ticket => ({
  id: 'tk_1', number: 7, title: 'Professor não consegue entrar', description: 'Erro de senha', category: 'acesso',
  organization_id: 'org_1', school_id: 'sch_1', user_id: '', user_name: '', assignee: 'ops@didax.com.br', priority: 'high', status: 'open',
  opened_at: '2026-12-20T10:00:00Z', opened_by: 'ops@didax.com.br', updated_at: '2026-12-20T10:00:00Z',
  events: [{ at: '2026-12-20T10:00:00Z', by: 'ops@didax.com.br', kind: 'status', detail: 'open → in_progress' }],
  ...over,
})

const base = {
  'GET /auth/me': null,
  'GET /organizations': { items: [{ id: 'org_1', name: 'Rede Alfa', schools: [] }] },
  'GET /schools': { items: [{ id: 'sch_1', name: 'Escola Um', organization_id: 'org_1' }] },
}
const routes = [{ path: '/', children: supportRoutes }]

describe('Suporte (RF-009)', () => {
  it('lista chamados com nomes de escola/organização e filtra por prioridade', async () => {
    signIn('operacional')
    mockApi({
      ...base,
      'GET /tickets': { items: [ticket(), ticket({ id: 'tk_2', number: 8, title: 'Dúvida de cobrança', priority: 'low', category: 'financeiro' })], categories: ['acesso', 'financeiro'] },
    })
    renderRoutes(routes, '/suporte')
    expect(await screen.findByText('Professor não consegue entrar')).toBeInTheDocument()
    expect((await screen.findAllByText('Escola Um')).length).toBeGreaterThan(0)
    expect(screen.getAllByText('Rede Alfa').length).toBeGreaterThan(0)
    fireEvent.change(screen.getByRole('combobox', { name: 'Prioridade' }), { target: { value: 'low' } })
    expect(screen.queryByText('Professor não consegue entrar')).not.toBeInTheDocument()
    expect(screen.getByText('Dúvida de cobrança')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Novo chamado' })).toBeInTheDocument()
  })

  it('Financeiro não vê "Novo chamado"', async () => {
    signIn('financeiro')
    mockApi({ ...base, 'GET /tickets': { items: [ticket()], categories: ['acesso'] } })
    renderRoutes(routes, '/suporte')
    await screen.findByText('Professor não consegue entrar')
    expect(screen.queryByRole('button', { name: 'Novo chamado' })).not.toBeInTheDocument()
  })

  it('cria chamado com os campos do formulário', async () => {
    signIn('operacional')
    const api = mockApi({
      ...base,
      'GET /tickets': { items: [], categories: ['acesso', 'ia'] },
      'GET /schools/sch_1/users': { items: [{ id: 'usr_1', name: 'Ana', login: 'ana', role: 'teacher', status: 'active' }] },
      'POST /tickets': ticket({ id: 'tk_9', number: 9 }),
      'GET /tickets/tk_9': ticket({ id: 'tk_9', number: 9 }),
    })
    renderRoutes(routes, '/suporte')
    await userEvent.click(await screen.findByRole('button', { name: 'Novo chamado' }))
    const dialog = within(screen.getByRole('dialog', { name: 'Novo chamado' }))
    await userEvent.type(dialog.getByLabelText(/Título/), 'IA lenta')
    fireEvent.change(dialog.getByLabelText(/Categoria/), { target: { value: 'ia' } })
    fireEvent.change(dialog.getByLabelText('Escola'), { target: { value: 'sch_1' } })
    expect(await dialog.findByRole('option', { name: 'Ana (ana)' })).toBeInTheDocument()
    fireEvent.change(dialog.getByLabelText('Usuário da escola'), { target: { value: 'usr_1' } })
    await userEvent.click(dialog.getByRole('button', { name: 'Abrir chamado' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/tickets')
    expect(call?.body).toMatchObject({ title: 'IA lenta', category: 'ia', school_id: 'sch_1', user_id: 'usr_1', priority: 'medium' })
  })

  it('detalhe: histórico traduzido, observação interna e fechado só reabre', async () => {
    signIn('operacional')
    const api = mockApi({
      ...base,
      'GET /tickets': { items: [], categories: ['acesso'] },
      'GET /tickets/tk_1': ticket(),
      'PATCH /tickets/tk_1': (_u: URL, init: RequestInit) => {
        const body = JSON.parse(String(init.body))
        return body.status === 'closed' ? ticket({ status: 'closed' }) : ticket()
      },
    })
    renderRoutes(routes, '/suporte/tk_1')
    expect(await screen.findByText('Aberto → Em andamento')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Observação'), 'Liguei para a escola')
    await userEvent.click(screen.getByRole('button', { name: 'Registrar observação' }))
    expect(api.calls.find((c) => c.method === 'PATCH')?.body).toEqual({ note: 'Liguei para a escola' })
    fireEvent.change(screen.getByLabelText('Status'), { target: { value: 'closed' } })
    await userEvent.click(screen.getByRole('button', { name: 'Salvar andamento' }))
    await userEvent.click(screen.getByRole('button', { name: 'Fechar chamado' }))
    expect(await screen.findByRole('button', { name: 'Reabrir chamado' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar dados' })).not.toBeInTheDocument()
  })

  it('erro na lista com "Tentar de novo"', async () => {
    signIn('operacional')
    mockApi({ ...base, 'GET /tickets': new HttpError(500, 'fora do ar') })
    renderRoutes(routes, '/suporte')
    expect(await screen.findByText('fora do ar')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })
})
