import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { BillingCharge } from '@/api/contractOps'
import type { FinanceOverview } from '@/api/finance'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { row, view } from '../../contracts/__tests__/fixtures'
import { parseMoney } from '../money'
import { financeRoutes } from '../routes'

const routes = [{ path: '/', children: financeRoutes }]

const overview: FinanceOverview = {
  mrr_cents: 1_500_000, arr_cents: 18_000_000, overdue_cents: 150_000, overdue_count: 1, overdue_schools: 1, paying_orgs: 3, ticket_cents: 500_000,
  churn_percent: 2.5, churn_cents: 37_500, billed_month_cents: 1_500_000, received_month_cents: 1_350_000, upcoming_cents: 1_500_000, upcoming_count: 10,
  expiring_contracts: 2, expired_contracts: 1, mrr_series: [{ month: '2026-11', cents: 1_400_000 }, { month: '2026-12', cents: 1_500_000 }],
}

const billing = (): { items: BillingCharge[]; totals: { due_month_cents: number; paid_month_cents: number; overdue_cents: number; forecast_cents: number; contracts: number } } => ({
  items: view().charges.map((c) => ({ ...c, school_id: 'sch_1', school_name: 'Escola Um', ledger_version: 7 })),
  totals: { due_month_cents: 150000, paid_month_cents: 0, overdue_cents: 150000, forecast_cents: 1800000, contracts: 1 },
})

const billingMocks = (over: Record<string, unknown> = {}) => ({
  'GET /auth/me': null,
  'GET /billing': billing(),
  'GET /contracts': { items: [row()] },
  'GET /schools/sch_1/contract': view(),
  ...over,
})

describe('parseMoney', () => {
  it.each([
    ['1.234,56', 123456],
    ['1234,5', 123450],
    ['R$ 0,10', 10],
    ['12.35', 1235],
    ['1.234', 123400],
    ['0,07', 7],
    ['1.000.000,01', 100000001],
  ])('%s → %i centavos', (text, cents) => expect(parseMoney(text)).toBe(cents))
  it.each(['', 'abc', '1,234', '12,3.4', '1.23.4'])('"%s" é inválido', (text) => expect(parseMoney(text)).toBeNaN())
})

describe('Financeiro (RF-006)', () => {
  it('visão geral mostra MRR, ARR, inadimplência, churn e o gráfico de MRR', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /finance/overview': overview })
    renderRoutes(routes, '/financeiro')
    expect(await screen.findByText('MRR')).toBeInTheDocument()
    expect(screen.getAllByText('R$ 15.000,00').length).toBeGreaterThan(0)
    expect(screen.getByText('R$ 180.000,00')).toBeInTheDocument()
    expect(screen.getByText('1 cobrança(s) · 1 escola(s)')).toBeInTheDocument()
    expect(screen.getByText('2,5%')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'MRR por mês' })).toBeInTheDocument()
  })

  it('erro na visão geral mostra "Tentar de novo"', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /finance/overview': new HttpError(500, 'falhou') })
    renderRoutes(routes, '/financeiro')
    expect(await screen.findByText('falhou')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })

  it('cobranças: status no vocabulário do PRD, organização e filtro por situação', async () => {
    signIn('financeiro')
    mockApi(billingMocks())
    renderRoutes(routes, '/financeiro/cobrancas')
    const table = within(await screen.findByRole('table'))
    expect(table.getByText('Em atraso')).toBeInTheDocument()
    expect(table.getByText('Pendente')).toBeInTheDocument()
    expect((await table.findAllByText('Rede Alfa')).length).toBe(2)
    fireEvent.change(screen.getByRole('combobox', { name: 'Situação' }), { target: { value: 'vencida' } })
    expect(within(screen.getByRole('table')).queryByText('Pendente')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Exportar CSV' })).toBeEnabled()
  })

  it('cobranças: Operacional abre a escola mas não registra pagamento nem estorna', async () => {
    signIn('operacional')
    mockApi(billingMocks({ 'GET /schools/sch_1/contract': view({ entries: [{ id: 'ent_1', kind: 'pagamento', paid_on: '2026-10-10', amount_cents: 150000, note: 'PIX · E123', charge_id: '', allocations: [], reversed: true, created_by: 'ops', created_at: '2026-10-10T12:00:00Z' }] }) }))
    renderRoutes(routes, '/financeiro/cobrancas')
    await userEvent.click((await screen.findAllByText('Escola Um'))[0])
    const drawer = await screen.findByRole('dialog')
    expect(await within(drawer).findByText('Estornado')).toBeInTheDocument()
    expect(within(drawer).queryByRole('button', { name: 'Registrar pagamento' })).not.toBeInTheDocument()
    expect(within(drawer).queryByRole('button', { name: 'Estornar' })).not.toBeInTheDocument()
    expect(within(drawer).queryByRole('button', { name: 'Desconto' })).not.toBeInTheDocument()
  })

  it('registrar pagamento exige origem, mostra a prévia e envia o corpo certo', async () => {
    signIn('financeiro')
    const api = mockApi(
      billingMocks({
        'POST /schools/sch_1/payments/preview': { items: [{ charge_id: 'chg_1', period: '2026-11', cents: 100050, balance_after_cents: 49950 }] },
        'POST /schools/sch_1/payments': view(),
      }),
    )
    renderRoutes(routes, '/financeiro/cobrancas')
    await userEvent.click((await screen.findAllByText('Escola Um'))[0])
    const drawer = await screen.findByRole('dialog')
    await userEvent.click(await within(drawer).findByRole('button', { name: 'Registrar pagamento' }))
    const dialog = screen.getByRole('dialog', { name: 'Registrar pagamento recebido' })
    const value = within(dialog).getByLabelText(/Valor recebido/)
    await userEvent.clear(value)
    await userEvent.type(value, '1.000,50')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Ver prévia' }))
    expect(within(dialog).getByText('Escolha o meio de pagamento.')).toBeInTheDocument()
    expect(within(dialog).getByText(/Identifique a origem/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.path.endsWith('/payments/preview'))).toBe(false)

    fireEvent.change(within(dialog).getByLabelText(/Meio de pagamento/), { target: { value: 'PIX' } })
    await userEvent.type(within(dialog).getByLabelText(/Identificação da origem/), 'E2E123')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Ver prévia' }))
    expect(await within(dialog).findByText(/depois falta/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Registrar pagamento' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/schools/sch_1/payments')
    expect(call?.body).toEqual({ ledger_version: 7, paid_on: '2026-12-21', amount_cents: 100050, note: 'PIX · E2E123', charge_ids: ['chg_1'] })
  })

  it('estornar pagamento pede confirmação e envia a versão do livro', async () => {
    signIn('financeiro')
    const entry = { id: 'ent_1', kind: 'pagamento' as const, paid_on: '2026-10-10', amount_cents: 150000, note: 'PIX · E1', charge_id: '', allocations: [], reversed: false, created_by: 'ops', created_at: '2026-10-10T12:00:00Z' }
    const api = mockApi(billingMocks({ 'GET /schools/sch_1/contract': view({ entries: [entry] }), 'POST /schools/sch_1/payments/ent_1/reverse': view({ entries: [{ ...entry, reversed: true }] }) }))
    renderRoutes(routes, '/financeiro/cobrancas')
    await userEvent.click((await screen.findAllByText('Escola Um'))[0])
    await userEvent.click(await screen.findByRole('button', { name: 'Estornar' }))
    const confirm = screen.getByRole('dialog', { name: 'Estornar pagamento' })
    await userEvent.click(within(confirm).getByRole('button', { name: 'Estornar' }))
    expect(api.calls.find((c) => c.path === '/schools/sch_1/payments/ent_1/reverse')?.body).toEqual({ ledger_version: 7 })
    expect(await screen.findByText('Estornado')).toBeInTheDocument()
  })

  it('câmbio: histórico e nova cotação só com financeiro.editar', async () => {
    signIn('operacional')
    const rates = { current: { id: 'fx_1', brl_per_usd_cents: 543, valid_from: '2026-12-01', created_at: '2026-11-30T00:00:00Z', created_by: 'ops' }, items: [{ id: 'fx_1', brl_per_usd_cents: 543, valid_from: '2026-12-01', created_at: '2026-11-30T00:00:00Z', created_by: 'ops' }] }
    mockApi({ 'GET /auth/me': null, 'GET /fx-rates': rates })
    renderRoutes(routes, '/financeiro/cambio')
    expect((await screen.findAllByText('R$ 5,43')).length).toBeGreaterThan(0)
    expect(screen.queryByRole('button', { name: 'Nova cotação' })).not.toBeInTheDocument()
  })

  it('câmbio: nova cotação em centavos', async () => {
    signIn('financeiro')
    const api = mockApi({ 'GET /auth/me': null, 'GET /fx-rates': { current: null, items: [] }, 'POST /fx-rates': { id: 'fx_2', brl_per_usd_cents: 551, valid_from: '2030-01-01', created_at: '', created_by: '' } })
    renderRoutes(routes, '/financeiro/cambio')
    await userEvent.click(await screen.findByRole('button', { name: 'Nova cotação' }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByText(/nunca no passado/)).toBeInTheDocument()
    await userEvent.type(within(dialog).getByLabelText(/US\$ 1 em reais/), '5,51')
    fireEvent.change(within(dialog).getByLabelText(/Vale a partir de/), { target: { value: '2030-01-01' } })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Registrar cotação' }))
    expect(api.calls.find((c) => c.method === 'POST' && c.path === '/fx-rates')?.body).toEqual({ brl_per_usd_cents: 551, valid_from: '2030-01-01', note: '' })
  })

  const balance = (over: Record<string, unknown> = {}) => ({
    check: null, purchased_after_check: false, spent_calls: 42, spent_partial: 0, spent_unpriced: 0,
    topups: [{ id: 'tp_1', kind: 'aporte', amount_micro_usd: 50_000_000, at: '2026-12-01T10:00:00Z', note: 'cartão', operator_id: 'opr_1' }],
    purchased_micro_usd: 50_000_000, spent_micro_usd: 10_000_000, available_micro_usd: 40_000_000, spent_since: '2026-12-01',
    daily_burn_micro_usd: 8_000_000, days_left: 5, ...over,
  })

  it('saldo no provedor: dias de saldo no ritmo atual; registrar aporte com confirmação', async () => {
    signIn('financeiro')
    const b = balance()
    const api = mockApi({ 'GET /auth/me': null, 'GET /ai/provider-balance': b, 'POST /ai/provider-balance/topups': b.topups[0] })
    renderRoutes(routes, '/financeiro/saldo-provedor')
    expect(await screen.findByText('Saldo no provedor (Anthropic)')).toBeInTheDocument()
    expect(screen.getByText('Dias de saldo no ritmo atual')).toBeInTheDocument()
    expect(screen.getByText('5 dias')).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent(/o saldo dura 5 dias/)
    expect(screen.queryByText(/[Cc]r[ée]dito|[Cc]omprometido|sugerido/)).not.toBeInTheDocument()
    expect(within(screen.getByRole('table')).getByText('Aporte')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Registrar aporte' }))
    const dialog = screen.getByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/Valor do aporte/), '1.234,56')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText(/US\$ 1\.234,56/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Registrar' }))
    expect(api.calls.find((c) => c.path === '/ai/provider-balance/topups')?.body).toEqual({ amount_usd: 1234.56, note: '' })
  })

  it('saldo no provedor: sem gasto recente não mostra alerta; conferência vai para /checks', async () => {
    signIn('financeiro')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /ai/provider-balance': balance({ daily_burn_micro_usd: 0, days_left: -1 }),
      'POST /ai/provider-balance/checks': { id: 'tp_2', kind: 'conferencia', amount_micro_usd: 39_000_000, at: '2026-12-21T10:00:00Z', note: '', operator_id: 'opr_1' },
    })
    renderRoutes(routes, '/financeiro/saldo-provedor')
    expect(await screen.findByText('Sem gasto recente')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Conferir saldo' }))
    const dialog = screen.getByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/Saldo no Console/), '39')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    await userEvent.click(within(dialog).getByRole('button', { name: 'Registrar' }))
    expect(api.calls.find((c) => c.path === '/ai/provider-balance/checks')?.body).toEqual({ balance_usd: 39, note: '' })
  })

  it('saldo no provedor: reserva das escolas e aporte sugerido', async () => {
    signIn('financeiro')
    const reserve = {
      monthly_micro_usd: 60_000_000, monthly_cents: 36_000, unestimated: ['Rede Pública X'],
      schools: [{ school_id: 'sch_ml', school_name: 'Escola Monteiro Lobato', package: 'core', students: 600, teachers_estimated: 30, correction_cents: 15_000, planning_cents: 6_450, monthly_cents: 21_450, monthly_micro_usd: 35_750_000, term_micro_usd: 429_000_000, brl_per_usd_cents: 600 }],
    }
    mockApi({ 'GET /auth/me': null, 'GET /ai/provider-balance': balance({ reserve, suggested_topup_micro_usd: 20_000_000 }) })
    renderRoutes(routes, '/financeiro/saldo-provedor')
    expect(await screen.findByText('Reserva das escolas')).toBeInTheDocument()
    expect(screen.getByText('Aporte sugerido')).toBeInTheDocument()
    expect(screen.getAllByText(/US\$\s?20,00/).length).toBeGreaterThan(0)
    expect(screen.getByText('Escola Monteiro Lobato')).toBeInTheDocument()
    expect(screen.getByText(/Rede Pública X/)).toBeInTheDocument()
  })
})
