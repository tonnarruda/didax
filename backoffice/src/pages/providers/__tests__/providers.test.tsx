import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { AICatalog, ModelPrice, PricesResponse, RoutesResponse } from '@/api/aiOps'
import { mockApi, renderRoutes, signIn } from '@/test/utils'
import { todayBRT } from '../../ai/aiFormat'
import { providersRoutes } from '../routes'

const routes = [{ path: '/', children: providersRoutes }]

const catalog: AICatalog = {
  providers: [
    { id: 'anthropic', name: 'Anthropic', integrated: true, active: true, credential_env: 'ANTHROPIC_API_KEY', credential_configured: true },
    { id: 'openai', name: 'OpenAI', integrated: false, active: false, credential_configured: false },
  ],
  default_model: 'claude-sonnet',
  prices: [{ provider: 'anthropic', model: 'claude-sonnet', unit: '1M tokens', currency: 'USD', input: 3, output: 15, cache_read: 0.3, cache_write: 3.75 }],
  prices_source: 'Cadastro de preços do backoffice.',
  tasks: [{ task: 'questoes', provider: 'anthropic', model: 'claude-haiku', default: false, routed: true }],
}

const routesData: RoutesResponse = {
  current: { version: 2, at: '2026-12-01T10:00:00Z', by: 'ops@didax.com.br', note: 'teste', routes: [{ task: 'questoes', provider: 'anthropic', model: 'claude-haiku' }] },
  history: [{ version: 2, at: '2026-12-01T10:00:00Z', by: 'ops', note: 'teste', routes: [{ task: 'questoes', provider: 'anthropic', model: 'claude-haiku' }] }],
  tasks: [
    { task: 'questoes', default_provider: 'anthropic', default_model: 'claude-sonnet', default_from_env: true },
    { task: 'quiz', default_provider: 'anthropic', default_model: 'claude-sonnet', default_from_env: false },
  ],
  providers: ['anthropic'],
  models: { anthropic: ['claude-haiku', 'claude-sonnet'] },
}

const price = (over: Partial<ModelPrice> = {}): ModelPrice => ({
  id: 'prc_1', provider: 'anthropic', model: 'claude-sonnet', unit: '1M tokens', currency: 'USD', rates: { input: 3, output: 15, cache_read: 0.3, cache_write: 3.75 },
  valid_from: '2026-01-01', created_at: '2026-01-01T10:00:00Z', created_by: 'ops', ...over,
})
const prices: PricesResponse = { current: [price()], history: [price(), price({ id: 'prc_0', valid_from: '2000-01-01', rates: { input: 2, output: 10, cache_read: 0, cache_write: 0 } })], providers: ['anthropic'], note: '' }

describe('Provedores e modelos', () => {
  it('Catálogo mostra provedores e se a credencial está configurada, nunca a chave', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /ai/catalog': catalog })
    const { container } = renderRoutes(routes, '/provedores')
    expect(await screen.findByText('OpenAI')).toBeInTheDocument()
    expect(screen.getByText('Configurada')).toBeInTheDocument()
    expect(screen.getByText('ANTHROPIC_API_KEY')).toBeInTheDocument()
    expect(screen.getByText('Rota do backoffice')).toBeInTheDocument()
    expect(container.textContent).not.toMatch(/sk-/)
  })

  it('Rotas: perfil só leitura vê a rota em uso, sem editar', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /ai/routes': routesData })
    renderRoutes(routes, '/provedores/rotas')
    expect(await screen.findAllByText('Geração de questões')).not.toHaveLength(0)
    expect(screen.getByText('Anthropic · claude-haiku')).toBeInTheDocument()
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Salvar nova versão' })).not.toBeInTheDocument()
  })

  it('Rotas: técnico troca o modelo e grava nova versão com motivo e base_version', async () => {
    signIn('tecnico')
    const api = mockApi({ 'GET /auth/me': null, 'GET /ai/routes': routesData, 'PUT /ai/routes': routesData.current })
    renderRoutes(routes, '/provedores/rotas')
    fireEvent.change(await screen.findByLabelText('Provedor de Gerar quiz'), { target: { value: 'anthropic' } })
    expect(screen.getByRole('button', { name: 'Salvar nova versão' })).toBeEnabled()
    fireEvent.change(screen.getByLabelText('Modelo de Gerar quiz'), { target: { value: 'claude-haiku' } })
    await userEvent.click(screen.getByRole('button', { name: 'Salvar nova versão' }))
    await userEvent.type(screen.getByLabelText(/^Motivo/), 'custo menor')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar e aplicar' }))
    const call = api.calls.find((c) => c.method === 'PUT' && c.path === '/ai/routes')
    expect(call?.body).toEqual({
      base_version: 2,
      routes: [
        { task: 'questoes', provider: 'anthropic', model: 'claude-haiku' },
        { task: 'quiz', provider: 'anthropic', model: 'claude-haiku' },
      ],
      note: 'custo menor',
    })
  })

  it('Preços: lista vigentes e histórico; financeiro não cadastra', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /ai/prices': prices })
    renderRoutes(routes, '/provedores/precos')
    expect(await screen.findByText('Preços vigentes')).toBeInTheDocument()
    expect(screen.getAllByText('Vigente')).not.toHaveLength(0)
    expect(screen.getByText('Substituído')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Nova versão de preço' })).not.toBeInTheDocument()
  })

  it('Preços: técnico cadastra nova versão, sem vigência no passado', async () => {
    signIn('tecnico')
    const api = mockApi({ 'GET /auth/me': null, 'GET /ai/prices': prices, 'POST /ai/prices': price({ id: 'prc_2' }) })
    renderRoutes(routes, '/provedores/precos')
    await userEvent.click(await screen.findByRole('button', { name: 'Nova versão de claude-sonnet' }))
    const dialog = screen.getByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/^Entrada/), '2,5')
    await userEvent.type(within(dialog).getByLabelText(/^Saída/), '12')
    await userEvent.type(within(dialog).getByLabelText(/^Motivo ou fonte/), 'tabela nova do provedor')
    fireEvent.change(within(dialog).getByLabelText(/^Vale a partir de/), { target: { value: '2001-01-01' } })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText(/não pode ser no passado: o histórico/)).toBeInTheDocument()
    const today = todayBRT()
    fireEvent.change(within(dialog).getByLabelText(/^Vale a partir de/), { target: { value: today } })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar preço' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/ai/prices')
    expect(call?.body).toEqual({
      provider: 'anthropic', model: 'claude-sonnet', rates: { input: 2.5, output: 12, cache_read: 0, cache_write: 0 }, valid_from: today, note: 'tabela nova do provedor',
    })
  })
})
