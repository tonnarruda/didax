import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import { financeRoutes } from '../routes'
import { billing, credits, fairUse, fxRates, spend } from './fixtures'

function setup(path: string, extra: Record<string, unknown> = {}) {
  signIn('financeiro')
  const api = mockApi({
    'GET /auth/me': operatorFor('financeiro'),
    'GET /ai/spend': spend,
    'GET /billing': billing,
    'GET /credits': credits,
    'GET /fair-use': fairUse,
    'GET /fx-rates': fxRates,
    ...extra,
  })
  renderRoutes([{ path: '/', children: financeRoutes }], path)
  return api
}

const dialog = () => within(document.querySelector('dialog') as HTMLElement)

afterEach(() => vi.restoreAllMocks())

describe('Financeiro: visão geral', () => {
  it('mostra receita contratada, custo de IA e margem com rótulo estimado', async () => {
    const api = setup('/financeiro')
    expect(await screen.findByText('Receita contratada')).toBeInTheDocument()
    const margin = screen.getByText('Margem de contribuição').closest('.metric') as HTMLElement
    expect(margin).toHaveTextContent('(estimado)')
    // 1.500,00 − 60,00 = 1.440,00 (valores já calculados pela API)
    expect(margin).toHaveTextContent(/1\.440,00/)
    expect(screen.getByText('Custos de IA').closest('.metric')).toHaveTextContent('(estimado)')
    expect(screen.getAllByText(/não é valor recebido/i).length).toBeGreaterThan(0)
    expect(api.calls.find((c) => c.path === '/ai/spend')?.url.searchParams.get('period')).toMatch(/^\d{4}-\d{2}$/)
  })

  it('erro da API vira estado de erro', async () => {
    setup('/financeiro', { 'GET /ai/spend': new HttpError(500, 'falhou') })
    expect((await screen.findAllByText('falhou')).length).toBeGreaterThan(0)
  })
})

describe('Financeiro: rentabilidade', () => {
  it('fala em margem de contribuição estimada e nunca em lucro', async () => {
    setup('/financeiro/rentabilidade')
    expect(await screen.findByText('Escola Alfa')).toBeInTheDocument()
    // Escola sem contrato fica fora da margem.
    expect(screen.queryByText('Escola Beta')).not.toBeInTheDocument()
    expect(screen.queryByText(/lucro/i)).not.toBeInTheDocument()
    expect(document.body.textContent).not.toMatch(/lucro/i)
    expect(screen.getAllByText(/\(estimado\)/).length).toBeGreaterThan(0)
  })

  it.each(['/financeiro', '/financeiro/cambio', '/financeiro/consumo', '/financeiro/funcionalidades', '/financeiro/escolas'])('%s não usa a palavra lucro', async (path) => {
    setup(path)
    await screen.findByRole('heading', { level: 1 })
    await waitFor(() => expect(screen.queryByText('Carregando…')).not.toBeInTheDocument())
    expect(document.body.textContent).not.toMatch(/lucro/i)
  })
})

describe('Financeiro: custos por escola', () => {
  it('exporta CSV com os números da tabela', async () => {
    let blob: Blob | undefined
    URL.createObjectURL = vi.fn((b: Blob) => {
      blob = b
      return 'blob:x'
    }) as typeof URL.createObjectURL
    URL.revokeObjectURL = vi.fn()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined)
    setup('/financeiro/escolas')
    expect(await screen.findByText('Escola Alfa')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Exportar CSV' }))
    expect(click).toHaveBeenCalled()
    const text = await new Promise<string>((resolve) => {
      const r = new FileReader()
      r.onload = () => resolve(String(r.result))
      r.readAsText(blob!)
    })
    expect(text).toContain('Margem de contribuição estimada (R$)')
    expect(text).toMatch(/Escola Alfa;1500,00;50,00;8,0000;não disponível;50,00;1450,00/)
    expect(text).toMatch(/Escola Beta;0,00;10,00;2,0000;não disponível;10,00;sem contrato/)
    expect(text).not.toMatch(/lucro/i)
  })

  it('aba de uso justo altera o limite com confirmação', async () => {
    const api = setup('/financeiro/escolas', { 'PUT /fair-use/threshold': fairUse })
    await userEvent.click(await screen.findByRole('tab', { name: 'Uso justo' }))
    await userEvent.click(await screen.findByRole('button', { name: 'Alterar limite' }))
    const input = screen.getByLabelText(/Limite mensal por pessoa/)
    await userEvent.clear(input)
    await userEvent.type(input, '20')
    await userEvent.click(screen.getByRole('button', { name: 'Revisar' }))
    await userEvent.click(dialog().getByRole('button', { name: 'Alterar limite', hidden: true }))
    await waitFor(() => expect(api.calls.find((c) => c.method === 'PUT')?.body).toEqual({ threshold_usd: 20 }))
  })
})

describe('Financeiro: câmbio', () => {
  it('mostra a cotação vigente e o histórico com situação', async () => {
    setup('/financeiro/cambio')
    const metric = (await screen.findByText('Cotação vigente')).closest('.metric') as HTMLElement
    expect(metric).toHaveTextContent('5,85')
    expect(metric).toHaveTextContent('cadastro de câmbio')
    expect(await screen.findByText('Agendada')).toBeInTheDocument()
    expect(screen.getByText('Vigente')).toBeInTheDocument()
    expect(screen.getByText('Encerrada')).toBeInTheDocument()
  })

  it('cadastra nova cotação em centavos com confirmação', async () => {
    const api = setup('/financeiro/cambio', { 'POST /fx-rates': fxRates.items[0] })
    await screen.findByText('Vigente')
    await userEvent.type(screen.getByLabelText(/Cotação \(R\$ por US\$ 1,00\)/), '5,87')
    await userEvent.type(screen.getByLabelText(/Observação/), 'Fechamento PTAX')
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar cotação' }))
    await userEvent.click(dialog().getByRole('button', { name: 'Cadastrar', hidden: true }))
    await waitFor(() => {
      const body = api.calls.find((c) => c.method === 'POST')?.body as { brl_per_usd_cents: number; valid_from: string; note: string }
      expect(body.brl_per_usd_cents).toBe(587)
      expect(body.valid_from).toMatch(/^\d{4}-\d{2}-\d{2}$/)
      expect(body.note).toBe('Fechamento PTAX')
    })
  })

  it('bloqueia vigência no passado no formulário', async () => {
    const api = setup('/financeiro/cambio')
    await screen.findByText('Vigente')
    await userEvent.type(screen.getByLabelText(/Cotação \(R\$ por US\$ 1,00\)/), '5,87')
    const date = screen.getByLabelText(/Início da vigência/)
    await userEvent.clear(date)
    await userEvent.type(date, '2020-01-01')
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar cotação' }))
    expect(await screen.findByText(/não pode começar no passado/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
  })
})

describe('Financeiro: aporte sugerido na Anthropic', () => {
  it('mostra quanto aportar quando o disponível não cobre o comprometido', async () => {
    setup('/financeiro/consumo', {
      'GET /credits': { ...credits, anthropic: { ...credits.anthropic, available_micro_usd: 1_000_000, below_committed: true, suggested_topup_micro_usd: 4_000_000 } },
    })
    const label = await screen.findByText('Aporte sugerido')
    const card = label.closest('.metric') as HTMLElement
    expect(card).toHaveTextContent(/US\$\s*4,00/)
    expect(card).toHaveTextContent('o que falta para cobrir o mês')
  })

  it('aporte sugerido zero quando o saldo cobre', async () => {
    setup('/financeiro/consumo')
    const card = (await screen.findByText('Aporte sugerido')).closest('.metric') as HTMLElement
    expect(card).toHaveTextContent('já cobre o comprometido')
  })
})

describe('Financeiro: consumo de IA', () => {
  it('abre por provedor e modelo e registra aporte com confirmação', async () => {
    const api = setup('/financeiro/consumo', {
      'POST /credits/topups': { id: 't1', kind: 'aporte', amount_micro_usd: 25_500_000, at: '2026-12-18T10:00:00Z', note: '', operator_id: 'opr_1' },
    })
    expect((await screen.findAllByText('Anthropic')).length).toBeGreaterThan(0)
    expect(screen.getByText('claude-sonnet-5')).toBeInTheDocument()
    expect(screen.getByText('Operações sem contabilização')).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: 'Registrar aporte' }))
    await userEvent.type(screen.getByLabelText(/Valor do aporte/), '25,50')
    await userEvent.click(screen.getByRole('button', { name: 'Revisar' }))
    await userEvent.click(dialog().getByRole('button', { name: 'Registrar', hidden: true }))
    await waitFor(() => expect(api.calls.find((c) => c.method === 'POST')?.body).toEqual({ amount_usd: 25.5, note: '' }))
  })
})

describe('Financeiro: permissão', () => {
  it('perfil operacional não acessa', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': operatorFor('operacional') })
    renderRoutes([{ path: '/', children: financeRoutes }], '/financeiro')
    expect(await screen.findByText('Acesso negado')).toBeInTheDocument()
  })
})
