import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { Analytics, SchoolHealth } from '@/api/analytics'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { analyticsRoutes } from '../routes'

const school = (over: Partial<SchoolHealth> = {}): SchoolHealth => ({
  school_id: 'sch_1', school_name: 'Escola Um', organization_id: 'org_1', organization_name: 'Rede Alfa', status: 'active',
  score: 72, class: 'saudavel',
  factors: [
    { key: 'professores', label: 'Professores ativos', weight: 35, score: 80, detail: '8 de 10 professores usaram IA' },
    { key: 'evolucao', label: 'Evolução da utilização', weight: 0, score: -1, detail: 'sem uso anterior' },
  ],
  teachers_total: 10, teachers_active: 8, students: 300, days_active: 14, operations: 120, operations_prev: 100, features: 4,
  top_features: ['Correção', 'Questões'], last_activity_day: '2026-12-20', created_days_ago: 200, ...over,
})

const analytics = (over: Partial<Analytics> = {}): Analytics => ({
  from: '2026-11-21', to: '2026-12-20', teachers_registered: 40, teachers_active: 25, teachers_active_prev: 20, students_registered: 900,
  assessments: 11, questions: 220, lesson_plans: 33, essays_corrected: 44, adapted: 5, corrections: 66, ai_operations: 400, ai_operations_prev: 200,
  schools: [school(), school({ school_id: 'sch_2', school_name: 'Escola Nova', score: -1, class: 'implantacao', factors: [], created_days_ago: 10, operations: 0, operations_prev: 0, last_activity_day: '' })],
  feature_ranking: [{ key: 'correcao', label: 'Correção', operations: 150, errors: 2, input_tokens: 0, output_tokens: 0, cost_micro_usd: 0, cost_cents: 0, avg_cost_cents: 0, success_rate: 1, features: 1 }],
  distribution: { saudavel: 1, implantacao: 1 },
  weights: { professores: 35, frequencia: 30, diversidade: 20, evolucao: 15 },
  ...over,
})

const routes = [{ path: '/', children: analyticsRoutes }]

describe('Analytics (RF-008)', () => {
  it('mostra KPIs com comparação, Health Score e escola sem nota sem zero', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /analytics': analytics(), 'GET /organizations': { items: [] } })
    renderRoutes(routes, '/analytics')
    expect(await screen.findByText('Escola Um')).toBeInTheDocument()
    expect(screen.getByText('Questões geradas')).toBeInTheDocument()
    expect(screen.getByText(/\+100%.*período anterior/)).toBeInTheDocument()
    expect(screen.getByText('72')).toBeInTheDocument()
    expect(screen.getByText(/não o desempenho de aprendizagem/)).toBeInTheDocument()
    const nova = screen.getByText('Escola Nova').closest('tr')!
    const scoreCell = nova.querySelector('td[data-label="Health Score"]') as HTMLElement
    expect(scoreCell).toHaveTextContent('Em implantação')
    expect(scoreCell).not.toHaveTextContent('0')
    expect(screen.getByRole('link', { name: 'Alterar em Configurações' })).toHaveAttribute('href', '/configuracoes')
    expect(screen.getByRole('button', { name: 'Exportar CSV' })).toBeInTheDocument()
  })

  it('abre o painel com os fatores e manda o período para a API', async () => {
    signIn('super_admin')
    const api = mockApi({ 'GET /auth/me': null, 'GET /analytics': analytics(), 'GET /organizations': { items: [] } })
    renderRoutes(routes, '/analytics')
    await userEvent.click(await screen.findByText('Escola Um'))
    const panel = screen.getByRole('dialog', { name: 'Escola Um' })
    expect(within(panel).getByText('peso efetivo 35%')).toBeInTheDocument()
    expect(within(panel).getByText('fora do cálculo')).toBeInTheDocument()
    expect(within(panel).getByText('Sem base')).toBeInTheDocument()
    expect(within(panel).getByText('Questões')).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Período' }), { target: { value: '90' } })
    await screen.findAllByText('Escola Um')
    expect(api.calls.some((c) => c.path === '/analytics' && c.url.searchParams.get('days') === '90')).toBe(true)
  })

  it('erro com "Tentar de novo"', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /analytics': new HttpError(500, 'falhou'), 'GET /organizations': { items: [] } })
    renderRoutes(routes, '/analytics')
    expect(await screen.findByText('falhou')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })
})
