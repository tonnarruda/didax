import { fireEvent, screen } from '@testing-library/react'
import { mockApi, renderRoutes, signIn } from '@/test/utils'
import { dashboardRoutes } from '../routes'

const base = {
  from: '2026-11-22', to: '2026-12-21', generated_at: '2026-12-21T12:00:00Z', orgs_active: 2, schools_total: 3, schools_active: 3,
  schools_onboarding: 1, schools_suspended: 0, teachers_registered: 10, teachers_active: 4, students_registered: 300, mrr_cents: 150000,
  ai_cost_cents: 2000, ai_operations: 120, margin_cents: 148000, ai_cost_30d_cents: 2000,
  orgs_series: [{ month: '2026-12', cents: 2 }], schools_series: [{ month: '2026-12', cents: 3 }],
  mrr_series: [{ month: '2026-12', cents: 150000 }], ai_cost_series: [{ month: '2026-12', cents: 2000 }],
  features: [{ key: 'questoes', label: 'Geração de questões', operations: 80 }],
  alerts: [{ kind: 'atraso', severity: 'critico', title: 'Escola Um com pagamento atrasado', school_id: 'sch_1', link: 'financeiro' }],
}

describe('Dashboard (RF-001)', () => {
  it('mostra indicadores, alertas com link e reconsulta ao trocar o período', async () => {
    signIn('super_admin')
    const api = mockApi({ 'GET /auth/me': null, 'GET /overview': base, 'GET /organizations': { items: [] }, 'GET /plans': { items: [] } })
    renderRoutes([{ path: '/', children: dashboardRoutes }], '/')
    expect(await screen.findByText('Escola Um com pagamento atrasado')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ver escola' })).toHaveAttribute('href', '/escolas/sch_1')
    expect(screen.getByText('R$ 1.480,00')).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Período' }), { target: { value: '90' } })
    await screen.findByText('Escola Um com pagamento atrasado')
    expect(api.calls.some((c) => c.path === '/overview' && c.url.searchParams.get('days') === '90')).toBe(true)
  })
})
