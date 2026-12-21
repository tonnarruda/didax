import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { AIQuality, OpsSummary } from '@/api/ops'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { redact } from '../redact'
import { monitoringRoutes } from '../routes'

const routes = [{ path: '/', children: monitoringRoutes }]

const summary: OpsSummary = {
  now: '2026-12-21T12:00:00Z', started_at: '2026-12-20T12:00:00Z', uptime_seconds: 86_400 + 3600 * 2, version: '1.2.3',
  database: { ok: true, latency_ms: 12 }, window_hours: 24, errors_total: 7,
  groups: [{
    fingerprint: 'fp_1', method: 'POST', route: '/v1/assessments', status: 500, code: 'ai_unavailable', message: 'falha ao chamar ana@escola.com',
    count: 7, schools: 2, first_at: '2026-12-21T08:00:00Z', last_at: '2026-12-21T11:00:00Z', last_request_id: 'req_abc',
  }],
  dropped_events: 0,
  client_errors: [{ method: 'GET', route: '/v1/plans', status: 403, code: 'forbidden', count: 3, schools: 1, last_at: '2026-12-21T10:00:00Z' }],
  client_errors_total: 3,
}

const quality: AIQuality = {
  days: 30, since: '2026-11-21T00:00:00Z',
  rows: [{ feature: 'prova', calls_only: false, generated: 10, published: 8, discarded: 1, approval: 0.8, edit_rate: 0.2, calls: 50, errors: 15, failure_rate: 0.3, avg_cost_micro_usd: 40_000 }],
  total: { feature: '', calls_only: false, generated: 10, published: 8, discarded: 1, approval: 0.8, edit_rate: 0.2, calls: 50, errors: 15, failure_rate: 0.3, avg_cost_micro_usd: 40_000 },
}

const base = { 'GET /auth/me': null, 'GET /ops/summary': summary, 'GET /ai-quality': quality }

describe('Monitoramento (RF-010)', () => {
  it('mostra saúde, grupos de erro, 4xx e falhas da IA', async () => {
    signIn('operacional')
    const api = mockApi(base)
    renderRoutes(routes, '/monitoramento')
    expect(await screen.findByText('Respondendo')).toBeInTheDocument()
    expect(screen.getByText('Versão 1.2.3')).toBeInTheDocument()
    expect(screen.getByText('1 d 2 h')).toBeInTheDocument()
    expect(screen.getAllByText('POST /v1/assessments')).not.toHaveLength(0)
    expect(screen.getByText('falha ao chamar [e-mail oculto]')).toBeInTheDocument()
    expect(screen.queryByText(/ana@escola\.com/)).not.toBeInTheDocument()
    expect(screen.getByText('Sem permissão')).toBeInTheDocument()
    expect(await screen.findByText('Falhas e qualidade da IA')).toBeInTheDocument()
    expect(await screen.findByText('Criação de avaliações')).toBeInTheDocument()
    expect(api.calls.find((c) => c.path === '/ops/summary')?.url.searchParams.get('hours')).toBe('24')
  })

  it('troca a janela e abre o detalhe do grupo com dados sensíveis mascarados', async () => {
    signIn('tecnico')
    const api = mockApi({
      ...base,
      'GET /ops/events': {
        items: [{ at: '2026-12-21T11:00:00Z', request_id: 'req_abc', status: 500, code: 'ai_unavailable', message: 'x', cause_type: '*errors.errorString', cause_detail: 'Authorization: Bearer abc.def.ghi', school_id: 'sch_1', school_name: 'Escola Um', role: 'professor', stack: 'goroutine 1\npassword=segredo123' }],
      },
    })
    renderRoutes(routes, '/monitoramento')
    await screen.findByText('Respondendo')
    fireEvent.change(screen.getByRole('combobox', { name: 'Janela' }), { target: { value: '168' } })
    expect(await screen.findByText('Respondendo')).toBeInTheDocument()
    expect(api.calls.filter((c) => c.path === '/ops/summary').at(-1)?.url.searchParams.get('hours')).toBe('168')
    await userEvent.click(screen.getAllByText('POST /v1/assessments')[0])
    const panel = await screen.findByRole('dialog')
    expect(await within(panel).findByText(/Escola Um/)).toBeInTheDocument()
    expect(within(panel).getByText(/Authorization: \[oculto\]/)).toBeInTheDocument()
    expect(panel.textContent).not.toMatch(/segredo123|abc\.def\.ghi/)
    expect(api.calls.find((c) => c.path === '/ops/events')?.url.searchParams.get('fingerprint')).toBe('fp_1')
    expect(within(panel).queryByRole('button', { name: /Editar|Excluir|Remover/ })).not.toBeInTheDocument()
  })

  it('erro do servidor mostra "Tentar de novo"', async () => {
    signIn('operacional')
    mockApi({ ...base, 'GET /ops/summary': new HttpError(503, 'observabilidade indisponível') })
    renderRoutes(routes, '/monitoramento')
    expect(await screen.findByText('observabilidade indisponível')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'Tentar de novo' })).not.toHaveLength(0)
  })

  it('perfil sem monitoramento.ler vê "Sem acesso"', async () => {
    signIn('financeiro')
    mockApi(base)
    renderRoutes(routes, '/monitoramento')
    expect(await screen.findByText('Sem acesso')).toBeInTheDocument()
  })

  it('redact mascara token, chave, e-mail e CPF', () => {
    expect(redact('sk-ant-1234567890abc ana@x.com.br 123.456.789-09 token=xyz')).toBe('[chave oculta] [e-mail oculto] [CPF oculto] token=[oculto]')
  })
})
