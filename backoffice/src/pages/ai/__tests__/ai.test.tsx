import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { AIConsumption, AIPolicy, PolicyStatus, UsageLine } from '@/api/ai'
import type { AISpend, FairUseReport, SpendSchool } from '@/api/aiOps'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { aiRoutes } from '../routes'

const routes = [{ path: '/', children: aiRoutes }]

const line = (over: Partial<UsageLine> = {}): UsageLine => ({
  key: 'k', label: 'Linha', operations: 100, errors: 2, input_tokens: 120_000, output_tokens: 30_000, cost_micro_usd: 2_000_000,
  cost_cents: 1100, avg_cost_cents: 11, success_rate: 98, features: 3, ...over,
})

const consumption: AIConsumption = {
  from: '2026-11-22', to: '2026-12-21', brl_per_usd_cents: 550,
  total: line({ key: 'total', label: 'Total', operations: 400, errors: 8, cost_cents: 4400 }),
  by_organization: [line({ key: 'org_1', label: 'Rede Alfa' })],
  by_school: [line({ key: 'sch_1', label: 'Escola Um', extra: 'Rede Alfa' })],
  by_teacher: [line({ key: 'usr_1', label: 'Profa. Ana', extra: 'Escola Um' })],
  by_model: [line({ key: 'anthropic/claude-x', label: 'claude-x', extra: 'anthropic' })],
  by_feature: [line({ key: 'prova', label: 'Criação de avaliações' })],
  by_day: [line({ key: '2026-12-20', label: '2026-12-20' }), line({ key: '2026-12-21', label: '2026-12-21' })],
  by_month: [line({ key: '2026-12', label: '2026-12' })],
}

const baseConsumption = {
  'GET /auth/me': null,
  'GET /ai/consumption': consumption,
  'GET /organizations': { items: [] },
  'GET /schools': { items: [] },
  'GET /ai/spend': { period: '2026-12', current: true, school_id: '', school_name: '', brl_per_usd_cents: 550, total: { calls: 1, errors: 0, cost_micro_usd: 1, cost_cents: 3000 }, projection_cents: 4500, days_elapsed: 21, days_in_month: 31 },
}

const policy = (over: Partial<AIPolicy> = {}): AIPolicy => ({
  id: 'pol_1', name: 'Teto por escola', scope: 'global', plan_id: '', organization_id: '', feature: '', monthly_ops: 5000, monthly_cents: 0,
  alert_percent: 80, active: true, notes: '', ...over,
})

const status: PolicyStatus = {
  policy_id: 'pol_1', policy_name: 'Teto por escola', subject_type: 'escola', subject_id: 'sch_1', subject_name: 'Escola Um',
  used_ops: 4600, used_cents: 0, limit_ops: 5000, limit_cents: 0, percent: 92, level: 'alerta',
}

const limitsApi = (over: Record<string, unknown> = {}) => ({
  'GET /auth/me': null,
  'GET /ai/policies': { items: [policy()], status: [status] },
  'GET /ai/features': { items: [{ key: 'prova', label: 'Criação de avaliações' }] },
  'GET /plans': { items: [{ id: 'pln_1', name: 'Essencial' }] },
  'GET /organizations': { items: [{ id: 'org_1', name: 'Rede Alfa' }] },
  ...over,
})

describe('IA e consumo (RF-007)', () => {
  it('Consumo mostra KPIs, aviso de custo interno e a visão por escola', async () => {
    signIn('financeiro')
    const api = mockApi(baseConsumption)
    renderRoutes(routes, '/ia')
    expect(await screen.findByText('Custo no período')).toBeInTheDocument()
    expect(screen.getByText('R$ 44,00')).toBeInTheDocument()
    expect(screen.getByText(/Não é faturamento/)).toBeInTheDocument()
    expect(screen.getByText('Rede Alfa')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Por escola' }))
    expect(screen.getByText('Escola Um')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Exportar CSV' })).toBeEnabled()
    const call = api.calls.find((c) => c.path === '/ai/consumption')
    expect(call?.url.searchParams.get('from')).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    expect(await screen.findByText('Projeção do mês')).toBeInTheDocument()
  })

  it('Consumo: erro do servidor aparece com "Tentar de novo"', async () => {
    signIn('operacional')
    mockApi({ ...baseConsumption, 'GET /ai/consumption': new HttpError(500, 'banco fora') })
    renderRoutes(routes, '/ia')
    expect(await screen.findByText('banco fora')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })

  it('Limites: perfil só leitura vê a situação, sem criar, editar ou remover', async () => {
    signIn('operacional')
    mockApi(limitsApi())
    renderRoutes(routes, '/ia/limites')
    expect(await screen.findAllByText('Teto por escola')).not.toHaveLength(0)
    expect(screen.getByText(/só alerta/)).toBeInTheDocument()
    expect(screen.getByText('Alerta')).toBeInTheDocument()
    expect(screen.getByRole('meter')).toHaveAttribute('aria-valuenow', '92')
    expect(screen.queryByRole('button', { name: 'Novo limite' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Editar/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Remover/ })).not.toBeInTheDocument()
  })

  it('Limites: criar envia o corpo certo', async () => {
    signIn('tecnico')
    const api = mockApi(limitsApi({ 'GET /ai/policies': { items: [], status: [] }, 'POST /ai/policies': policy({ id: 'pol_2' }) }))
    renderRoutes(routes, '/ia/limites')
    await userEvent.click(await screen.findByRole('button', { name: 'Novo limite' }))
    const dialog = screen.getByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/^Nome/), 'Teto Essencial')
    fireEvent.change(within(dialog).getByLabelText(/^Vale para/), { target: { value: 'plano' } })
    fireEvent.change(within(dialog).getByLabelText(/^Plano/), { target: { value: 'pln_1' } })
    fireEvent.change(within(dialog).getByLabelText(/^Funcionalidade/), { target: { value: 'prova' } })
    await userEvent.type(within(dialog).getByLabelText(/^Operações por mês/), '1000')
    await userEvent.type(within(dialog).getByLabelText(/^Custo por mês/), '250,50')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Criar limite' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/ai/policies')
    expect(call?.body).toEqual({
      name: 'Teto Essencial', scope: 'plano', plan_id: 'pln_1', organization_id: '', feature: 'prova',
      monthly_ops: 1000, monthly_cents: 25050, alert_percent: 80, active: true, notes: '',
    })
  })

  it('Limites: sem operações nem custo, não envia', async () => {
    signIn('tecnico')
    const api = mockApi(limitsApi({ 'GET /ai/policies': { items: [], status: [] } }))
    renderRoutes(routes, '/ia/limites')
    await userEvent.click(await screen.findByRole('button', { name: 'Novo limite' }))
    await userEvent.type(screen.getByLabelText(/^Nome/), 'Sem limite')
    await userEvent.click(screen.getByRole('button', { name: 'Criar limite' }))
    expect(screen.getByText(/Informe o limite de operações/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
  })

  it('Limites: remover pede confirmação e envia DELETE', async () => {
    signIn('super_admin')
    const api = mockApi(limitsApi({ 'DELETE /ai/policies/pol_1': null }))
    renderRoutes(routes, '/ia/limites')
    await userEvent.click(await screen.findByRole('button', { name: 'Remover Teto por escola' }))
    expect(api.calls.some((c) => c.method === 'DELETE')).toBe(false)
    await userEvent.click(screen.getByRole('button', { name: 'Remover' }))
    expect(api.calls.some((c) => c.method === 'DELETE' && c.path === '/ai/policies/pol_1')).toBe(true)
  })

  const spendSchool = (over: Partial<SpendSchool> = {}): SpendSchool => ({
    school_id: 'sch_1', school_name: 'Escola Um', calls: 100, errors: 0, cost_micro_usd: 30_000_000, cost_cents: 16_500, unpriced: 0,
    revenue_cents: 150_000, share_pct: 11, top_feature: 'correcao_aberta', ...over,
  })
  const spend: AISpend = {
    period: '2026-12', current: true, periods: ['2026-12', '2026-11'], school_id: '', school_name: '', brl_per_usd_cents: 550,
    total: { calls: 400, errors: 0, cost_micro_usd: 100_000_000, cost_cents: 55_000, unpriced: 0 }, revenue_cents: 400_000,
    projection_cents: 80_000, days_elapsed: 21, days_in_month: 31,
    schools: [
      spendSchool(),
      spendSchool({ school_id: 'sch_2', school_name: 'Escola Dois', cost_cents: 25_000, revenue_cents: 150_000, share_pct: 17 }),
      spendSchool({ school_id: 'sch_3', school_name: 'Escola Três', cost_cents: 33_000, revenue_cents: 150_000, share_pct: 22 }),
      spendSchool({ school_id: 'sch_4', school_name: 'Escola Sem Contrato', cost_cents: 1_000, revenue_cents: 0, share_pct: 0 }),
    ],
  }

  it('Custo por escola: % do contrato com destaque acima de 15% e de 20%', async () => {
    signIn('financeiro')
    const api = mockApi({ 'GET /auth/me': null, 'GET /ai/spend': spend })
    renderRoutes(routes, '/ia/escolas')
    expect(await screen.findByText('Escola Três')).toBeInTheDocument()
    expect(screen.getByText('Uso excepcional (22%)')).toBeInTheDocument()
    expect(screen.getByText('Acima de 15% (17%)')).toBeInTheDocument()
    expect(screen.getByText('11%')).toBeInTheDocument()
    expect(screen.getByText('Sem contrato')).toBeInTheDocument()
    // Ordem: maior percentual primeiro.
    const rows = within(screen.getByRole('table')).getAllByRole('row').slice(1)
    expect(rows[0]).toHaveTextContent('Escola Três')
    expect(rows[1]).toHaveTextContent('Escola Dois')
    expect(screen.queryByText(/[Cc]r[ée]dito|[Ee]storno/)).not.toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Mês' }), { target: { value: '2026-11' } })
    await screen.findByText('Escola Três')
    expect(api.calls.filter((c) => c.path === '/ai/spend').at(-1)?.url.searchParams.get('period')).toBe('2026-11')
  })

  it('IA não tem mais aba de saldo da escola: só consumo, custo por escola, limites e uso justo', async () => {
    signIn('super_admin')
    mockApi(baseConsumption)
    renderRoutes(routes, '/ia')
    expect(await screen.findByRole('link', { name: 'Custo por escola' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /Cr[ée]ditos/ })).not.toBeInTheDocument()
  })

  const fair: FairUseReport = {
    period: '2026-12', current: true, periods: ['2026-12', '2026-11'], threshold_micro_usd: 15_000_000, cost_micro_usd: 30_000_000, calls: 300,
    people: [{ school_id: 'sch_1', school_name: 'Escola Um', user_id: 'usr_1', name: 'Profa. Ana', role: 'professor', calls: 200, unpriced: 0, cost_micro_usd: 20_000_000, over: true, features: [{ feature: 'prova', calls: 100, cost_micro_usd: 10_000_000 }] }],
    schools: [{ school_id: 'sch_1', school_name: 'Escola Um', calls: 300, cost_micro_usd: 30_000_000, people: 2, over: 1 }],
  }

  it('Uso justo: lista pessoas acima do limite; financeiro não altera o limite', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /fair-use': fair })
    renderRoutes(routes, '/ia/uso-justo')
    expect(await screen.findByText('Profa. Ana')).toBeInTheDocument()
    expect(screen.getAllByText('Acima do limite')).not.toHaveLength(0)
    expect(screen.getByRole('button', { name: 'Exportar CSV' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Alterar limite' })).not.toBeInTheDocument()
  })

  it('Uso justo: técnico altera o limite com confirmação', async () => {
    signIn('tecnico')
    const api = mockApi({ 'GET /auth/me': null, 'GET /fair-use': fair, 'PUT /fair-use/threshold': { ...fair, threshold_micro_usd: 20_000_000 } })
    renderRoutes(routes, '/ia/uso-justo')
    await userEvent.click(await screen.findByRole('button', { name: 'Alterar limite' }))
    const input = screen.getByLabelText(/^Limite mensal por pessoa/)
    await userEvent.clear(input)
    await userEvent.type(input, '20')
    await userEvent.click(screen.getByRole('button', { name: 'Revisar' }))
    await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Alterar limite' }))
    const call = api.calls.find((c) => c.method === 'PUT')
    expect(call?.body).toEqual({ threshold_usd: 20 })
  })

  it('Limites: parâmetros da reserva de IA na Anthropic, com exemplo e salvamento', async () => {
    signIn('tecnico')
    const mods = { planejamento: 66, avaliacoes: 149, materiais: 24, quiz_ao_vivo: 56 }
    const params = { correction_per_student_cents: 25, teacher_module_cents: mods, students_per_teacher: 20 }
    const api = mockApi(limitsApi({ 'GET /ai/reserve-params': params, 'PUT /ai/reserve-params': { ...params, students_per_teacher: 25 } }))
    renderRoutes(routes, '/ia/limites')
    expect(await screen.findByText('Reserva de IA por escola (Anthropic)')).toBeInTheDocument()
    // DIDAX-COM-004: soma dos recursos. Core: 400 × 0,25 + 20 × (0,66 + 1,49) = 143;
    // Core + Gestão: 100 + 20 × 2,95 = 159; só Letramento: sem reserva.
    expect(screen.getByText(/Core R\$\s?143,00\/mês · Core \+ Gestão R\$\s?159,00\/mês · só Letramento R\$ 0,00/)).toBeInTheDocument()
    expect(screen.getByLabelText(/^Quiz ao vivo/)).toHaveValue('0,56')
    const per = screen.getByLabelText(/Alunos por professor/)
    await userEvent.clear(per)
    await userEvent.type(per, '25')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar parâmetros' }))
    const call = api.calls.find((c) => c.method === 'PUT' && c.path === '/ai/reserve-params')
    expect(call?.body).toEqual({ correction_per_student_cents: 25, teacher_module_cents: mods, students_per_teacher: 25 })
  })
})
