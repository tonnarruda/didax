import { screen, within } from '@testing-library/react'
import { routes } from '@/app/routes'
import { mockApi, renderRoutes, signIn } from '@/test/utils'
import { activeItem, NAVIGATION } from '../navigation'

const overview = {
  from: '2026-11-22', to: '2026-12-21', generated_at: '2026-12-21T12:00:00Z', orgs_active: 2, schools_total: 3, schools_active: 3,
  schools_onboarding: 1, schools_suspended: 0, teachers_registered: 10, teachers_active: 4, students_registered: 300, mrr_cents: 150000,
  ai_cost_cents: 2000, ai_operations: 120, margin_cents: 148000, ai_cost_30d_cents: 2000, orgs_series: [], schools_series: [],
  mrr_series: [], ai_cost_series: [], features: [], alerts: [],
}

function menu() {
  return within(screen.getByRole('complementary', { name: 'Menu principal' }))
}

describe('menu por perfil (§4.1, §3.2)', () => {
  it('Super Admin vê as três áreas no menu e as páginas da área como abas', async () => {
    signIn('super_admin')
    mockApi({ 'GET /auth/me': null, 'GET /overview': overview, 'GET /organizations': { items: [] }, 'GET /plans': { items: [] } })
    renderRoutes(routes, '/')
    for (const g of ['Operação', 'Negócio', 'Tecnologia']) expect(menu().getByRole('link', { name: g })).toBeInTheDocument()
    const tabs = within(screen.getByRole('navigation', { name: 'Páginas de Operação' }))
    expect(tabs.getByRole('link', { name: 'Organizações' })).toBeInTheDocument()
    expect(tabs.getByRole('link', { name: 'Dashboard' })).toHaveAttribute('aria-current', 'page')
    expect(await screen.findByText('R$ 1.500,00')).toBeInTheDocument()
  })

  it('Financeiro não vê Monitoramento nem Configurações nas abas de Tecnologia', () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /ai/consumption': { total: {}, by_day: [] }, 'GET /organizations': { items: [] }, 'GET /schools': { items: [] } })
    renderRoutes(routes, '/ia')
    const tabs = within(screen.getByRole('navigation', { name: 'Páginas de Tecnologia' }))
    expect(tabs.queryByRole('link', { name: 'Monitoramento' })).not.toBeInTheDocument()
    expect(tabs.queryByRole('link', { name: 'Configurações' })).not.toBeInTheDocument()
    expect(tabs.getByRole('link', { name: 'IA e consumo' })).toBeInTheDocument()
  })

  it('rota sem permissão mostra "Sem acesso" (o backend também recusa)', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null })
    renderRoutes(routes, '/configuracoes')
    expect(await screen.findByText('Sem acesso')).toBeInTheDocument()
  })
})

describe('activeItem', () => {
  it('escolhe o prefixo mais longo e não confunde / com tudo', () => {
    expect(activeItem('/organizacoes/org_1', NAVIGATION)?.label).toBe('Organizações')
    expect(activeItem('/', NAVIGATION)?.label).toBe('Dashboard')
    expect(activeItem('/ia', NAVIGATION)?.label).toBe('IA e consumo')
  })
})
