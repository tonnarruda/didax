import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { setSession } from '@/auth/session'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import { contractsRoutes } from '../routes'
import { comPlans, conditions, contract, plan, proposal, row, terms, view } from './fixtures'

const routes = [{ path: '/', children: contractsRoutes }]

const schoolMocks = (over: Record<string, unknown> = {}) => ({
  'GET /auth/me': null,
  'GET /contracts': { items: [row()] },
  'GET /schools/sch_1/contract': view(),
  'GET /schools/sch_1/terms': terms(),
  'GET /plans': { items: [plan(), plan({ id: 'pln_2', name: 'Gestão Rede', package: 'gestao', price_per_student_cents: 1800, version: 2 })] },
  ...over,
})

describe('Planos e contratos (RF-005)', () => {
  it('lista contratos com status 2.0, plano, valores e alerta de licença; filtra por status', async () => {
    signIn('operacional')
    mockApi({
      'GET /auth/me': null,
      'GET /contracts': { items: [row(), row({ school_id: 'sch_2', school_name: 'Escola Dois', status: 'none', contract: null, plan_name: '', terms: terms({ plan_id: '' }), licensing: { licensed: 0, registered: 5, active: 5, percent: 0, over: false } })] },
    })
    renderRoutes(routes, '/contratos')
    expect(await screen.findByText('Escola Um')).toBeInTheDocument()
    const table = within(screen.getByRole('table'))
    expect(table.getAllByText('Rede Alfa')).toHaveLength(2)
    expect(table.getByText('Ativo')).toBeInTheDocument()
    expect(screen.getByText('R$ 1.500,00')).toBeInTheDocument()
    expect(screen.getByText('R$ 1.200,00')).toBeInTheDocument()
    expect(screen.getByText('Acima da licença (120%)')).toBeInTheDocument()
    expect(screen.getByText('Licença não definida')).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Status' }), { target: { value: 'none' } })
    expect(screen.queryByText('Escola Um')).not.toBeInTheDocument()
    expect(screen.getByText('Escola Dois')).toBeInTheDocument()
  })

  it('erro ao carregar contratos mostra "Tentar de novo"', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /contracts': new HttpError(500, 'banco fora') })
    renderRoutes(routes, '/contratos')
    expect(await screen.findByText('banco fora')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })

  it('perfil sem contratos.ler vê "Sem acesso"', async () => {
    const op = operatorFor('operacional')
    setSession({ token: 'tok', expiresAt: new Date(Date.now() + 60_000).toISOString(), issuedAt: Date.now(), operator: { ...op, permissions: ['dashboard'] } }, false)
    mockApi({ 'GET /auth/me': null })
    renderRoutes(routes, '/contratos')
    expect(await screen.findByText('Sem acesso')).toBeInTheDocument()
  })

  it('planos: só leitura para Operacional (sem "Novo plano" nem "Editar plano")', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /plans': { items: [plan()] } })
    renderRoutes(routes, '/contratos/planos')
    expect(await screen.findByText('Core Escola')).toBeInTheDocument()
    expect(screen.getByText('R$ 12,00 por aluno/mês · mínimo R$ 500,00')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Novo plano' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByText('Core Escola'))
    expect(await screen.findByText('Histórico de versões')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar plano' })).not.toBeInTheDocument()
  })

  it('cria plano convertendo reais em centavos sem float', async () => {
    signIn('financeiro')
    const api = mockApi({ 'GET /auth/me': null, 'GET /plans': { items: [] }, 'POST /plans': plan({ id: 'pln_3', name: 'Novo' }) })
    renderRoutes(routes, '/contratos/planos')
    await userEvent.click(await screen.findByRole('button', { name: 'Novo plano' }))
    await userEvent.type(screen.getByLabelText(/^Nome/), 'Novo')
    await userEvent.type(screen.getByLabelText(/Preço por aluno/), '12,35')
    await userEvent.type(screen.getByLabelText(/Mínimo mensal/), '1.234,56')
    // DIDAX-COM-004: o plano nasce vazio; quem monta escolhe cada recurso.
    expect(await screen.findByRole('checkbox', { name: 'Planos de aula' })).not.toBeChecked()
    expect(screen.queryByText('Core')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Marcar todo/ })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Redação ENEM' }))
    // Marcar Correção marca junto o que ela precisa; nenhum aviso.
    await userEvent.click(screen.getByRole('checkbox', { name: 'Correção de provas' }))
    expect(screen.getByRole('checkbox', { name: 'Questões e avaliações' })).toBeChecked()
    expect(screen.queryByText(/não funciona na escola/)).not.toBeInTheDocument()
    // A dependência fica presa enquanto Correção estiver marcada.
    expect(screen.getByRole('checkbox', { name: 'Questões e avaliações' })).toBeDisabled()
    expect(screen.getByText('Necessário para Correção de provas.')).toBeInTheDocument()
    // Tirando Correção, Questões se solta.
    await userEvent.click(screen.getByRole('checkbox', { name: 'Correção de provas' }))
    expect(screen.getByRole('checkbox', { name: 'Questões e avaliações' })).toBeEnabled()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Correção de provas' }))
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar plano' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/plans')
    expect(call?.body).toMatchObject({
      name: 'Novo', pricing: 'por_aluno', price_per_student_cents: 1235, minimum_cents: 123456, status: 'active',
      modules: ['avaliacoes', 'correcao', 'redacao_enem'], package: '', addons: [],
    })
  })

  it('painel do plano: marca os recursos e salva sem abrir a edição', async () => {
    signIn('financeiro')
    const core = plan({ id: 'pln_core', name: 'Escola Básica' })
    const api = mockApi({
      'GET /auth/me': null,
      'GET /plans': { items: [core] },
      'PUT /plans/pln_core': (_u: URL, init: RequestInit) => ({ ...core, ...JSON.parse(String(init.body)) }),
    })
    renderRoutes(routes, '/contratos/planos')
    await userEvent.click(await screen.findByText('Escola Básica'))
    const panel = screen.getByRole('dialog', { name: 'Escola Básica' })
    const save = within(panel).getByRole('button', { name: 'Salvar recursos' })
    expect(save).toBeDisabled()
    await userEvent.click(await within(panel).findByRole('checkbox', { name: 'Fluência leitora' }))
    await userEvent.click(within(panel).getByRole('checkbox', { name: 'Planos de aula' }))
    await userEvent.click(save)
    const put = api.calls.find((c) => c.method === 'PUT' && c.path === '/plans/pln_core')
    expect(put?.body).toMatchObject({ name: 'Escola Básica', pricing: 'por_aluno', price_per_student_cents: 1200, modules: ['avaliacoes', 'correcao', 'paineis', 'fluencia_leitora'], package: '' })
    expect(await screen.findByText(/Recursos do plano salvos/)).toBeInTheDocument()
  })

  it('painel do plano: sem permissão de edição, só leitura', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /plans': { items: [plan({ id: 'pln_core', name: 'Escola Básica' })] } })
    renderRoutes(routes, '/contratos/planos')
    await userEvent.click(await screen.findByText('Escola Básica'))
    const panel = screen.getByRole('dialog', { name: 'Escola Básica' })
    expect(await within(panel).findByRole('checkbox', { name: 'Planos de aula' })).toBeDisabled()
    expect(within(panel).queryByRole('button', { name: 'Salvar recursos' })).not.toBeInTheDocument()
  })

  it('plano sem nenhum recurso não salva', async () => {
    signIn('financeiro')
    const api = mockApi({ 'GET /auth/me': null, 'GET /plans': { items: [] } })
    renderRoutes(routes, '/contratos/planos')
    await userEvent.click(await screen.findByRole('button', { name: 'Novo plano' }))
    await userEvent.type(screen.getByLabelText(/^Nome/), 'Vazio')
    await userEvent.type(screen.getByLabelText(/Preço por aluno/), '5,00')
    expect(await screen.findByRole('checkbox', { name: 'Planos de aula' })).not.toBeChecked()
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar plano' }))
    expect(screen.getByText('Escolha ao menos um recurso.')).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
  })

  it('escola: resumo único (sem termos nem licenciamento paralelos), contrato e mensalidades', async () => {
    signIn('financeiro')
    mockApi(schoolMocks())
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByRole('heading', { name: /Escola Um/ })).toBeInTheDocument()
    expect(await screen.findByText('Condições do contrato')).toBeInTheDocument()
    expect(screen.getByText('Mensalidade')).toBeInTheDocument()
    expect(screen.getByText('Vigência até')).toBeInTheDocument()
    expect(screen.queryByText('Termos do contrato')).not.toBeInTheDocument()
    expect(screen.queryByText('Licenciamento')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar termos' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Encerrar contrato' })).toBeInTheDocument()
    const charges = within(screen.getAllByRole('table').find((t) => within(t).queryByText('Competência'))!)
    expect(charges.getByText('Em atraso')).toBeInTheDocument()
    expect(charges.getByText('Pendente')).toBeInTheDocument()
  })

  it('escola: Operacional não vê edição de termos, contrato nem pagamento', async () => {
    signIn('operacional')
    mockApi(schoolMocks())
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByText('Condições do contrato')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar contrato' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Encerrar contrato' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Registrar pagamento' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Estornar' })).not.toBeInTheDocument()
  })

  it('encerrar exige motivo e confirmação', async () => {
    signIn('financeiro')
    const api = mockApi(schoolMocks({ 'POST /schools/sch_1/contract/end': view({ current: null }) }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Encerrar contrato' }))
    const dialog = screen.getByRole('dialog', { name: 'Encerrar contrato' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText('Diga o motivo do encerramento.')).toBeInTheDocument()
    await userEvent.type(within(dialog).getByLabelText(/Motivo/), 'Escola fechou')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(api.calls.some((c) => c.path === '/schools/sch_1/contract/end')).toBe(false)
    await userEvent.click(within(dialog).getByRole('button', { name: 'Encerrar contrato' }))
    const call = api.calls.find((c) => c.path === '/schools/sch_1/contract/end')
    expect(call?.body).toEqual({ version: 1, ended_on: '2026-12-21', reason: 'Escola fechou' })
  })

  it('propostas: lista mostra o próximo passo e gera o contrato numa escola já cadastrada', async () => {
    signIn('financeiro')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /proposals': { proposals: [proposal(), proposal({ id: 'prp_7', number: 10, contract_id: 'ctr_1' }), proposal({ id: 'prp_8', number: 11, status: 'rascunho', customer: { ...proposal().customer, name: 'Lead Gama' } })] },
      'GET /proposals/prices': conditions(),
      'GET /proposals/prp_9': proposal(),
      'GET /contracts': { items: [row({ status: 'none', contract: null })] },
      'POST /proposals/prp_9/apply': view(),
      'GET /schools/sch_1/contract': view(),
      'GET /plans': { items: [plan()] },
    })
    renderRoutes(routes, '/contratos/propostas')
    expect(await screen.findByText('Nº 0012 · Colégio Beta')).toBeInTheDocument()
    const table = within(screen.getByRole('table'))
    expect(table.getByText('Aceita · falta contrato')).toBeInTheDocument()
    expect(table.getByText('Contrato gerado')).toBeInTheDocument()
    expect(table.getByText('Rascunho')).toBeInTheDocument()
    expect(await screen.findByText('Condições comerciais')).toBeInTheDocument()
    await userEvent.click(screen.getByText('Nº 0012 · Colégio Beta'))
    // Proposta fechada: resumo de leitura, sem formulário.
    expect(await screen.findByText(/Próximo passo: gerar o contrato/)).toBeInTheDocument()
    expect(screen.queryByRole('form', { name: 'Proposta' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Gerar contrato' }))
    const dialog = screen.getByRole('dialog', { name: /Gerar contrato/ })
    await userEvent.click(within(dialog).getByLabelText(/Já está cadastrada/))
    fireEvent.change(within(dialog).getByLabelText(/^Escola/), { target: { value: 'sch_1' } })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Gerar contrato' }))
    const call = api.calls.find((c) => c.path === '/proposals/prp_9/apply')
    expect(call?.body).toMatchObject({ version: 3, school_id: 'sch_1', billing_day: 10 })
    expect(call?.body).not.toHaveProperty('new_school')
    expect(await screen.findByText('Condições do contrato')).toBeInTheDocument()
  })

  it('gerar contrato de lead cadastra a escola com os dados da proposta', async () => {
    signIn('financeiro')
    const lead = proposal({ customer: { ...proposal().customer, legal_name: 'Beta Educação Ltda', contact_name: 'Rita', contact_email: 'rita@beta.edu.br', contact_phone: '81999990000' } })
    const api = mockApi({
      'GET /auth/me': null,
      'GET /proposals/prices': conditions(),
      'GET /proposals/prp_9': lead,
      'GET /contracts': { items: [] },
      'GET /plans': { items: [plan()] },
      'POST /proposals/prp_9/apply': view(),
      'GET /schools/sch_1/contract': view(),
    })
    renderRoutes(routes, '/contratos/propostas/prp_9')
    await userEvent.click(await screen.findByRole('button', { name: 'Gerar contrato' }))
    const dialog = screen.getByRole('dialog', { name: /Gerar contrato/ })
    expect(within(dialog).getByLabelText(/Nome da escola/)).toHaveValue('Colégio Beta')
    expect(within(dialog).getByLabelText(/Cidade/)).toHaveValue('Recife')
    // Falta o cadastro completo: não envia.
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cadastrar escola e gerar contrato' }))
    expect(within(dialog).getByText('Confira os campos destacados.')).toBeInTheDocument()
    expect(api.calls.some((c) => c.path === '/proposals/prp_9/apply')).toBe(false)
    await userEvent.type(within(dialog).getByLabelText(/CNPJ/), '11222333000181')
    await userEvent.type(within(dialog).getByLabelText(/CEP/), '50000000')
    await userEvent.type(within(dialog).getByLabelText(/Logradouro/), 'Rua A')
    await userEvent.type(within(dialog).getByLabelText(/Número/), '10')
    await userEvent.type(within(dialog).getByLabelText(/Bairro/), 'Centro')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cadastrar escola e gerar contrato' }))
    const call = api.calls.find((c) => c.path === '/proposals/prp_9/apply')
    expect(call?.body).toMatchObject({
      version: 3,
      new_school: { id: '', name: 'Colégio Beta', legal_name: 'Beta Educação Ltda', cnpj: '11222333000181', address: { city: 'Recife', uf: 'PE', cep: '50000000' }, contact: { email: 'rita@beta.edu.br' } },
    })
  })

  // --- Cobrança por aluno (DIDAX-COM-001) ---------------------------------

  const editorMocks = (over: Record<string, unknown> = {}) => ({
    'GET /auth/me': null,
    'GET /proposals/prices': conditions(),
    'GET /plans': { items: comPlans() },
    'GET /contracts': { items: [row()] },
    ...over,
  })

  const preview = () => within(screen.getByLabelText('Prévia dos valores'))

  it('condições comerciais: mostra implantação, à vista e piloto; editar envia o corpo com a versão lida', async () => {
    signIn('financeiro')
    const api = mockApi({ 'GET /auth/me': null, 'GET /proposals': { proposals: [] }, 'GET /proposals/prices': conditions(), 'PUT /proposals/prices': conditions({ setup_fee_cents: 120000, version: 5 }) })
    renderRoutes(routes, '/contratos/propostas')
    expect(await screen.findByText('Condições comerciais')).toBeInTheDocument()
    expect(screen.getByText('R$ 1.500,00')).toBeInTheDocument()
    expect(screen.getByText(/8% padrão · até 8% com justificativa e aprovação/)).toBeInTheDocument()
    expect(screen.getByText(/10% do recebido nos 12 primeiros meses/)).toBeInTheDocument()
    expect(screen.getByText('Implantação isenta e 3 primeiros meses com 50% de desconto')).toBeInTheDocument()
    expect(screen.getByText(/O preço por aluno e o mínimo mensal ficam em Planos/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Editar condições' }))
    const dialog = screen.getByRole('dialog', { name: 'Editar condições comerciais' })
    const setup = within(dialog).getByLabelText(/Implantação/)
    await userEvent.clear(setup)
    await userEvent.type(setup, '1.200,00')
    const pct = within(dialog).getByLabelText(/Piloto: desconto/)
    await userEvent.clear(pct)
    await userEvent.type(pct, '101')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Salvar condições' }))
    expect(within(dialog).getByText('De 0 a 100%.')).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'PUT')).toBe(false)
    await userEvent.clear(pct)
    await userEvent.type(pct, '50')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Salvar condições' }))
    const call = api.calls.find((c) => c.method === 'PUT' && c.path === '/proposals/prices')
    expect(call?.body).toEqual({
      version: 4, setup_fee_cents: 120000, upfront_discount_pct: 8, strategic_discount_pct: 8, pilot_months: 3, pilot_discount_pct: 50,
      commission_pct: 10, commission_months: 12,
    })
  })

  it('proposta por aluno: prévia com mínimo, à vista, piloto e implantação; envia os termos novos', async () => {
    signIn('financeiro')
    const api = mockApi(editorMocks({ 'POST /proposals': proposal({ id: 'prp_new', status: 'rascunho' }), 'GET /proposals/prp_new': proposal({ id: 'prp_new', status: 'rascunho' }) }))
    renderRoutes(routes, '/contratos/propostas/nova')
    await userEvent.type(await screen.findByLabelText(/Nome da escola/), 'Colégio Novo')
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Core' }))
    expect(screen.getByText('Libera: Planos de aula, Questões e avaliações, Correção de provas, Painéis e relatórios.')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText(/^Alunos/), '100')
    // 100 × 4,90 = 490,00, abaixo do mínimo do Core (990,00).
    expect(preview().getByText(/100 × R\$ 4,90 = R\$ 490,00/)).toBeInTheDocument()
    expect(preview().getByText('Mínimo do plano aplicado')).toBeInTheDocument()
    expect(preview().getByText('R$ 990,00')).toBeInTheDocument()
    expect(preview().getByText('R$ 1.500,00')).toBeInTheDocument()
    // 990 × 12 + 1.500 = 13.380,00
    expect(preview().getByText('R$ 13.380,00')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('checkbox', { name: /Pagamento anual à vista/ }))
    // ano 11.880,00 − 8% (950,40) = 10.929,60; + implantação = 12.429,60
    expect(preview().getByText('− R$ 950,40 por ano')).toBeInTheDocument()
    expect(preview().getByText('R$ 10.929,60')).toBeInTheDocument()
    expect(preview().getByText('R$ 12.429,60')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('checkbox', { name: /Escola-piloto/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Criar rascunho' }))
    expect(screen.getByText('Escola-piloto não combina com pagamento anual à vista.')).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)

    await userEvent.click(screen.getByRole('checkbox', { name: /Pagamento anual à vista/ }))
    // piloto: 3 × 50% de 990,00 = 1.485,00; implantação isenta; 11.880,00 − 1.485,00 = 10.395,00
    expect(preview().getByText('− R$ 1.485,00 (3 meses com 50%)')).toBeInTheDocument()
    expect(preview().getByText('Isenta (escola-piloto)')).toBeInTheDocument()
    expect(preview().getByText('R$ 10.395,00')).toBeInTheDocument()
    expect(screen.queryByText(/[Cc]r[ée]dito|professor\/mês|Custo de IA/)).not.toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Criar rascunho' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/proposals')
    expect(call?.body).toMatchObject({
      terms: {
        mode: 'por_aluno', package: '', plan_ids: ['pln_core'], no_setup_fee: false, students: 100, upfront: false, pilot: true, fixed_cents: 0, fixed_period: '', months: 12, notes: '',
        strategic_discount: false, discount_justification: '', sales_rep: '',
      },
    })
    expect(Object.keys((call?.body as { terms: object }).terms).sort()).toEqual(['discount_justification', 'fixed_cents', 'fixed_period', 'mode', 'months', 'no_setup_fee', 'notes', 'package', 'pilot', 'plan_ids', 'sales_rep', 'strategic_discount', 'students', 'upfront', 'valid_until'])
  })

  it('proposta: à vista exige meses múltiplos de 12', async () => {
    signIn('financeiro')
    const api = mockApi(editorMocks())
    renderRoutes(routes, '/contratos/propostas/nova')
    await userEvent.type(await screen.findByLabelText(/Nome da escola/), 'Colégio Novo')
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Core' }))
    await userEvent.type(screen.getByLabelText(/^Alunos/), '400')
    const months = screen.getByLabelText(/Duração/)
    await userEvent.clear(months)
    await userEvent.type(months, '18')
    await userEvent.click(screen.getByRole('checkbox', { name: /Pagamento anual à vista/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Criar rascunho' }))
    expect(screen.getByText(/À vista só com duração em anos completos/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
  })

  it('proposta com vários planos: um principal só, preços somam, implantação opcional', async () => {
    signIn('financeiro')
    const enem = plan({ id: 'pln_enem', name: 'Redação ENEM', kind: 'adicional', modules: ['redacao_enem'], package: '', pricing: 'fixo', fixed_cents: 50000, price_per_student_cents: 0, minimum_cents: 0 })
    const antigo = plan({ id: 'pln_old', name: 'Antigo', status: 'inactive' })
    const api = mockApi(editorMocks({ 'GET /plans': { items: [...comPlans(), enem, antigo] }, 'POST /proposals': proposal({ id: 'prp_new', status: 'rascunho' }), 'GET /proposals/prp_new': proposal({ id: 'prp_new', status: 'rascunho' }) }))
    renderRoutes(routes, '/contratos/propostas/nova')
    await userEvent.type(await screen.findByLabelText(/Nome da escola/), 'Colégio Multi')
    expect(screen.queryByRole('checkbox', { name: 'Antigo' })).not.toBeInTheDocument()
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Core' }))
    // Com um principal escolhido, o outro principal fica desabilitado.
    expect(screen.getByRole('checkbox', { name: 'Gestão' })).toBeDisabled()
    expect(screen.getByText('Já há um plano principal: Core.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Redação ENEM' }))
    await userEvent.type(screen.getByLabelText(/^Alunos/), '100')
    // 100 × 4,90 = 490 < mínimo 990 → 990 + 500 fixo = 1.490 por mês.
    expect(preview().getByText('+ R$ 500,00/mês')).toBeInTheDocument()
    expect(preview().getByText('R$ 1.490,00')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('checkbox', { name: /Cobrar implantação/ }))
    expect(preview().getByText('Não cobrada')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Criar rascunho' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/proposals')
    expect(call?.body).toMatchObject({ terms: { plan_ids: ['pln_core', 'pln_enem'], no_setup_fee: true } })
  })

  it('proposta salva sem preço por aluno: "Marcar como enviada" fica desabilitado', async () => {
    signIn('financeiro')
    const draft = proposal({ status: 'rascunho', terms: { ...proposal().terms, package: 'gestao', student_price_cents: 0, minimum_cents: 0, plan_id: '' } })
    mockApi(editorMocks({ 'GET /proposals/prp_9': draft, 'GET /plans': { items: [comPlans()[0]] } }))
    renderRoutes(routes, '/contratos/propostas/prp_9')
    expect(await screen.findByRole('button', { name: 'Marcar como enviada' })).toBeDisabled()
    expect(await screen.findByText(/Proposta antiga no nível Gestão: escolha os planos para atualizar/)).toBeInTheDocument()
  })

  it('proposta enviada mostra os valores gravados, sem margem nem IA', async () => {
    signIn('operacional')
    mockApi(editorMocks({ 'GET /proposals/prp_9': proposal({ status: 'enviada' }) }))
    renderRoutes(routes, '/contratos/propostas/prp_9')
    expect(await screen.findByText(/só leitura/)).toBeInTheDocument()
    expect(preview().getByText(/400 × R\$ 4,90 = R\$ 1\.960,00/)).toBeInTheDocument()
    expect(preview().getByText('R$ 25.020,00')).toBeInTheDocument()
    expect(screen.queryByText(/margem|Custo de IA|[Cc]r[ée]dito/)).not.toBeInTheDocument()
  })

  it('contrato por aluno: alunos contratados × ativos, preço, mínimo, condições e divergências novas', async () => {
    signIn('financeiro')
    const c = contract({
      mode: 'por_aluno', students: 400, student_price_cents: 490, minimum_cents: 99000, monthly_cents: 196000, setup_fee_cents: 0,
      pilot_months: 3, pilot_discount_pct: 50,
    })
    mockApi(schoolMocks({
      'GET /schools/sch_1/contract': view({
        current: c, versions: [c], active_students: 420,
        divergences: [{ field: 'alunos', contract: '400', school: '420' }, { field: 'limite_professores', contract: 'ilimitado', school: '20' }],
      }),
    }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByText('420 ativos hoje: acima do contratado')).toBeInTheDocument()
    expect(screen.getByText('R$ 4,90/mês · mínimo R$ 990,00/mês')).toBeInTheDocument()
    expect(screen.getByText('Isenta (escola-piloto)')).toBeInTheDocument()
    expect(screen.getByText('3 primeiros meses com 50% de desconto')).toBeInTheDocument()
    expect(screen.getByText(/Alunos ativos acima dos contratados: contrato 400, escola 420/)).toBeInTheDocument()
    expect(screen.getByText(/Limite de professores/)).toBeInTheDocument()
    // "Franquia de IA" (COM-003 §6) é a única franquia: sem créditos nem franquia por aluno.
    expect(screen.queryByText(/[Cc]r[ée]dito|[Ff]ranquia (de cr[ée]ditos|por aluno|de corre)|IA reservada|Vagas de professor/)).not.toBeInTheDocument()
  })

  it('editar contrato por aluno envia "students" e nenhum campo do modelo antigo', async () => {
    signIn('financeiro')
    const c = contract({ mode: 'por_aluno', students: 400, student_price_cents: 490, minimum_cents: 99000, monthly_cents: 196000 })
    const api = mockApi(schoolMocks({
      'GET /schools/sch_1/contract': view({ current: c, versions: [c] }),
      'PUT /schools/sch_1/contract': (url: URL) => (url.searchParams.get('preview') ? { update: ['2027-01'], kept: [], added: [], cancel: [], blocked: [] } : view({ current: c })),
    }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Editar contrato' }))
    const dialog = screen.getByRole('dialog', { name: 'Editar contrato' })
    fireEvent.change(within(dialog).getByLabelText(/Vale a partir de/), { target: { value: '2027-01' } })
    const students = within(dialog).getByLabelText(/^Alunos/)
    await userEvent.clear(students)
    await userEvent.type(students, '450')
    expect(within(dialog).getByText(/nunca abaixo do mínimo do plano/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Ver prévia' }))
    await userEvent.click(await within(dialog).findByRole('button', { name: 'Salvar nova versão' }))
    const call = api.calls.find((x) => x.method === 'PUT' && !x.url.searchParams.get('preview'))
    expect(call?.body).toEqual({ version: 1, effective_from: '2027-01', students: 450 })
  })

  it('cadastrar contrato por aluno exige alunos e envia termos sem professores', async () => {
    signIn('financeiro')
    const api = mockApi(schoolMocks({ 'GET /schools/sch_1/contract': view({ current: null, versions: [] }), 'POST /schools/sch_1/contract': view() }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Cadastrar contrato' }))
    const dialog = screen.getByRole('dialog', { name: 'Cadastrar contrato' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText('Use de 1 a 1.000.000 alunos.')).toBeInTheDocument()
    expect(within(dialog).getByText('Escolha ao menos um plano.')).toBeInTheDocument()
    await userEvent.click(await within(dialog).findByRole('checkbox', { name: 'Core Escola' }))
    await userEvent.type(within(dialog).getByLabelText(/^Alunos/), '250')
    await userEvent.click(within(dialog).getByRole('checkbox', { name: /Pagamento anual à vista/ }))
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText(/Core Escola, 250 alunos, professores ilimitados/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cadastrar contrato' }))
    const call = api.calls.find((x) => x.method === 'POST' && x.path === '/schools/sch_1/contract')
    expect(call?.body).toEqual({
      terms: { mode: 'por_aluno', package: '', plan_ids: ['pln_1'], no_setup_fee: false, students: 250, upfront: true, pilot: false, fixed_cents: 0, fixed_period: '', months: 12, notes: '', sales_rep: '' },
      starts_on: '2026-12-21',
      billing_day: 10,
    })
  })

  // --- Pacotes do Letramento -------------------------------------------------

  const offer = (over: Record<string, unknown> = {}) => ({
    id: 'off_1', name: '1.000 correções', corrections: 1000, validity_months: 12, price_cents: 0, active: true,
    created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-01T00:00:00Z', ...over,
  })
  const packCost = {
    from: '2026-09-22', to: '2026-12-21', corrections: 2000, cost_micro_usd: 40_000_000, cost_cents: 22_000, per_correction_cents: 11,
    themes_cost_micro_usd: 10_000_000, brl_per_usd_cents: 550,
  }

  it('pacotes do Letramento: custo medido por correção, custo estimado por oferta e preço "a definir"', async () => {
    signIn('operacional')
    mockApi({
      'GET /auth/me': null,
      'GET /literacy/pack-offers': { offers: [offer(), offer({ id: 'off_2', name: '5.000 correções', corrections: 5000, price_cents: 250000 }), offer({ id: 'off_3', name: 'Antigo', active: false })] },
      'GET /literacy/pack-cost': packCost,
    })
    renderRoutes(routes, '/contratos/letramento')
    expect(await screen.findByText('Custo medido por correção')).toBeInTheDocument()
    expect(await screen.findByText('R$ 0,11')).toBeInTheDocument()
    // temas: 10 US$ × 5,50 = R$ 55,00 (25% do custo)
    expect(screen.getByText('R$ 55,00 (25% do custo)')).toBeInTheDocument()
    expect(screen.getByText('2.000')).toBeInTheDocument()
    expect(screen.getByText('Custo estimado de um pacote de 1.000 correções')).toBeInTheDocument()
    expect(screen.getByText('R$ 110,00')).toBeInTheDocument()
    expect(screen.getByText('R$ 550,00')).toBeInTheDocument()
    expect(screen.getByText(/IA em 22% do preço/)).toBeInTheDocument()
    expect(screen.queryByText(/pacote de 1\.000 correções.*Antigo/)).not.toBeInTheDocument()
    const table = within(screen.getByRole('table'))
    expect(table.getAllByText('A definir')).toHaveLength(2)
    expect(table.getByText('R$ 2.500,00')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Novo pacote' })).not.toBeInTheDocument()
  })

  it('pacotes do Letramento: criar oferta com preço vazio envia 0 (a definir)', async () => {
    signIn('financeiro')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /literacy/pack-offers': { offers: [] },
      'GET /literacy/pack-cost': { ...packCost, corrections: 0, per_correction_cents: 0 },
      'POST /literacy/pack-offers': offer({ id: 'off_9', name: '500 correções', corrections: 500, validity_months: 6 }),
    })
    renderRoutes(routes, '/contratos/letramento')
    expect(await screen.findByText(/ainda não há custo medido/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Novo pacote' }))
    const dialog = screen.getByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/^Nome/), '500 correções')
    const corr = within(dialog).getByLabelText(/^Correções/)
    await userEvent.clear(corr)
    await userEvent.type(corr, '500')
    const val = within(dialog).getByLabelText(/^Validade/)
    await userEvent.clear(val)
    await userEvent.type(val, '40')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cadastrar pacote' }))
    expect(within(dialog).getByText('De 1 a 36 meses.')).toBeInTheDocument()
    await userEvent.clear(val)
    await userEvent.type(val, '6')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cadastrar pacote' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/literacy/pack-offers')
    expect(call?.body).toEqual({ name: '500 correções', corrections: 500, validity_months: 6, price_cents: 0, scope: ['producao_textual', 'redacao_enem'], active: true })
    expect(await within(screen.getByRole('table')).findByText('500 correções')).toBeInTheDocument()
  })

  it('contrato mostra a reserva de IA na Anthropic (interna) e a conta', async () => {
    signIn('financeiro')
    const c = contract({ mode: 'por_aluno', students: 600, student_price_cents: 490, minimum_cents: 99000, monthly_cents: 294000 })
    mockApi(schoolMocks({
      'GET /schools/sch_1/contract': view({
        current: c, versions: [c],
        ai_reserve: { students: 600, teachers_estimated: 30, correction_cents: 15_000, planning_cents: 6_450, monthly_cents: 21_450, monthly_micro_usd: 35_750_000, term_micro_usd: 429_000_000, brl_per_usd_cents: 600 },
      }),
    }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByText('Reserva de IA (Anthropic)')).toBeInTheDocument()
    expect(screen.getByText(/US\$\s?35,75\/mês \(R\$\s?214,50\) · US\$\s?429,00 na vigência/)).toBeInTheDocument()
    expect(screen.getByText(/600 alunos × R\$\s?0,25 de correção \+ 30 professores estimados × R\$\s?2,15/)).toBeInTheDocument()
  })

  it('franquia de IA: mostra o mês em reais e libera extra', async () => {
    signIn('financeiro')
    const budget = {
      configured: true, month: '2026-12', monthly_cents: 15_000, extra_cents: 0, limit_cents: 15_000, spent_cents: 12_600, percent: 84,
      level: 'warn', resets_on: '2027-01-01', projected_end_on: '2026-12-26', suggested_cents: 8_000, brl_per_usd_cents: 600,
    }
    const api = mockApi(schoolMocks({
      'GET /schools/sch_1/ai-budget': budget,
      'POST /schools/sch_1/ai-budget/extra': { ...budget, extra_cents: 5_000, limit_cents: 20_000, percent: 63, level: 'ok', projected_end_on: '' },
    }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByText('Franquia de IA')).toBeInTheDocument()
    expect(screen.getByText('Acabando')).toBeInTheDocument()
    expect(screen.getByText(/No ritmo do mês, acaba em 26\/12\/2026/)).toBeInTheDocument()
    expect(screen.getByText(/R\$\s?126,00 de R\$\s?150,00/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Liberar mais neste mês' }))
    const dialog = await screen.findByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/Valor extra/), '50,00')
    await userEvent.type(within(dialog).getByLabelText(/Motivo/), 'semana de provas')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Liberar' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/schools/sch_1/ai-budget/extra')
    expect(call?.body).toEqual({ cents: 5_000, note: 'semana de provas' })
    expect(await screen.findByText('Dentro da franquia')).toBeInTheDocument()
  })

  it('plano só de Letramento: sem reserva nem franquia, sem alerta (DIDAX-COM-004)', async () => {
    signIn('financeiro')
    const c = contract({ mode: 'valor_fechado', plan_name: 'Só Redação ENEM', modules: ['redacao_enem'], level_label: 'Só Redação ENEM' })
    mockApi(schoolMocks({
      'GET /schools/sch_1/contract': view({ current: c, versions: [c], ai_reserve: { students: 0, teachers_estimated: 0, correction_cents: 0, planning_cents: 0, monthly_cents: 0, monthly_micro_usd: 0, term_micro_usd: 0, brl_per_usd_cents: 640 } }),
      'GET /schools/sch_1/ai-budget': { configured: false, month: '2026-12', monthly_cents: 0, extra_cents: 0, limit_cents: 0, spent_cents: 0, percent: 0, level: 'ok', resets_on: '2027-01-01', suggested_cents: 0, brl_per_usd_cents: 640 },
    }))
    renderRoutes(routes, '/contratos/escola/sch_1')
    expect(await screen.findByText(/Sem reserva nem franquia/)).toBeInTheDocument()
    expect(await screen.findByText(/Não se aplica: o plano não tem planos, avaliações/)).toBeInTheDocument()
    expect(screen.queryByText(/Escola sem franquia/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Definir franquia' })).not.toBeInTheDocument()
    expect(screen.getByText(/As correções do Letramento são pagas em pacotes/)).toBeInTheDocument()
  })
})