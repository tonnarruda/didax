import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import { aiRoutes } from '../routes'
import type { AICatalog, AIDashboard, CalibrationReport, PricesResponse, RoutesResponse, WeightsResponse } from '../types'
import { todayBRT } from '../utils/format'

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

const sonnetPrice = {
  id: 'mp_1', provider: 'anthropic', model: 'claude-sonnet-5', unit: '1M tokens', currency: 'USD',
  rates: { input: 2, output: 10, cache_read: 0.2, cache_write: 2.5 },
  long_prompt_above: 200000, long_prompt: { input: 4, output: 20, cache_read: 0.4, cache_write: 5 },
  valid_from: '2026-11-03', note: 'página de preços', created_at: '2026-11-03T12:00:00Z', created_by: 'ops@didax.com.br',
}
const prices: PricesResponse = {
  current: [sonnetPrice],
  history: [sonnetPrice, { ...sonnetPrice, id: 'mp_0', valid_from: '2026-01-01', long_prompt_above: undefined, long_prompt: undefined, note: 'preço antigo' }],
  providers: ['anthropic'],
  note: 'O custo de cada chamada é gravado na hora, pelo preço em vigor: um preço novo só vale da vigência em diante.',
}

const routes: RoutesResponse = {
  current: { version: 3, at: '2026-12-10T12:00:00Z', by: 'ops@didax.com.br', note: 'chat mais barato', routes: [{ task: 'chat', provider: 'anthropic', model: 'claude-haiku-5-5' }] },
  history: [{ version: 3, at: '2026-12-10T12:00:00Z', by: 'ops@didax.com.br', note: 'chat mais barato', routes: [{ task: 'chat', provider: 'anthropic', model: 'claude-haiku-5-5' }] }],
  tasks: [
    { task: 'plano_gerar', default_provider: 'anthropic', default_model: 'claude-sonnet-5', default_from_env: true },
    { task: 'chat', default_provider: 'anthropic', default_model: 'claude-sonnet-5', default_from_env: false },
  ],
  providers: ['anthropic', 'openai'],
  models: { anthropic: ['claude-sonnet-5', 'claude-haiku-5-5'], openai: ['gpt-6', 'gpt-6-mini'] },
}

function setup(path: string, extra: Record<string, unknown> = {}) {
  signIn('super_admin')
  const api = mockApi({
    'GET /auth/me': operatorFor('super_admin'),
    'GET /ai/catalog': catalog,
    'GET /dashboard': dashboard,
    'GET /credits/weights': weights,
    'GET /credits/calibration': calibration,
    'GET /ai/prices': prices,
    'GET /ai/routes': routes,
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
    // Provedor novo = código + credencial; preço e rota se editam nas telas.
    expect(screen.getByText(/implementar no código da API o adaptador/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Preços dos modelos' })).toHaveAttribute('href', '/ia/precos')
    expect(screen.getByRole('link', { name: 'Configuração de funcionalidades' })).toHaveAttribute('href', '/ia/funcionalidades')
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

  it('mostra preços vigentes com faixa longa e o histórico, sem pendência RF-001', async () => {
    setup('/ia/precos')
    expect(await screen.findByText('Acima de 200.000 tokens')).toBeInTheDocument()
    expect(screen.getByText(/preço novo só vale da vigência em diante/)).toBeInTheDocument()
    expect(screen.getByText(/o torna escolhível/)).toBeInTheDocument()
    expect(screen.getByText('preço antigo')).toBeInTheDocument()
    expect(screen.getByText('Substituído')).toBeInTheDocument()
    expect(screen.queryByText(/Depende da refatoração/)).not.toBeInTheDocument()
  })

  async function fillPrice() {
    await screen.findByRole('form', { name: 'Novo preço' })
    await userEvent.type(screen.getByLabelText(/^Modelo/), 'claude-opus-5')
    await userEvent.type(screen.getByLabelText(/^Entrada \(US/), '3,75')
    await userEvent.type(screen.getByLabelText(/^Saída \(US/), '15')
    await userEvent.type(screen.getByLabelText(/^Leitura em cache \(US/), '0,3')
    await userEvent.type(screen.getByLabelText(/^Escrita em cache \(US/), '3,75')
    await userEvent.type(screen.getByLabelText(/^Observação/), 'página de preços')
  }

  it('preço novo chama POST com as taxas convertidas (vírgula → número)', async () => {
    const api = setup('/ia/precos', { 'POST /ai/prices': { ...sonnetPrice, id: 'mp_2', model: 'claude-opus-5' } })
    await fillPrice()
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar preço' }))
    await userEvent.click(dialog().getByRole('button', { name: 'Cadastrar', hidden: true }))
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === 'POST')?.body).toEqual({
        provider: 'anthropic',
        model: 'claude-opus-5',
        rates: { input: 3.75, output: 15, cache_read: 0.3, cache_write: 3.75 },
        valid_from: todayBRT(),
        note: 'página de preços',
      }),
    )
  })

  it('preço novo com faixa longa envia limite e taxas juntos', async () => {
    const api = setup('/ia/precos', { 'POST /ai/prices': sonnetPrice })
    await fillPrice()
    await userEvent.click(screen.getByRole('checkbox', { name: /faixa longa/ }))
    await userEvent.type(screen.getByLabelText(/^Faixa longa acima de/), '200000')
    await userEvent.type(screen.getByLabelText(/^Entrada na faixa longa/), '7,5')
    await userEvent.type(screen.getByLabelText(/^Saída na faixa longa/), '30')
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar preço' }))
    await userEvent.click(dialog().getByRole('button', { name: 'Cadastrar', hidden: true }))
    await waitFor(() => {
      const body = api.calls.find((c) => c.method === 'POST')?.body as Record<string, unknown>
      expect(body.long_prompt_above).toBe(200000)
      expect(body.long_prompt).toEqual({ input: 7.5, output: 30, cache_read: 0, cache_write: 0 })
    })
  })

  it('bloqueia vigência no passado e não envia', async () => {
    const api = setup('/ia/precos')
    await fillPrice()
    const date = screen.getByLabelText(/^Início da vigência/)
    expect(date).toHaveAttribute('min', todayBRT())
    fireEvent.change(date, { target: { value: '2020-01-01' } })
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar preço' }))
    expect(await screen.findByText(/não pode começar no passado/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
    expect(document.querySelector('dialog')?.open).toBeFalsy()
  })

  it('não aceita entrada zero nem texto', async () => {
    const api = setup('/ia/precos')
    await screen.findByRole('form', { name: 'Novo preço' })
    await userEvent.type(screen.getByLabelText(/^Modelo/), 'x')
    await userEvent.type(screen.getByLabelText(/^Entrada \(US/), '0')
    await userEvent.type(screen.getByLabelText(/^Saída \(US/), 'abc')
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar preço' }))
    expect(await screen.findByText('Precisa ser maior que zero.')).toBeInTheDocument()
    expect(screen.getByText(/Informe um número/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
  })
})

describe('IA: configuração de funcionalidades', () => {
  it('mostra a versão vigente, o padrão de cada funcionalidade e o histórico', async () => {
    setup('/ia/funcionalidades')
    expect(await screen.findByText('Gerar plano de aula')).toBeInTheDocument()
    expect(screen.getByText(/Versão vigente/)).toHaveTextContent('3')
    expect(screen.getByText(/AI_MODEL \(variável do servidor\)/)).toBeInTheDocument()
    expect(screen.getByText(/em até 30 segundos, sem deploy/)).toBeInTheDocument()
    expect(screen.getByText(/nem fallback/)).toBeInTheDocument()
    expect(screen.getByLabelText('Provedor de Chat do Tuco')).toHaveValue('anthropic')
    expect(screen.getByLabelText('Modelo de Chat do Tuco')).toHaveValue('claude-haiku-5-5')
    expect(screen.queryByText(/Alterar o provedor ou o modelo de uma funcionalidade/)).not.toBeInTheDocument()
  })

  async function saveRoutes(note = 'teste openai') {
    if (note) await userEvent.type(screen.getByLabelText(/^Motivo$|^Motivo \*/), note)
    await userEvent.click(screen.getByRole('button', { name: 'Salvar' }))
  }

  it('editor de rotas envia PUT com base_version e a tabela inteira', async () => {
    const api = setup('/ia/funcionalidades', { 'PUT /ai/routes': { ...routes.current, version: 4 } })
    await userEvent.selectOptions(await screen.findByLabelText('Provedor de Gerar plano de aula'), 'openai')
    await userEvent.selectOptions(screen.getByLabelText('Modelo de Gerar plano de aula'), 'gpt-6-mini')
    expect(screen.getByText('Alterada')).toBeInTheDocument()
    await saveRoutes()
    expect(dialog().getByText(/OpenAI · gpt-6-mini/)).toBeInTheDocument()
    await userEvent.click(dialog().getByRole('button', { name: 'Salvar e aplicar', hidden: true }))
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === 'PUT')?.body).toEqual({
        base_version: 3,
        routes: [
          { task: 'chat', provider: 'anthropic', model: 'claude-haiku-5-5' },
          { task: 'plano_gerar', provider: 'openai', model: 'gpt-6-mini' },
        ],
        note: 'teste openai',
      }),
    )
  })

  it('sem motivo não envia', async () => {
    const api = setup('/ia/funcionalidades')
    await userEvent.selectOptions(await screen.findByLabelText('Provedor de Gerar plano de aula'), 'openai')
    await userEvent.selectOptions(screen.getByLabelText('Modelo de Gerar plano de aula'), 'gpt-6-mini')
    await saveRoutes('')
    expect(await screen.findByText(/Informe o motivo/)).toBeInTheDocument()
    expect(document.querySelector('dialog')?.open).toBeFalsy()
    expect(api.calls.some((c) => c.method === 'PUT')).toBe(false)
  })

  it('409 nas rotas mostra o conflito e recarrega', async () => {
    const api = setup('/ia/funcionalidades', { 'PUT /ai/routes': new HttpError(409, 'versão desatualizada', 'conflict') })
    await userEvent.selectOptions(await screen.findByLabelText('Provedor de Gerar plano de aula'), 'openai')
    await userEvent.selectOptions(screen.getByLabelText('Modelo de Gerar plano de aula'), 'gpt-6-mini')
    await saveRoutes()
    await userEvent.click(dialog().getByRole('button', { name: 'Salvar e aplicar', hidden: true }))
    expect(await screen.findByText(/Outra pessoa gravou uma versão nova das rotas/)).toBeInTheDocument()
    await waitFor(() => expect(api.calls.filter((c) => c.method === 'GET' && c.path === '/ai/routes').length).toBeGreaterThan(1))
  })

  it('trocar o provedor recarrega a lista de modelos daquele provedor', async () => {
    setup('/ia/funcionalidades')
    const provider = await screen.findByLabelText('Provedor de Chat do Tuco')
    const options = () => within(screen.getByLabelText('Modelo de Chat do Tuco')).getAllByRole('option').map((o) => o.textContent)
    expect(options()).toEqual(['claude-sonnet-5', 'claude-haiku-5-5'])
    await userEvent.selectOptions(provider, 'openai')
    expect(options()).toEqual(['Escolha o modelo', 'gpt-6', 'gpt-6-mini'])
    // Falsificação: nunca escolhe um modelo sozinho (o primeiro podia ser o mais caro).
    expect(screen.getByLabelText('Modelo de Chat do Tuco')).toHaveValue('')
    expect(screen.getByRole('button', { name: 'Salvar' })).toBeDisabled()
  })

  it('voltar ao provedor padrão mantém o modelo padrão da funcionalidade', async () => {
    setup('/ia/funcionalidades')
    const provider = await screen.findByLabelText('Provedor de Gerar plano de aula')
    await userEvent.selectOptions(provider, 'anthropic')
    const model = screen.getByLabelText('Modelo de Gerar plano de aula') as HTMLSelectElement
    expect(model.value).not.toBe('')
    expect(model.value).toBe(routes.tasks.find((t) => t.task === 'plano_gerar')?.default_model)
  })

  it('"Padrão" remove a tarefa do envio', async () => {
    const api = setup('/ia/funcionalidades', { 'PUT /ai/routes': { ...routes.current, version: 4, routes: [] } })
    await userEvent.selectOptions(await screen.findByLabelText('Provedor de Chat do Tuco'), 'Padrão')
    expect(screen.queryByLabelText('Modelo de Chat do Tuco')).not.toBeInTheDocument()
    await saveRoutes('volta ao padrão')
    await userEvent.click(dialog().getByRole('button', { name: 'Salvar e aplicar', hidden: true }))
    await waitFor(() => expect(api.calls.find((c) => c.method === 'PUT')?.body).toEqual({ base_version: 3, routes: [], note: 'volta ao padrão' }))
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
