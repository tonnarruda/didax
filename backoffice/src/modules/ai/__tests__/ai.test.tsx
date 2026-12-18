import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import { aiRoutes } from '../routes'
import type { AICatalog, AIDashboard, CalibrationReport, WeightsResponse } from '../types'

const catalog: AICatalog & { providers: (AICatalog['providers'][number] & { credential?: string })[] } = {
  providers: [
    // Campo extra simulando vazamento: a tela não pode mostrar valor de credencial.
    { id: 'anthropic', name: 'Anthropic', integrated: true, active: true, credential_env: 'ANTHROPIC_API_KEY', credential_configured: true, credential: 'sk-ant-SEGREDO' },
    { id: 'openai', name: 'OpenAI', integrated: false, active: false, credential_configured: false },
  ],
  default_model: 'claude-sonnet-5',
  prices: [
    { provider: 'anthropic', model: 'claude-sonnet-5', unit: '1M tokens', currency: 'USD', input: 2, output: 10, cache_read: 0.2, cache_write: 2.5 },
    { provider: 'anthropic', model: 'claude-haiku-5-5', unit: '1M tokens', currency: 'USD', input: 0.1, output: 0.5, cache_read: 0.01, cache_write: 0.125 },
  ],
  prices_source: 'Tabela de preços de lista da Anthropic no código da API (consulta de 2026-11-03).',
  tasks: [
    { task: 'plano_gerar', provider: 'anthropic', model: 'claude-sonnet-5', default: true },
    { task: 'chat', provider: 'anthropic', model: 'claude-haiku-5-5', default: false },
  ],
}

const dashboard: AIDashboard = {
  generated_at: '2026-12-18T12:00:00Z', ai_7d: 30, ai_30d: 120, cost_30d_micro_usd: 10_000_000, unpriced_30d: 0,
  ai_by_model: [{ model: 'claude-sonnet-5', count: 120, errors: 3, tokens: { input: 1, output: 1, cache_read: 0, cache_write: 0 }, cost_micro_usd: 10_000_000, unpriced: 0 }],
  ai_by_feature: [], ai_by_day: [],
}

const weights: WeightsResponse = {
  current: { version: 'v3', weights: { plano_gerar: 5, chat: 1 }, at: '2026-12-01T12:00:00Z', operator_id: 'opr_1', note: 'ajuste', default: false },
  history: [],
  max_weight: 100,
}

const calibration: CalibrationReport = {
  features: [{ feature: 'plano_gerar', weight: 5, credits: 50, calls: 10, cost_micro_usd: 600_000, error_cost_micro_usd: 0, micro_usd_per_credit: 12_000, flag: 'prejuizo', uses: 10, suggested: 7, basis: 'custo_por_uso' }],
  reference_micro_usd_per_credit: 9000,
  max_weight: 100,
}

function setup(path: string, extra: Record<string, unknown> = {}) {
  signIn('super_admin')
  const api = mockApi({
    'GET /auth/me': operatorFor('super_admin'),
    'GET /ai/catalog': catalog,
    'GET /dashboard': dashboard,
    'GET /credits/weights': weights,
    'GET /credits/calibration': calibration,
    ...extra,
  })
  renderRoutes([{ path: '/', children: aiRoutes }], path)
  return api
}

const dialog = () => within(document.querySelector('dialog') as HTMLElement)

describe('IA: provedores', () => {
  it('mostra integração e estado da credencial, nunca o valor', async () => {
    setup('/ia/provedores')
    expect(await screen.findByText('Integrado')).toBeInTheDocument()
    expect(screen.getByText('Previsto, não integrado')).toBeInTheDocument()
    expect(screen.getByText('Sim')).toBeInTheDocument()
    expect(document.body.textContent).not.toContain('sk-ant')
    expect(document.body.textContent).not.toContain('SEGREDO')
    expect(screen.getByText(/DIDAX-RF-001/)).toBeInTheDocument()
  })

  it('perfil financeiro não acessa', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': operatorFor('financeiro') })
    renderRoutes([{ path: '/', children: aiRoutes }], '/ia/provedores')
    expect(await screen.findByText('Acesso negado')).toBeInTheDocument()
  })
})

describe('IA: modelos e preços', () => {
  it('marca os modelos em uso pelas funcionalidades', async () => {
    setup('/ia/modelos')
    expect(await screen.findByText('claude-haiku-5-5')).toBeInTheDocument()
    expect(screen.getAllByText('Em uso')).toHaveLength(2)
    expect(screen.getByText('Modelo padrão (AI_MODEL)')).toBeInTheDocument()
  })

  it('o check mostra só os modelos configurados (padrão e em uso)', async () => {
    const withExtra = {
      ...catalog,
      prices: [...catalog.prices, { provider: 'anthropic', model: 'claude-opus-4-6', unit: '1M tokens', currency: 'USD', input: 5, output: 25, cache_read: 0.5, cache_write: 6.25 }],
    }
    setup('/ia/modelos', { 'GET /ai/catalog': withExtra })
    expect(await screen.findByText('claude-opus-4-6')).toBeInTheDocument()
    const check = screen.getByRole('checkbox', { name: /somente os configurados/i })
    expect(check).not.toBeChecked()
    await userEvent.click(check)
    expect(screen.queryByText('claude-opus-4-6')).not.toBeInTheDocument()
    expect(screen.getByText('claude-sonnet-5')).toBeInTheDocument()
    expect(screen.getByText('claude-haiku-5-5')).toBeInTheDocument()
    expect(screen.getByText(/2 de 3/)).toBeInTheDocument()
    await userEvent.click(check)
    expect(screen.getByText('claude-opus-4-6')).toBeInTheDocument()
  })

  it('mostra a tabela de preços somente leitura com a origem', async () => {
    setup('/ia/precos')
    expect(await screen.findByText(/consulta de 2026-11-03/)).toBeInTheDocument()
    expect(screen.getByText('claude-sonnet-5')).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })
})

describe('IA: configuração de funcionalidades', () => {
  it('mostra o modelo de cada funcionalidade', async () => {
    setup('/ia/funcionalidades')
    expect(await screen.findByText('Gerar plano de aula')).toBeInTheDocument()
    expect(screen.getByText('Padrão (AI_MODEL)')).toBeInTheDocument()
  })

  async function editAndSave() {
    await userEvent.click(await screen.findByRole('tab', { name: 'Pesos de crédito' }))
    const input = await screen.findByLabelText('Novo peso de Gerar plano de aula')
    await userEvent.clear(input)
    await userEvent.type(input, '7')
    await userEvent.type(screen.getByLabelText(/Motivo da alteração/), 'calibração dez')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar nova versão' }))
    await userEvent.click(dialog().getByRole('button', { name: 'Salvar e aplicar', hidden: true }))
  }

  it('salva a tabela inteira com base_version', async () => {
    const api = setup('/ia/funcionalidades', { 'POST /credits/weights': { ...weights.current, version: 'v4' } })
    await editAndSave()
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === 'POST')?.body).toEqual({ base_version: 'v3', weights: { plano_gerar: 7, chat: 1 }, note: 'calibração dez' }),
    )
  })

  it('409 avisa o conflito e recarrega a tabela', async () => {
    const api = setup('/ia/funcionalidades', { 'POST /credits/weights': new HttpError(409, 'versão desatualizada', 'conflict') })
    await editAndSave()
    expect(await screen.findByText(/Outra pessoa gravou uma versão nova/)).toBeInTheDocument()
    await waitFor(() => expect(api.calls.filter((c) => c.method === 'GET' && c.path === '/credits/weights').length).toBeGreaterThan(1))
  })

  it('não salva peso fora da faixa', async () => {
    setup('/ia/funcionalidades')
    await userEvent.click(await screen.findByRole('tab', { name: 'Pesos de crédito' }))
    const input = await screen.findByLabelText('Novo peso de Chat do Tuco')
    await userEvent.clear(input)
    await userEvent.type(input, '0')
    expect(screen.getByText(/inteiro de 1 a 100/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Salvar nova versão' })).toBeDisabled()
  })
})
