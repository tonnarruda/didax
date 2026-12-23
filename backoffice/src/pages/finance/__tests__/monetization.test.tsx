import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { CommissionReport, ProfitReport, SchoolProfit } from '@/api/finance'
import { mockApi, renderRoutes, signIn } from '@/test/utils'
import { contractsRoutes } from '../../contracts/routes'
import { contract, row, terms, view } from '../../contracts/__tests__/fixtures'
import { emptyDraft, proposalBody } from '../../contracts/ProposalEditorPage'
import { financeRoutes } from '../routes'

const routes = [{ path: '/', children: [...financeRoutes, ...contractsRoutes] }]

const profit = (over: Partial<SchoolProfit> = {}): SchoolProfit => ({
  school_id: 'sch_1', school_name: 'Escola Um', plan_name: 'Core', mrr_cents: 240000, billed_cents: 300000, received_cents: 300000,
  literacy_revenue_cents: 0, revenue_cents: 300000, tax_cents: 48000, payment_fee_cents: 6000, default_cents: 9000, ai_cost_cents: 50000,
  literacy_ai_cost_cents: 0, support_cents: 17500, commission_cents: 20160, setup_cost_cents: 60000, contribution_cents: 89340,
  contribution_pct: 29, fixed_allocated_cents: 301200, operating_cents: -211860, ai_share_pct: 20, ...over,
})

const profitReport = (): ProfitReport => ({
  period: '2026-12', schools: [profit()], total: profit({ school_id: '', school_name: '' }), result_after_pro_labore_cents: -211860, unallocated_fixed_cents: 0,
  params: { tax_pct: 16, payment_fee_pct: 2, default_pct: 3, support_cents: 17500, setup_cost_cents: 60000, fixed_costs_cents: 301200, pro_labore_cents: 0 },
})

const commissions = (): CommissionReport => ({
  period: '2026-12', tax_pct: 16, total_cents: 20160, by_rep: [{ sales_rep: 'Ana', commission_cents: 20160 }],
  lines: [{ school_id: 'sch_1', school_name: 'Escola Um', contract_id: 'ctr_1', sales_rep: 'Ana', pct: 10, months: 12, received_cents: 240000, tax_cents: 38400, base_cents: 201600, commission_cents: 20160 }],
})

describe('Cobrança e rentabilidade (DIDAX-COM-005)', () => {
  it('rentabilidade: margem de contribuição separada do resultado alocado, alerta de IA acima de 15% e premissas', async () => {
    signIn('financeiro')
    const api = mockApi({ 'GET /auth/me': null, 'GET /finance/profitability': profitReport() })
    renderRoutes(routes, '/financeiro/rentabilidade')
    const table = within(await screen.findByRole('table'))
    expect(table.getByText('Escola Um')).toBeInTheDocument()
    expect(table.getByText('20% do MRR')).toBeInTheDocument()
    expect(screen.getByText('Margem de contribuição', { selector: '.kpi__label, dt, span, div' })).toBeInTheDocument()
    expect(screen.getByText('Após pró-labore')).toBeInTheDocument()
    expect(screen.getByText(/Impostos 16% · meios de pagamento 2% · inadimplência 3%/)).toBeInTheDocument()
    expect(api.calls.find((c) => c.path === '/finance/profitability')?.url.searchParams.get('period')).toMatch(/^\d{4}-\d{2}$/)
  })

  it('comissões: por responsável, com base sem impostos', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /finance/commissions': commissions() })
    renderRoutes(routes, '/financeiro/comissoes')
    const table = within(await screen.findByRole('table'))
    expect(table.getByText('10% por 12 meses')).toBeInTheDocument()
    expect(table.getByText('R$ 2.016,00', { exact: false })).toBeInTheDocument()
    expect(screen.getAllByText('Ana').length).toBeGreaterThan(0)
  })

  it('alunos faturáveis: foto acima do contrato pede decisão e aplicar envia a versão lida', async () => {
    signIn('financeiro')
    const perStudent = contract({ mode: 'por_aluno', students: 100, student_price_cents: 490, minimum_cents: 99000, monthly_cents: 99000 })
    const api = mockApi({
      'GET /auth/me': null,
      'GET /contracts': { items: [row()] },
      'GET /schools/sch_1/contract': view({ current: perStudent, versions: [perStudent] }),
      'GET /schools/sch_1/terms': terms(),
      'GET /schools/sch_1/ai-budget': { configured: false, month: '2026-12', monthly_cents: 0, extra_cents: 0, limit_cents: 0, spent_cents: 0, percent: 0, level: 'ok', resets_on: '2027-01-01', suggested_cents: 0, brl_per_usd_cents: 540 },
      'GET /schools/sch_1/billable-counts': {
        counts: [{ id: 'sch_1:2026-12', school_id: 'sch_1', period: '2026-12', students: 250, contract_id: 'ctr_1', contract_version: 1, contract_students: 100, taken_at: '2026-12-01T03:00:00Z', pending: true, decision: '', decided_by: '', decided_at: null, decide_note: '', applied_from: '' }],
      },
      'POST /schools/sch_1/billable-counts/2026-12': view({ current: { ...perStudent, students: 250, version: 2 } }),
    })
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByText('Alunos faturáveis')).toBeInTheDocument()
    expect(await screen.findByText('Acima do contrato')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Decidir' }))
    const dialog = screen.getByRole('dialog', { name: /Contagem de/ })
    // 250 × R$ 4,90 = R$ 1.225,00, acima do mínimo de R$ 990.
    expect(within(dialog).getByText(/R\$ 1\.225,00/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Aplicar 250 alunos' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/schools/sch_1/billable-counts/2026-12')
    expect(call?.body).toEqual({ apply: true, note: '', version: 1 })
  })

  it('alunos faturáveis: reduzir sem justificativa fica bloqueado', async () => {
    signIn('financeiro')
    const perStudent = contract({ mode: 'por_aluno', students: 100, student_price_cents: 490, minimum_cents: 99000, monthly_cents: 99000 })
    mockApi({
      'GET /auth/me': null,
      'GET /contracts': { items: [row()] },
      'GET /schools/sch_1/contract': view({ current: perStudent, versions: [perStudent] }),
      'GET /schools/sch_1/terms': terms(),
      'GET /schools/sch_1/ai-budget': { configured: false, month: '2026-12', monthly_cents: 0, extra_cents: 0, limit_cents: 0, spent_cents: 0, percent: 0, level: 'ok', resets_on: '2027-01-01', suggested_cents: 0, brl_per_usd_cents: 540 },
      'GET /schools/sch_1/billable-counts': {
        counts: [{ id: 'sch_1:2026-12', school_id: 'sch_1', period: '2026-12', students: 80, contract_id: 'ctr_1', contract_version: 1, contract_students: 100, taken_at: '2026-12-01T03:00:00Z', pending: true, decision: '', decided_by: '', decided_at: null, decide_note: '', applied_from: '' }],
      },
    })
    renderRoutes(routes, '/contratos/escola/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Decidir' }))
    const dialog = screen.getByRole('dialog', { name: /Contagem de/ })
    expect(within(dialog).getByRole('button', { name: 'Aplicar 80 alunos' })).toBeDisabled()
    await userEvent.type(within(dialog).getByLabelText(/Justificativa da escola/), 'turma do 9º ano fechou')
    expect(within(dialog).getByRole('button', { name: 'Aplicar 80 alunos' })).toBeEnabled()
  })

  it('proposta: desconto estratégico exige justificativa e só vale no à vista', () => {
    const base = { ...emptyDraft(), name: 'Escola X', plan_ids: ['pln_core'], students: '100', upfront: true, strategic: true, sales_rep: ' Ana ' }
    expect(proposalBody(base).errors.justification).toBeTruthy()
    const ok = proposalBody({ ...base, justification: 'rede com cinco unidades' })
    expect(ok.body?.terms).toMatchObject({ strategic_discount: true, discount_justification: 'rede com cinco unidades', sales_rep: 'Ana' })
    const monthly = proposalBody({ ...base, upfront: false })
    expect(monthly.body?.terms).toMatchObject({ strategic_discount: false, discount_justification: '' })
  })
})
