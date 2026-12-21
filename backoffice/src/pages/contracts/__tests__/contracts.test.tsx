import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { setSession } from '@/auth/session'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import { contractsRoutes } from '../routes'
import { plan, proposal, row, terms, view } from './fixtures'

const routes = [{ path: '/', children: contractsRoutes }]

const schoolMocks = (over: Record<string, unknown> = {}) => ({
  'GET /auth/me': null,
  'GET /contracts': { items: [row()] },
  'GET /schools/sch_1/contract': view(),
  'GET /schools/sch_1/terms': terms(),
  'GET /plans': { items: [plan(), plan({ id: 'pln_2', name: 'Gestão Rede', package: 'gestao', price_per_student_cents: 1800, version: 2 })] },
  ...over,
})

describe('Planos e contratos (RF-005)', () => {
  it('lista contratos com status 2.0, plano, valores e alerta de licença; filtra por status', async () => {
    signIn('operacional')
    mockApi({
      'GET /auth/me': null,
      'GET /contracts': { items: [row(), row({ school_id: 'sch_2', school_name: 'Escola Dois', status: 'none', contract: null, plan_name: '', terms: terms({ plan_id: '' }), licensing: { licensed: 0, registered: 5, active: 5, percent: 0, over: false } })] },
    })
    renderRoutes(routes, '/contratos')
    expect(await screen.findByText('Escola Um')).toBeInTheDocument()
    const table = within(screen.getByRole('table'))
    expect(table.getAllByText('Rede Alfa')).toHaveLength(2)
    expect(table.getByText('Ativo')).toBeInTheDocument()
    expect(screen.getByText('R$ 1.500,00')).toBeInTheDocument()
    expect(screen.getByText('R$ 1.200,00')).toBeInTheDocument()
    expect(screen.getByText('Acima da licença (120%)')).toBeInTheDocument()
    expect(screen.getByText('Licença não definida')).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Status' }), { target: { value: 'none' } })
    expect(screen.queryByText('Escola Um')).not.toBeInTheDocument()
    expect(screen.getByText('Escola Dois')).toBeInTheDocument()
  })

  it('erro ao carregar contratos mostra "Tentar de novo"', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /contracts': new HttpError(500, 'banco fora') })
    renderRoutes(routes, '/contratos')
    expect(await screen.findByText('banco fora')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })

  it('perfil sem contratos.ler vê "Sem acesso"', async () => {
    const op = operatorFor('operacional')
    setSession({ token: 'tok', expiresAt: new Date(Date.now() + 60_000).toISOString(), issuedAt: Date.now(), operator: { ...op, permissions: ['dashboard'] } }, false)
    mockApi({ 'GET /auth/me': null })
    renderRoutes(routes, '/contratos')
    expect(await screen.findByText('Sem acesso')).toBeInTheDocument()
  })

  it('planos: só leitura para Operacional (sem "Novo plano" nem "Editar plano")', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /plans': { items: [plan()] } })
    renderRoutes(routes, '/contratos/planos')
    expect(await screen.findByText('Core Escola')).toBeInTheDocument()
    expect(screen.getByText('R$ 12,00 por aluno/mês · mínimo R$ 500,00')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Novo plano' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByText('Core Escola'))
    expect(await screen.findByText('Histórico de versões')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar plano' })).not.toBeInTheDocument()
  })

  it('cria plano convertendo reais em centavos sem float', async () => {
    signIn('financeiro')
    const api = mockApi({ 'GET /auth/me': null, 'GET /plans': { items: [] }, 'POST /plans': plan({ id: 'pln_3', name: 'Novo' }) })
    renderRoutes(routes, '/contratos/planos')
    await userEvent.click(await screen.findByRole('button', { name: 'Novo plano' }))
    await userEvent.type(screen.getByLabelText(/^Nome/), 'Novo')
    await userEvent.type(screen.getByLabelText(/Preço por aluno/), '12,35')
    await userEvent.type(screen.getByLabelText(/Mínimo mensal/), '1.234,56')
    await userEvent.click(screen.getByRole('checkbox', { name: /Letramento/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar plano' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/plans')
    expect(call?.body).toMatchObject({ name: 'Novo', pricing: 'por_aluno', price_per_student_cents: 1235, minimum_cents: 123456, addons: ['fluencia'], package: 'core', status: 'active' })
  })

  it('escola: termos, licenciamento com alerta, contrato e mensalidades', async () => {
    signIn('financeiro')
    mockApi(schoolMocks())
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByRole('heading', { name: /Escola Um/ })).toBeInTheDocument()
    expect(await screen.findByText('Core Escola · versão 1')).toBeInTheDocument()
    // referência = max(100 × 12,00; 500,00) − 0 = 1.200,00
    expect(screen.getByText('R$ 1.200,00/mês')).toBeInTheDocument()
    expect(screen.getByText(/20 aluno\(s\) acima da licença/)).toBeInTheDocument()
    expect(await screen.findByText('Contrato vigente')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Encerrar' })).toBeInTheDocument()
    const charges = within(screen.getAllByRole('table').find((t) => within(t).queryByText('Competência'))!)
    expect(charges.getByText('Em atraso')).toBeInTheDocument()
    expect(charges.getByText('Pendente')).toBeInTheDocument()
  })

  it('escola: Operacional não vê edição de termos, contrato nem pagamento', async () => {
    signIn('operacional')
    mockApi(schoolMocks())
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByText('Contrato vigente')).toBeInTheDocument()
    await screen.findByText('Core Escola · versão 1')
    expect(screen.queryByRole('button', { name: 'Editar termos' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Encerrar' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Registrar pagamento' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Estornar' })).not.toBeInTheDocument()
  })

  it('termos enviam plano, licença, desconto e condições', async () => {
    signIn('financeiro')
    const api = mockApi(schoolMocks({ 'PUT /schools/sch_1/terms': terms({ plan_id: 'pln_2', plan_version: 2, licensed_students: 150, discount_cents: 15050 }) }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Editar termos' }))
    const dialog = screen.getByRole('dialog', { name: 'Editar termos do contrato' })
    fireEvent.change(within(dialog).getByLabelText('Plano'), { target: { value: 'pln_2' } })
    const lic = within(dialog).getByLabelText(/Alunos licenciados/)
    await userEvent.clear(lic)
    await userEvent.type(lic, '150')
    await userEvent.type(within(dialog).getByLabelText(/Desconto mensal/), '150,50')
    await userEvent.type(within(dialog).getByLabelText(/Condições/), 'Pagamento anual')
    // referência = 150 × 18,00 − 150,50 = 2.549,50
    expect(within(dialog).getByDisplayValue(/2\.549,50/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Salvar termos' }))
    const call = api.calls.find((c) => c.method === 'PUT' && c.path === '/schools/sch_1/terms')
    expect(call?.body).toEqual({ plan_id: 'pln_2', licensed_students: 150, discount_cents: 15050, conditions: 'Pagamento anual' })
  })

  it('encerrar exige motivo e confirmação', async () => {
    signIn('financeiro')
    const api = mockApi(schoolMocks({ 'POST /schools/sch_1/contract/end': view({ current: null }) }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Encerrar' }))
    const dialog = screen.getByRole('dialog', { name: 'Encerrar contrato' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText('Diga o motivo do encerramento.')).toBeInTheDocument()
    await userEvent.type(within(dialog).getByLabelText(/Motivo/), 'Escola fechou')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(api.calls.some((c) => c.path === '/schools/sch_1/contract/end')).toBe(false)
    await userEvent.click(within(dialog).getByRole('button', { name: 'Encerrar contrato' }))
    const call = api.calls.find((c) => c.path === '/schools/sch_1/contract/end')
    expect(call?.body).toEqual({ version: 1, ended_on: '2026-12-21', reason: 'Escola fechou' })
  })

  it('propostas: lista com status e aplica proposta aceita a uma escola', async () => {
    signIn('financeiro')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /proposals': { proposals: [proposal(), proposal({ id: 'prp_8', number: 11, status: 'rascunho', customer: { ...proposal().customer, name: 'Lead Gama' } })] },
      'GET /proposals/prices': { levels: { core: 8000, gestao: 12000 }, letramento: 2000, credits_per_teacher: 100, brl_per_usd_cents: 540, version: 4, updated_at: null },
      'GET /proposals/prp_9': proposal(),
      'GET /contracts': { items: [row({ status: 'none', contract: null })] },
      'POST /proposals/prp_9/apply': view(),
      'GET /schools/sch_1/contract': view(),
      'GET /schools/sch_1/terms': terms(),
      'GET /plans': { items: [plan()] },
    })
    renderRoutes(routes, '/contratos/propostas')
    expect(await screen.findByText('Nº 0012 · Colégio Beta')).toBeInTheDocument()
    const table = within(screen.getByRole('table'))
    expect(table.getByText('Aceita')).toBeInTheDocument()
    expect(table.getByText('Rascunho')).toBeInTheDocument()
    expect(await screen.findByText('Tabela de preços das propostas')).toBeInTheDocument()
    await userEvent.click(screen.getByText('Nº 0012 · Colégio Beta'))
    await userEvent.click(await screen.findByRole('button', { name: 'Aplicar a uma escola' }))
    const dialog = screen.getByRole('dialog', { name: /Aplicar proposta/ })
    fireEvent.change(within(dialog).getByLabelText(/Escola/), { target: { value: 'sch_1' } })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Criar contrato' }))
    const call = api.calls.find((c) => c.path === '/proposals/prp_9/apply')
    expect(call?.body).toMatchObject({ version: 3, school_id: 'sch_1', billing_day: 10 })
    expect(await screen.findByText('Contrato vigente')).toBeInTheDocument()
  })
})
