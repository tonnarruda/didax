import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import type { Role } from '@/types/auth'
import { schoolsRoutes } from '../routes'
import { validCNPJ, validateProfile, emptyProfile } from '../validations/schoolProfile'

const school = {
  id: 'sch_alfa',
  name: 'Colégio Alfa',
  legal_name: 'Alfa Educação Ltda',
  cnpj: '11222333000181',
  address: { cep: '01001000', street: 'Rua A', number: '10', complement: '', district: 'Centro', city: 'São Paulo', uf: 'SP' },
  contact: { name: 'Ana', email: 'ana@alfa.com', phone: '11999998888' },
  status: 'active',
  created_at: '2026-01-10T10:00:00Z',
  users: 12,
  pending: 2,
  active: 9,
  disabled: 1,
  students: 100,
  classes: 5,
  modules: ['gestao'],
  teachers_active: 3,
  teachers_pending: 1,
  teacher_limit: 10,
  onboarding: 'em_uso',
  stalled_days: 0,
  finance: 'em_dia',
  contract: null,
}
const beta = { ...school, id: 'sch_beta', name: 'Escola Beta', legal_name: 'Beta SA', cnpj: '45723174000110', status: 'suspended', finance: 'sem_contrato' }

function setup(path: string, role: Role = 'super_admin', routes: Record<string, unknown> = {}) {
  signIn(role)
  const api = mockApi({
    'GET /auth/me': operatorFor(role),
    'GET /schools': { items: [school, beta] },
    'GET /schools/sch_alfa': school,
    'GET /schools/sch_alfa/users': { items: [] },
    ...routes,
  })
  renderRoutes([{ path: '/', children: schoolsRoutes }], path)
  return api
}

describe('Escolas: lista', () => {
  it('lista e busca por CNPJ', async () => {
    setup('/escolas')
    expect(await screen.findByText('Colégio Alfa')).toBeInTheDocument()
    expect(screen.getByText('Escola Beta')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Buscar escola'), '45.723')
    await waitFor(() => expect(screen.queryByText('Colégio Alfa')).not.toBeInTheDocument())
    expect(screen.getByText('Escola Beta')).toBeInTheDocument()
  })

  it('filtra por situação', async () => {
    setup('/escolas')
    await screen.findByText('Colégio Alfa')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Situação' }), 'suspended')
    expect(screen.queryByText('Colégio Alfa')).not.toBeInTheDocument()
    expect(screen.getByText('Escola Beta')).toBeInTheDocument()
  })

  it('mostra o erro da API', async () => {
    setup('/escolas', 'super_admin', { 'GET /schools': new HttpError(500, 'banco fora') })
    expect(await screen.findByText('banco fora')).toBeInTheDocument()
  })

  it('perfil sem operação não acessa', async () => {
    setup('/escolas', 'financeiro')
    expect(await screen.findByText('Acesso negado')).toBeInTheDocument()
  })
})

describe('Escolas: detalhe', () => {
  it('desativar chama o endpoint depois de confirmar', async () => {
    const api = setup('/escolas/sch_alfa', 'super_admin', { 'POST /schools/sch_alfa/suspend': { ...school, status: 'suspended' } })
    await userEvent.click(await screen.findByRole('button', { name: 'Desativar escola' }))
    const dialog = screen.getByRole('dialog')
    expect(dialog).toHaveTextContent('12 pessoas perdem o acesso')
    expect(dialog).toHaveTextContent('Nenhum dado é excluído')
    expect(api.calls.some((c) => c.method === 'POST' && c.path === '/schools/sch_alfa/suspend')).toBe(false)
    await userEvent.click(within(dialog).getByRole('button', { name: 'Desativar' }))
    await waitFor(() => expect(api.calls.some((c) => c.method === 'POST' && c.path === '/schools/sch_alfa/suspend')).toBe(true))
  })

  it('mostra as 6 abas para quem tem todas as permissões', async () => {
    setup('/escolas/sch_alfa')
    await screen.findByRole('button', { name: 'Desativar escola' })
    const tabs = screen.getAllByRole('tab').map((t) => t.textContent)
    expect(tabs).toEqual(['Dados gerais', 'Usuários', 'Contrato', 'Consumo de IA', 'Financeiro', 'Histórico de atividades'])
  })

  it('esconde Contrato, Consumo de IA e Financeiro sem a permissão', async () => {
    setup('/escolas/sch_alfa?aba=contrato', 'operacional')
    await screen.findByRole('button', { name: 'Desativar escola' })
    const tabs = screen.getAllByRole('tab').map((t) => t.textContent)
    expect(tabs).toEqual(['Dados gerais', 'Usuários', 'Histórico de atividades'])
    // Aba pedida pela URL sem permissão cai em Dados gerais.
    expect(screen.getByRole('tab', { name: 'Dados gerais' })).toHaveAttribute('aria-selected', 'true')
  })

  it('aba Contrato é somente leitura e leva ao Comercial', async () => {
    setup('/escolas/sch_alfa?aba=contrato', 'super_admin', {
      'GET /schools/sch_alfa/contract': {
        school_id: 'sch_alfa',
        current: {
          id: 'ctr_1', version: 2, status: 'vigente', package: 'gestao', fluency: true, teachers: 10, credits_per_teacher: 50, franchise: 500,
          monthly_cents: 288000, annual_cents: 0, starts_on: '2026-01-01', ends_on: '2026-12-31', billing_day: 10, notes: '', created_at: '2026-01-01T00:00:00Z',
        },
        versions: [], charges: [], entries: [], divergences: [], finance: 'em_dia', expired: false, expiring: false,
        summary: { contracted_cents: 0, received_cents: 0, to_receive_cents: 0, overdue_cents: 0 },
      },
    })
    expect(await screen.findByText('R$ 2.880,00 por mês')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Abrir no Comercial' })).toHaveAttribute('href', '/comercial/contratos/sch_alfa')
    expect(screen.queryByRole('button', { name: /Salvar|Encerrar|Renovar/ })).not.toBeInTheDocument()
  })

  it('aba Usuários desativa um usuário depois de confirmar', async () => {
    const api = setup('/escolas/sch_alfa?aba=usuarios', 'operacional', {
      'GET /schools/sch_alfa/users': {
        items: [{ id: 'usr_1', name: 'Bruno Diretor', role: 'diretor', login: 'bruno', email: 'b@alfa.com', status: 'active', classes: [], created_at: '2026-02-01T00:00:00Z' }],
      },
      'POST /users/usr_1/disable': { id: 'usr_1', status: 'disabled' },
    })
    expect(await screen.findByText('Bruno Diretor')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Desativar' }))
    await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Desativar' }))
    await waitFor(() => expect(api.calls.some((c) => c.method === 'POST' && c.path === '/users/usr_1/disable')).toBe(true))
  })
})

describe('Escolas: cadastro', () => {
  it('valida os campos e não chama a API com dados inválidos', async () => {
    const api = setup('/escolas/nova')
    await userEvent.click(await screen.findByRole('button', { name: 'Criar escola' }))
    expect(screen.getByText('Informe o nome.')).toBeInTheDocument()
    expect(screen.getByText('CNPJ inválido.')).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
  })

  it('valida CNPJ e perfil como o backoffice antigo', () => {
    expect(validCNPJ('11.222.333/0001-81')).toBe(true)
    expect(validCNPJ('11.111.111/1111-11')).toBe(false)
    const errs = validateProfile(emptyProfile(), { requireId: true })
    expect(Object.keys(errs)).toEqual(expect.arrayContaining(['id', 'name', 'legal_name', 'cnpj', 'cep', 'uf', 'contact_email', 'contact_phone']))
  })
})

describe('Escolas: franquia e modo de créditos', () => {
  const credits = (mode: string, allowance = 0) => ({
    balance: { period: '2026-12', mode, allowance, used: 0, available: allowance, blocked: false },
    by_user: [], by_feature: [], grants: [], margin: null,
  })
  const statement = { period: '2026-12', current: true, periods: ['2026-12'], summary: { allowance: 0, used: 0, uses: 0, from_allowance: 0, from_packages: 0, overage: 0 }, entries: [], people: [] }
  const dlg = () => within(document.querySelector('dialog') as HTMLElement)

  it('salva franquia e modo com PATCH, depois de confirmar a mudança', async () => {
    const api = setup('/escolas/sch_alfa?aba=consumo', 'super_admin', {
      'GET /schools/sch_alfa/credits': credits('sombra', 0),
      'GET /schools/sch_alfa/credits/statement': statement,
      'PATCH /schools/sch_alfa/credits': { credits_monthly: 150, credits_mode: 'ativo' },
    })
    const input = await screen.findByLabelText(/Franquia mensal/)
    await userEvent.clear(input)
    await userEvent.type(input, '150')
    await userEvent.selectOptions(screen.getByLabelText(/^Modo/), 'ativo')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar' }))
    expect(dlg().getByText(/Franquia mensal: 0 → 150 créditos/)).toBeInTheDocument()
    expect(dlg().getByText(/Modo: .*Sombra.* → .*Ativo/)).toBeInTheDocument()
    await userEvent.click(dlg().getByRole('button', { name: 'Salvar e aplicar', hidden: true }))
    await waitFor(() => expect(api.calls.find((c) => c.method === 'PATCH')?.body).toEqual({ credits_monthly: 150, credits_mode: 'ativo' }))
  })

  it('avisa quando fica ativo com franquia zero', async () => {
    setup('/escolas/sch_alfa?aba=consumo', 'super_admin', {
      'GET /schools/sch_alfa/credits': credits('sombra', 0),
      'GET /schools/sch_alfa/credits/statement': statement,
    })
    await userEvent.selectOptions(await screen.findByLabelText(/^Modo/), 'ativo')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar' }))
    expect(dlg().getByText(/ninguém da escola consegue usar a IA/)).toBeInTheDocument()
  })

  it('número inválido não envia', async () => {
    const api = setup('/escolas/sch_alfa?aba=consumo', 'super_admin', {
      'GET /schools/sch_alfa/credits': credits('ativo', 150),
      'GET /schools/sch_alfa/credits/statement': statement,
    })
    const input = await screen.findByLabelText(/Franquia mensal/)
    await userEvent.clear(input)
    await userEvent.type(input, '-5')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar' }))
    expect(await screen.findByText(/número inteiro de créditos/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'PATCH')).toBe(false)
  })

  // Falsificação do incidente de 18/12/2026: modo inválido gravado no banco
  // deixava a escola sem bloqueio e recusando contrato, sem nada na tela.
  it('modo inválido gravado aparece como alerta e pode ser corrigido', async () => {
    setup('/escolas/sch_alfa?aba=consumo', 'super_admin', {
      'GET /schools/sch_alfa/credits': credits('shadow', 0),
      'GET /schools/sch_alfa/credits/statement': statement,
    })
    expect(await screen.findByText(/O modo gravado \(shadow\) não é válido/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Salvar' })).toBeEnabled()
  })
})
