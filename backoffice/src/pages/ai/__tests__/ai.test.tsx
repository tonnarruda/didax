import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { AIConsumption, AIPolicy, PolicyStatus, UsageLine } from '@/api/ai'
import type { CreditsOverview, FairUseReport, WeightsResponse } from '@/api/aiOps'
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

  const credits: CreditsOverview = {
    period: '2026-12',
    schools: [{ school_id: 'sch_1', school_name: 'Escola Um', percent: 85, balance: { period: '2026-12', mode: 'ativo', allowance: 1000, used: 850, available: 150, blocked: false } }],
    above_80: [{ school_id: 'sch_1', school_name: 'Escola Um', percent: 85, balance: { period: '2026-12', mode: 'ativo', allowance: 1000, used: 850, available: 150, blocked: false } }],
    anthropic: {
      check: null, purchased_after_check: false, spent_calls: 10, spent_partial: false, spent_unpriced: 0, topups: [], purchased_micro_usd: 100_000_000,
      spent_micro_usd: 40_000_000, available_micro_usd: 60_000_000, committed_unspent_micro_usd: 0, below_committed: false, suggested_topup_micro_usd: 0,
      spent_since: '2026-01-01', micro_usd_per_credit: 9000,
    },
  }
  const weights: WeightsResponse = { current: { version: 'v2', weights: { prova: 3, chat: 1 }, at: '2026-12-01T10:00:00Z', operator_id: 'op', note: '', default: false }, history: [], max_weight: 50 }
  const creditsApi = {
    'GET /auth/me': null,
    'GET /credits': credits,
    'GET /credits/calibration': { features: [{ feature: 'prova', weight: 3, credits: 30, calls: 10, cost_micro_usd: 500_000, error_cost_micro_usd: 0, micro_usd_per_credit: 16_000, flag: 'prejuizo', uses: 10, suggested: 5, basis: 'custo_por_uso' }], reference_micro_usd_per_credit: 9000, max_weight: 50 },
    'GET /credits/weights': weights,
  }

  it('Créditos: mostra escolas e calibração; financeiro não edita pesos', async () => {
    signIn('financeiro')
    mockApi(creditsApi)
    renderRoutes(routes, '/ia/creditos')
    expect(await screen.findByText('Escolas acima de 80%')).toBeInTheDocument()
    expect(await screen.findByText('Peso baixo: custo acima da referência')).toBeInTheDocument()
    expect(await screen.findByText('Pesos por funcionalidade')).toBeInTheDocument()
    expect(await screen.findAllByText('Criação de avaliações')).not.toHaveLength(0)
    expect(screen.queryByRole('spinbutton')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Salvar nova versão' })).not.toBeInTheDocument()
  })

  it('Créditos: técnico grava nova versão de pesos com motivo', async () => {
    signIn('tecnico')
    const api = mockApi({ ...creditsApi, 'POST /credits/weights': weights.current })
    renderRoutes(routes, '/ia/creditos')
    await userEvent.click(await screen.findByRole('button', { name: 'Usar 5 em Criação de avaliações' }))
    await userEvent.click(screen.getByRole('button', { name: 'Salvar nova versão' }))
    await userEvent.type(screen.getByLabelText(/^Motivo/), 'calibração de dezembro')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar e aplicar' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/credits/weights')
    expect(call?.body).toEqual({ base_version: 'v2', weights: { prova: 5, chat: 1 }, note: 'calibração de dezembro' })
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
})
