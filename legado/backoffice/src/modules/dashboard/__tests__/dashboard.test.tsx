import { screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import type { Role } from '@/types/auth'
import { dashboardRoutes } from '../routes'

const dashboard = {
  generated_at: '2026-12-18T12:00:00Z',
  schools: 7,
  active_schools: 5,
  users: 120,
  active_users: 90,
  pending_users: 30,
  activation_rate: 0.75,
  active_7d: 40,
  ai_7d: 300,
  ai_30d: 1200,
  cost_month_micro_usd: 12_340_000,
  unpriced_30d: 0,
  month_start: '2026-12-01',
  ai_by_model: [{ model: 'claude-x', count: 1200, errors: 3, cost_micro_usd: 1, unpriced: 0 }],
  ai_by_day: [],
  ai_by_feature: [{ feature: 'plano_gerar', count: 800, errors: 2, cost_micro_usd: 1, models: [] }],
  per_school: [
    { id: 'sch_a', name: 'Escola A', status: 'active', cost_month_micro_usd: 5_000_000, margin_month_cents: 100000 },
    { id: 'sch_b', name: 'Escola B', status: 'active', cost_month_micro_usd: 0, margin_month_cents: null },
  ],
  low_activation: [],
  attention: [
    { school_id: 'sch_a', school_name: 'Escola A', kind: 'cobranca_vencida', detail: 'R$ 500 vencidos' },
    { school_id: 'sch_b', school_name: 'Escola B', kind: 'onboarding_parado', detail: 'parada há 9 dias' },
  ],
  billing: { due_month_cents: 300000, paid_month_cents: 150000, overdue_cents: 50000, forecast_cents: 900000, contracts: 4 },
}

const ops = {
  now: '2026-12-18T12:00:00Z',
  started_at: '2026-12-17T12:00:00Z',
  uptime_seconds: 86400,
  version: 'abc123',
  database: { ok: true, latency_ms: 4, error: '' },
  window_hours: 24,
  errors_total: 2,
  groups: [],
  client_errors_total: 11,
}

function setup(role: Role, routes: Record<string, unknown> = {}) {
  signIn(role)
  const api = mockApi({ 'GET /auth/me': operatorFor(role), 'GET /dashboard': dashboard, 'GET /ops/summary': ops, ...routes })
  renderRoutes([{ path: '/', children: dashboardRoutes }], '/')
  return api
}

describe('Dashboard', () => {
  it('agrupa os indicadores por área, com data de atualização e links', async () => {
    setup('super_admin')
    const comercial = await screen.findByRole('region', { name: 'Comercial' })
    expect(within(comercial).getByText('Escolas cadastradas').closest('a')).toHaveAttribute('href', '/escolas')
    expect(within(comercial).getByText('Escolas com contrato vigente').closest('a')).toHaveAttribute('href', '/comercial/contratos')
    expect(within(comercial).getByText('4')).toBeInTheDocument()
    expect(screen.getByText(/^Atualizado em \d{2}\/12\/2026/, { selector: 'p' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Operação' })).toHaveTextContent('Gerar plano de aula')
    expect(screen.getByRole('region', { name: 'Financeiro' })).toBeInTheDocument()
    expect(await screen.findByText('Erros 5xx (24 h)')).toBeInTheDocument()
    // O filtro por período não existe na API: a tela diz isso.
    expect(screen.getByText('Filtro por período')).toBeInTheDocument()
  })

  it('não apresenta estimado como recebido', async () => {
    setup('super_admin')
    const fin = await screen.findByRole('region', { name: 'Financeiro' })
    const cost = within(fin).getByText('Custo de IA no mês').closest('.metric')!
    expect(cost).toHaveTextContent('(estimado)')
    const paid = within(fin).getByText('Recebido no mês').closest('.metric')!
    expect(paid).not.toHaveTextContent('(estimado)')
    expect(paid).toHaveTextContent('R$ 1.500,00')
    expect(within(fin).getByText('Previsão dos próximos 3 meses').closest('.metric')).toHaveTextContent('(estimado)')
  })

  it('sem permissão financeiro, esconde o bloco financeiro e itens de cobrança', async () => {
    setup('operacional')
    await screen.findByRole('region', { name: 'Operação' })
    expect(screen.queryByRole('region', { name: 'Financeiro' })).not.toBeInTheDocument()
    expect(screen.queryByText('Cobrança vencida')).not.toBeInTheDocument()
    expect(screen.getByText('Onboarding parado')).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Tecnologia' })).toBeInTheDocument()
  })

  it('sem permissão suporte, não consulta a saúde da API', async () => {
    const api = setup('financeiro')
    await screen.findByRole('region', { name: 'Financeiro' })
    expect(screen.queryByRole('region', { name: 'Tecnologia' })).not.toBeInTheDocument()
    expect(api.calls.some((c) => c.path === '/ops/summary')).toBe(false)
    // Financeiro não acessa Escolas: o indicador não vira link.
    expect(screen.getByText('Escolas cadastradas').closest('a')).toBeNull()
  })

  it('mostra o erro da API com opção de tentar de novo', async () => {
    setup('super_admin', { 'GET /dashboard': new HttpError(500, 'falhou o painel') })
    expect(await screen.findByText('falhou o painel')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })

  it('aguenta resposta sem campos', async () => {
    setup('operacional', { 'GET /dashboard': {} })
    expect(await screen.findByRole('region', { name: 'Comercial' })).toBeInTheDocument()
  })
})
