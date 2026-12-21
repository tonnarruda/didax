import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { FeatureFlag, Setting } from '@/api/settings'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { settingsRoutes } from '../routes'

const routes = [{ path: '/', children: settingsRoutes }]

const setting = (over: Partial<Setting>): Setting => ({
  key: 'x', category: 'geral', label: 'X', description: '', type: 'texto', value: '', default: '', technical: false, changed: false,
  version: 0, history: [], min: 0, max: 0, ...over,
})

const settings: Setting[] = [
  setting({ key: 'geral.nome_plataforma', label: 'Nome da plataforma', value: 'DIDAX', default: 'DIDAX' }),
  setting({
    key: 'analytics.health_pesos', category: 'analytics', label: 'Pesos do Health Score', type: 'pesos',
    value: { professores: 35, frequencia: 30, diversidade: 20, evolucao: 15 }, default: { professores: 35, frequencia: 30, diversidade: 20, evolucao: 15 },
  }),
  setting({
    key: 'tecnica.retencao_logs_dias', category: 'tecnica', label: 'Retenção dos logs técnicos (dias)', type: 'numero', value: 120, default: 90,
    technical: true, changed: true, min: 7, max: 730, updated_at: '2026-12-10T12:00:00Z', updated_by: 'ops@didax.com.br',
    history: [{ at: '2026-12-10T12:00:00Z', by: 'ops@didax.com.br', before: 90, after: 120 }],
  }),
]

const flag: FeatureFlag = { key: 'ia.correcao_v2', name: 'Correção v2', description: 'Nova correção', mode: 'organizacoes', organizations: ['org_1'], updated_at: '2026-12-01T00:00:00Z', updated_by: 'ops@didax.com.br' }

const base = { 'GET /auth/me': null, 'GET /settings': { items: settings }, 'GET /feature-flags': { items: [flag] }, 'GET /organizations': { items: [{ id: 'org_1', name: 'Rede Alfa' }, { id: 'org_2', name: 'Rede Beta' }] } }

describe('Configurações (RF-012)', () => {
  it('Técnico vê "Editar" só nas configurações técnicas', async () => {
    signIn('tecnico')
    mockApi(base)
    renderRoutes(routes, '/configuracoes')
    expect(await screen.findByText('Nome da plataforma')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Editar Retenção dos logs técnicos (dias)' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar Nome da plataforma' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar Pesos do Health Score' })).not.toBeInTheDocument()
    expect(screen.getByText(/altera só as configurações marcadas como técnicas/)).toBeInTheDocument()
  })

  it('mostra padrão, quem alterou e o histórico antes → depois', async () => {
    signIn('super_admin')
    mockApi(base)
    renderRoutes(routes, '/configuracoes')
    await screen.findByText('Retenção dos logs técnicos (dias)')
    expect(screen.getByText('Alterada')).toBeInTheDocument()
    expect(screen.getByText(/por ops@didax.com.br/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Ver histórico (1)' }))
    expect(screen.getByText('120', { selector: '.strong' })).toBeInTheDocument()
  })

  it('pesos precisam somar 100 antes de enviar', async () => {
    signIn('super_admin')
    const api = mockApi({ ...base, 'PUT /settings/analytics.health_pesos': settings[1] })
    renderRoutes(routes, '/configuracoes')
    await userEvent.click(await screen.findByRole('button', { name: 'Editar Pesos do Health Score' }))
    const dialog = within(screen.getByRole('dialog'))
    fireEvent.change(dialog.getByLabelText('Professores ativos (%)'), { target: { value: '50' } })
    expect(dialog.getByText(/Soma: 115%/)).toBeInTheDocument()
    await userEvent.click(dialog.getByRole('button', { name: 'Salvar' }))
    expect(dialog.getByRole('alert')).toHaveTextContent('A soma precisa dar 100%')
    expect(api.calls.some((c) => c.method === 'PUT')).toBe(false)
    fireEvent.change(dialog.getByLabelText('Frequência de utilização (%)'), { target: { value: '15' } })
    await userEvent.click(dialog.getByRole('button', { name: 'Salvar' }))
    expect(api.calls.find((c) => c.method === 'PUT')?.body).toEqual({ value: { professores: 50, frequencia: 15, diversidade: 20, evolucao: 15 } })
  })

  it('número fora da faixa não é enviado; recusa do servidor aparece', async () => {
    signIn('tecnico')
    const api = mockApi({ ...base, 'PUT /settings/tecnica.retencao_logs_dias': new HttpError(403, 'seu perfil só altera configurações técnicas', 'forbidden') })
    renderRoutes(routes, '/configuracoes')
    await userEvent.click(await screen.findByRole('button', { name: 'Editar Retenção dos logs técnicos (dias)' }))
    const dialog = within(screen.getByRole('dialog'))
    const input = dialog.getByLabelText('Valor')
    fireEvent.change(input, { target: { value: '5' } })
    await userEvent.click(dialog.getByRole('button', { name: 'Salvar' }))
    expect(dialog.getByText(/entre 7 e 730/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'PUT')).toBe(false)
    fireEvent.change(input, { target: { value: '30' } })
    await userEvent.click(dialog.getByRole('button', { name: 'Salvar' }))
    // A recusa mostra a explicação do backend, não uma mensagem genérica.
    expect(await dialog.findByText('Seu perfil só altera configurações técnicas.')).toBeInTheDocument()
  })

  it('flags: aviso D-20, Técnico só consulta, Super Admin cria por organização', async () => {
    signIn('tecnico')
    mockApi(base)
    renderRoutes(routes, '/configuracoes?aba=flags')
    expect(await screen.findByText('Correção v2')).toBeInTheDocument()
    expect(screen.getByText(/o app da escola ainda não lê nenhuma/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Nova flag' })).not.toBeInTheDocument()
  })

  it('Super Admin cria flag liberada para organizações escolhidas', async () => {
    signIn('super_admin')
    const api = mockApi({ ...base, 'PUT /feature-flags/ia.novo': { ...flag, key: 'ia.novo', name: 'Novo', organizations: ['org_2'] } })
    renderRoutes(routes, '/configuracoes?aba=flags')
    expect(await screen.findByText('Rede Alfa')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Nova flag' }))
    const dialog = within(screen.getByRole('dialog'))
    await userEvent.type(dialog.getByLabelText(/Chave/), 'ia.novo')
    await userEvent.type(dialog.getByLabelText(/Nome/), 'Novo')
    await userEvent.click(dialog.getByLabelText('Organizações escolhidas'))
    await userEvent.click(dialog.getByRole('button', { name: 'Salvar' }))
    expect(dialog.getByText('Escolha pelo menos uma organização.')).toBeInTheDocument()
    await userEvent.click(dialog.getByLabelText('Rede Beta'))
    await userEvent.click(dialog.getByRole('button', { name: 'Salvar' }))
    expect(api.calls.find((c) => c.method === 'PUT')?.body).toEqual({ name: 'Novo', description: '', mode: 'organizacoes', organizations: ['org_2'] })
    expect(await screen.findByText('ia.novo')).toBeInTheDocument()
  })
})
