import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import { STALE_MESSAGE } from '../hooks/useContractAction'
import { commercialRoutes } from '../routes'
import type { BillingResponse, Contract, ContractView, PriceTable } from '../types'

const render = (path: string) => renderRoutes([{ path: '/', children: commercialRoutes }], path)

const contract: Contract = {
  id: 'ctr_1',
  school_id: 'sch_1',
  proposal_id: 'prp_1',
  version: 3,
  status: 'vigente',
  mode: 'valor_fechado',
  package: 'gestao',
  fluency: true,
  letramento_teachers: 10,
  teachers: 10,
  credits_per_teacher: 200,
  franchise: 2000,
  monthly_cents: 250000,
  annual_cents: 0,
  brl_per_usd_cents: 550,
  starts_on: '2026-01-01',
  ends_on: '2026-12-31',
  billing_day: 10,
  notes: 'Reajuste anual pelo IPCA.',
  ended_on: '',
  end_reason: '',
  renewed_from: '',
  created_by: 'Ops',
  created_at: '2026-01-01T12:00:00Z',
  months: 12,
  ai_reference_monthly_micro_usd: 18_000_000,
  ai_reference_total_micro_usd: 216_000_000,
  ai_reference_per_credit_micro_usd: 9000,
}

const view: ContractView = {
  school_id: 'sch_1',
  current: contract,
  versions: [contract, { ...contract, id: 'ctr_0', version: 2, status: 'substituido', monthly_cents: 200000, created_at: '2025-12-01T12:00:00Z' }],
  charges: [
    {
      id: 'chg_1',
      contract_id: 'ctr_1',
      contract_version: 3,
      period: '2026-06',
      amount_cents: 250000,
      adjusted_cents: 0,
      paid_cents: 0,
      balance_cents: 250000,
      due_on: '2026-06-10',
      status: 'a_vencer',
      partial: false,
      moved: false,
      previous_price: false,
      cancelled_on: '',
      cancel_reason: '',
    },
  ],
  entries: [],
  summary: { contracted_cents: 3000000, received_cents: 1250000, to_receive_cents: 1750000, overdue_cents: 0 },
  ledger_version: 7,
  can_renew: false,
  finance: 'em_dia',
  expired: false,
  expiring: false,
  divergences: [],
  credits_monthly: 2000,
  credits_monthly_next: 2000,
  credits_next_period: '2026-07',
  today: '2026-06-15',
}

function session(routes: Record<string, unknown>) {
  signIn('financeiro')
  return mockApi({ 'GET /auth/me': operatorFor('financeiro'), ...routes })
}

describe('Comercial · contratos', () => {
  it('lista as mensalidades de todas as escolas com os totais', async () => {
    const billing: BillingResponse = {
      items: [{ ...view.charges[0], school_id: 'sch_1', school_name: 'Colégio Alfa', ledger_version: 7 }],
      totals: { due_month_cents: 250000, paid_month_cents: 100000, overdue_cents: 0, forecast_cents: 750000, contracts: 1 },
    }
    session({ 'GET /billing': billing })
    render('/comercial/contratos')
    expect(await screen.findByRole('link', { name: 'Colégio Alfa' })).toHaveAttribute('href', '/comercial/contratos/sch_1')
    expect(screen.getByText('Receita contratada no mês')).toBeInTheDocument()
    expect(screen.getByText('Recebido no mês')).toBeInTheDocument()
    expect(screen.getByText('A vencer', { selector: '.badge' })).toBeInTheDocument()
  })

  it('perfil sem a permissão comercial não vê a lista', async () => {
    signIn('operacional')
    const api = mockApi({ 'GET /auth/me': operatorFor('operacional') })
    render('/comercial/contratos')
    expect(await screen.findByText('Acesso negado')).toBeInTheDocument()
    expect(api.calls.some((c) => c.path === '/billing')).toBe(false)
  })

  it('mostra o contrato da escola: termos, receita contratada e histórico', async () => {
    session({ 'GET /schools/sch_1/contract': view })
    render('/comercial/contratos/sch_1')
    expect(await screen.findByText('Termos vigentes')).toBeInTheDocument()
    expect(screen.getByText('Gestão + Letramento')).toBeInTheDocument()
    expect(screen.getByText('Valor contratado (receita contratada)')).toBeInTheDocument()
    expect(screen.getByText('Reajuste anual pelo IPCA.')).toBeInTheDocument()
    expect(screen.getByText('Mensal')).toBeInTheDocument()
    // Custo de IA de referência: 2.000 créditos × US$ 0,009 = US$ 18,00/mês; 12 meses = US$ 216,00.
    expect(screen.getByText('Custo de IA de referência na Anthropic')).toBeInTheDocument()
    expect(screen.getByText(/US\$\s*18,00/)).toBeInTheDocument()
    expect(screen.getByText(/US\$\s*216,00/)).toBeInTheDocument()
    expect(screen.getByText('12 meses de vigência')).toBeInTheDocument()
    // Falsificação: o custo unitário não pode ser arredondado para US$ 0,01.
    expect(screen.getByText(/2\.000 créditos × US\$\s*0,009 por crédito/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('tab', { name: /Histórico de versões/ }))
    expect(screen.getByText('v2')).toBeInTheDocument()
  })

  it('editar exige a data de vigência e não chama a API sem ela', async () => {
    const api = session({ 'GET /schools/sch_1/contract': view })
    render('/comercial/contratos/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Editar' }))
    await userEvent.click(screen.getByRole('button', { name: 'Ver prévia' }))
    expect(screen.getByText('Informe a data de vigência da alteração.')).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'PUT')).toBe(false)
  })

  it('editar mostra a prévia da API e grava com a data de vigência', async () => {
    const api = session({
      'GET /schools/sch_1/contract': view,
      'PUT /schools/sch_1/contract': (url: URL) =>
        url.searchParams.get('preview') === '1'
          ? { update: ['2026-07', '2026-08'], kept: [], added: [], cancel: [], blocked: [] }
          : { ...view, current: { ...contract, version: 4, teachers: 12 } },
    })
    render('/comercial/contratos/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Editar' }))
    fireEvent.change(screen.getByLabelText(/Data de vigência/), { target: { value: '2026-07' } })
    const teachers = screen.getByLabelText('Vagas de professor')
    await userEvent.clear(teachers)
    await userEvent.type(teachers, '12')
    await userEvent.click(screen.getByRole('button', { name: 'Ver prévia' }))
    const dialog = await screen.findByRole('dialog')
    expect(dialog).toHaveTextContent('2 mensalidades passam a ter o valor novo a partir de jul/2026.')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Salvar contrato' }))
    await waitFor(() => expect(api.calls.filter((c) => c.method === 'PUT')).toHaveLength(2))
    const [preview, save] = api.calls.filter((c) => c.method === 'PUT')
    expect(preview.url.searchParams.get('preview')).toBe('1')
    expect(save.url.searchParams.get('preview')).toBeNull()
    expect(save.body).toEqual({ version: 3, teachers: 12, effective_from: '2026-07' })
  })

  it('encerrar só libera com o texto digitado e chama o endpoint de encerramento', async () => {
    const api = session({
      'GET /schools/sch_1/contract': view,
      'POST /schools/sch_1/contract/end': { ...view, current: null, versions: [{ ...contract, status: 'encerrado', ended_on: '2026-06-15', end_reason: 'Escola fechou' }] },
    })
    render('/comercial/contratos/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Encerrar' }))
    await userEvent.type(screen.getByLabelText(/Motivo/), 'Escola fechou')
    await userEvent.click(screen.getByRole('button', { name: 'Encerrar contrato' }))
    const dialog = await screen.findByRole('dialog')
    const confirm = within(dialog).getByRole('button', { name: 'Encerrar contrato' })
    expect(confirm).toBeDisabled()
    await userEvent.type(within(dialog).getByRole('textbox'), 'encerrar')
    expect(confirm).toBeDisabled()
    await userEvent.clear(within(dialog).getByRole('textbox'))
    await userEvent.type(within(dialog).getByRole('textbox'), 'ENCERRAR')
    expect(confirm).toBeEnabled()
    await userEvent.click(confirm)
    await waitFor(() => expect(api.calls.some((c) => c.method === 'POST' && c.path === '/schools/sch_1/contract/end')).toBe(true))
    const call = api.calls.find((c) => c.path === '/schools/sch_1/contract/end')
    expect(call?.body).toEqual({ version: 3, ended_on: '2026-06-15', reason: 'Escola fechou' })
    expect(await screen.findByText('Esta escola não tem contrato vigente')).toBeInTheDocument()
  })

  it('409 de versão desatualizada mostra mensagem clara e recarrega', async () => {
    const api = session({
      'GET /schools/sch_1/contract': view,
      'PUT /schools/sch_1/contract': new HttpError(409, 'o contrato foi alterado por outra pessoa', 'version_conflict'),
    })
    render('/comercial/contratos/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Editar' }))
    fireEvent.change(screen.getByLabelText(/Data de vigência/), { target: { value: '2026-07' } })
    await userEvent.type(screen.getByLabelText('Condições comerciais'), ' Novo texto.')
    await userEvent.click(screen.getByRole('button', { name: 'Ver prévia' }))
    expect((await screen.findAllByText(STALE_MESSAGE)).length).toBeGreaterThan(0)
    await waitFor(() => expect(api.calls.filter((c) => c.method === 'GET' && c.path === '/schools/sch_1/contract')).toHaveLength(2))
  })
})

describe('Comercial · planos e preços', () => {
  const table: PriceTable = { levels: { core: 8000, gestao: 12000 }, letramento: 2000, credits_per_teacher: 200, brl_per_usd_cents: 550, version: 5, updated_at: null }

  it('salva a tabela de preços com PUT e a versão lida', async () => {
    const api = session({
      'GET /proposals/prices': table,
      'PUT /proposals/prices': { ...table, levels: { core: 9000, gestao: 12000 }, version: 6 },
    })
    render('/comercial/planos?aba=precos')
    const core = await screen.findByLabelText('Core (R$)')
    expect(screen.getByText(/Contratos existentes e propostas já enviadas continuam com o preço da época/)).toBeInTheDocument()
    await userEvent.clear(core)
    await userEvent.type(core, '90,00')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar tabela' }))
    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT' && c.path === '/proposals/prices')).toBe(true))
    expect(api.calls.find((c) => c.method === 'PUT')?.body).toEqual({
      version: 5,
      levels: { core: 9000, gestao: 12000 },
      letramento: 2000,
      credits_per_teacher: 200,
      brl_per_usd_cents: 550,
    })
    expect(await screen.findByText('Tabela de preços salva.')).toBeInTheDocument()
  })

  it('planos sem API aparecem como funcionalidade pendente', async () => {
    session({})
    render('/comercial/planos')
    expect(await screen.findByText('Cadastro de planos')).toBeInTheDocument()
    expect(screen.getByRole('note')).toHaveTextContent('não existe cadastro de planos')
  })

  it('lista as propostas com valores da API', async () => {
    session({
      'GET /proposals': {
        proposals: [
          {
            id: 'prp_1',
            number: 7,
            status: 'enviada',
            expired: true,
            version: 2,
            created_by: 'Ops',
            created_at: '2026-06-01T12:00:00Z',
            updated_at: '2026-06-02T12:00:00Z',
            sent_at: '2026-06-02T12:00:00Z',
            decided_at: null,
            contract_id: '',
            direct: false,
            customer: { school_id: '', name: 'Escola Beta', legal_name: '', cnpj: '', city: 'Recife', uf: 'PE', contact_name: '', contact_email: '', contact_phone: '' },
            terms: { mode: 'por_professor', package: 'core', fluency: false, letramento_teachers: 0, teachers: 20, discount_pct: 0, fixed_cents: 0, fixed_period: '', credits_per_teacher: 200, months: 12, valid_until: '2026-06-05', notes: '' },
            totals: { unit_cents: 8000, letramento_cents: 0, gross_cents: 160000, discount_cents: 0, monthly_cents: 160000, total_cents: 1920000, annual_cents: 0, monthly_credits: 4000, ai_cost_cents: 19800, ai_share_pct: 12 },
          },
        ],
      },
    })
    render('/comercial/planos?aba=propostas')
    expect(await screen.findByRole('link', { name: 'Escola Beta' })).toBeInTheDocument()
    expect(screen.getByText('Vencida', { selector: '.badge' })).toBeInTheDocument()
  })
})
