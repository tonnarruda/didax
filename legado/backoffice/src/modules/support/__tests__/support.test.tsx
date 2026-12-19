import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import { supportRoutes } from '../routes'
import { redact } from '../services/redact'
import type { OpsSummary } from '../types'

const SUMMARY: OpsSummary = {
  now: '2026-12-18T12:00:00Z',
  started_at: '2026-12-18T09:00:00Z',
  uptime_seconds: 3 * 3600 + 120,
  version: 'abcdef1234',
  database: { ok: true, latency_ms: 4 },
  window_hours: 24,
  errors_total: 3,
  groups: [
    {
      fingerprint: 'fp1',
      method: 'POST',
      route: 'POST /v1/assessments',
      status: 502,
      code: 'ai_unavailable',
      message: 'IA indisponível',
      count: 3,
      schools: 1,
      first_at: '2026-12-18T10:00:00Z',
      last_at: '2026-12-18T11:00:00Z',
      last_request_id: 'req_abc',
    },
  ],
  dropped_events: 0,
  client_errors: [],
  client_errors_total: 0,
}

function render(path: string) {
  return renderRoutes([{ path: '/', children: supportRoutes }], path)
}

describe('saúde dos serviços', () => {
  it('mostra API e banco respondendo', async () => {
    signIn('operacional')
    const api = mockApi({ 'GET /auth/me': operatorFor('operacional'), 'GET /ops/summary': SUMMARY })
    render('/suporte/saude')
    expect(await screen.findByText('Latência de 4 ms')).toBeInTheDocument()
    expect(screen.getAllByText('Respondendo')).toHaveLength(2)
    expect(screen.getByText('Versão abcdef1')).toBeInTheDocument()
    expect(api.calls.find((c) => c.path === '/ops/summary')!.url.searchParams.get('hours')).toBe('24')
    await userEvent.selectOptions(screen.getByLabelText('Janela'), '168')
    await waitFor(() => expect(api.calls.filter((c) => c.path === '/ops/summary').at(-1)!.url.searchParams.get('hours')).toBe('168'))
  })

  it('banco fora aparece como sem resposta', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': operatorFor('operacional'), 'GET /ops/summary': { ...SUMMARY, database: { ok: false, latency_ms: 0, error: 'timeout' } } })
    render('/suporte/saude')
    expect(await screen.findByText('Sem resposta')).toBeInTheDocument()
    expect(screen.getByText('timeout')).toBeInTheDocument()
  })

  it('erro da API mostra ErrorState', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': operatorFor('operacional'), 'GET /ops/summary': new HttpError(503, 'observabilidade indisponível') })
    render('/suporte/saude')
    expect(await screen.findByRole('alert')).toHaveTextContent('observabilidade indisponível')
    expect(screen.queryByText('Respondendo')).not.toBeInTheDocument()
  })

  it('perfil financeiro não acessa', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': operatorFor('financeiro') })
    render('/suporte/saude')
    expect(await screen.findByText('Acesso negado')).toBeInTheDocument()
  })
})

describe('erros', () => {
  it('agrupa por causa e abre as ocorrências sem expor dado sensível', async () => {
    signIn('operacional')
    const api = mockApi({
      'GET /auth/me': operatorFor('operacional'),
      'GET /ops/summary': SUMMARY,
      'GET /ops/events': {
        items: [
          {
            at: '2026-12-18T11:00:00Z',
            request_id: 'req_abc',
            status: 502,
            code: 'ai_unavailable',
            message: 'IA indisponível',
            cause_type: '*errors.errorString',
            cause_detail: 'falha para aluno@escola.com com Bearer abc.def.ghi',
            school_id: 'sch_a',
            school_name: 'Escola A',
            role: 'professor',
            stack: '',
            student_answer: 'RESPOSTA-SECRETA',
          },
        ],
      },
    })
    render('/suporte/erros')
    expect(await screen.findByText('IA indisponível', { selector: 'strong' })).toBeInTheDocument()
    expect(screen.getByText('req_abc')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Ver ocorrências' }))
    expect(await screen.findByText('Escola A')).toBeInTheDocument()
    const ev = api.calls.find((c) => c.path === '/ops/events')!
    expect(ev.url.searchParams.get('fingerprint')).toBe('fp1')
    expect(screen.getByText('Professor')).toBeInTheDocument()
    expect(screen.queryByText(/aluno@escola.com/)).not.toBeInTheDocument()
    expect(screen.queryByText(/abc\.def\.ghi/)).not.toBeInTheDocument()
    expect(screen.queryByText(/RESPOSTA-SECRETA/)).not.toBeInTheDocument()
  })

  it('aba de falhas de IA usa ai-quality', async () => {
    signIn('operacional')
    const row = { feature: 'prova', calls_only: false, calls: 10, errors: 2, failure_rate: 0.2, avg_cost_micro_usd: 12300 }
    mockApi({
      'GET /auth/me': operatorFor('operacional'),
      'GET /ops/summary': SUMMARY,
      'GET /ai-quality': { days: 7, since: '2026-12-11T00:00:00Z', rows: [row], total: { ...row, feature: 'total' } },
    })
    render('/suporte/erros')
    await userEvent.click(await screen.findByRole('tab', { name: 'Falhas de IA' }))
    expect(await screen.findByText('Gerar prova')).toBeInTheDocument()
    expect(screen.getByText(/2 falha\(s\) em 10 chamada\(s\)/)).toBeInTheDocument()
  })
})

describe('integrações', () => {
  it('mostra banco e IA e sinaliza o que falta como pendente', async () => {
    signIn('operacional')
    mockApi({
      'GET /auth/me': operatorFor('operacional'),
      'GET /ops/summary': SUMMARY,
      'GET /ai-quality': { days: 7, since: '', rows: [], total: { feature: 'total', calls_only: false, calls: 0, errors: 0, failure_rate: null, avg_cost_micro_usd: null } },
    })
    render('/suporte/integracoes')
    expect(await screen.findByText('Disponível')).toBeInTheDocument()
    expect(screen.getByText('Com falhas')).toBeInTheDocument()
    expect(screen.getByText('Operações com contabilização pendente')).toBeInTheDocument()
  })
})

describe('redact', () => {
  it('mascara e-mail, token e chave', () => {
    expect(redact('x@y.com sk-abcdefghijkl password=123')).toBe('[e-mail oculto] [chave oculta] password=[oculto]')
  })
})
