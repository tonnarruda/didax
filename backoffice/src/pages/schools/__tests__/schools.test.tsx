import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { School } from '@/api/schools'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { schoolsRoutes } from '../routes'

const school = (over: Partial<School> = {}): School => ({
  id: 'sch_um', name: 'Escola Um', legal_name: 'Escola Um Ltda', cnpj: '11222333000181',
  address: { cep: '01001000', street: 'Praça da Sé', number: '1', complement: '', district: 'Sé', city: 'São Paulo', uf: 'SP' },
  contact: { name: 'Ana Diretora', email: 'ana@escola.com', phone: '11999998888' },
  status: 'active', created_at: '2026-01-01T00:00:00Z', users: 30, pending: 2, active: 27, disabled: 1, students: 400, classes: 12,
  modules: ['planejamento', 'avaliacoes', 'correcao', 'paineis', 'diagnostico', 'intervencoes', 'materiais', 'quiz_ao_vivo', 'familia_boletim'], teachers_active: 18, teachers_pending: 2, teacher_limit: 25, onboarding: 'em_uso', stalled_days: 0,
  finance: 'em_dia', contract: null, organization_id: 'org_1', organization_name: 'Rede Alfa', ...over,
})

const routes = [{ path: '/', children: schoolsRoutes }]

describe('Escolas e unidades (RF-003)', () => {
  it('lista com organização, professores/limite e filtra por situação', async () => {
    signIn('operacional')
    mockApi({
      'GET /auth/me': null,
      'GET /schools': { items: [school(), school({ id: 'sch_dois', name: 'Escola Dois', status: 'suspended', organization_id: 'org_2', organization_name: 'Rede Beta', teacher_limit: 0 })] },
    })
    renderRoutes(routes, '/escolas')
    expect(await screen.findByText('Escola Um')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Rede Alfa' })).toHaveAttribute('href', '/organizacoes/org_1')
    expect(screen.getByText('18 / 25')).toBeInTheDocument()
    expect(screen.getByText('18 / sem limite')).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Situação' }), { target: { value: 'suspended' } })
    expect(screen.queryByText('Escola Um')).not.toBeInTheDocument()
    expect(screen.getByText('Escola Dois')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Nova escola' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Exportar CSV' })).toBeEnabled()
  })

  it('mostra o link de acesso da escola, quando a API informa', async () => {
    signIn('operacional')
    mockApi({
      'GET /auth/me': null,
      'GET /schools': { items: [school({ url: 'https://escola-demo-didax.app-edu.workers.dev' }), school({ id: 'sch_dois', name: 'Escola Dois' })] },
    })
    renderRoutes(routes, '/escolas')
    const link = await screen.findByRole('link', { name: 'escola-demo-didax.app-edu.workers.dev' })
    expect(link).toHaveAttribute('href', 'https://escola-demo-didax.app-edu.workers.dev')
    expect(screen.getAllByRole('link', { name: /workers\.dev/ })).toHaveLength(1)
  })

  it('aguenta 200+ escolas e nome longo (paginação da tabela)', async () => {
    signIn('operacional')
    const many = Array.from({ length: 230 }, (_, i) => school({ id: `sch_${i}`, name: `${i === 0 ? 'Colégio Estadual de Ensino Fundamental e Médio Professora Maria Aparecida dos Santos Oliveira' : 'Escola'} ${i}` }))
    mockApi({ 'GET /auth/me': null, 'GET /schools': { items: many } })
    renderRoutes(routes, '/escolas')
    expect(await screen.findByText(/Professora Maria Aparecida/)).toBeInTheDocument()
    expect(screen.getByText('1–25 de 230')).toBeInTheDocument()
  })

  it('Financeiro só consulta: sem "Nova escola", sem editar nem suspender', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /schools': { items: [school()] }, 'GET /schools/sch_um': school() })
    renderRoutes(routes, '/escolas')
    await screen.findByText('Escola Um')
    expect(screen.queryByRole('button', { name: 'Nova escola' })).not.toBeInTheDocument()
    renderRoutes(routes, '/escolas/sch_um')
    expect(await screen.findByText('Escola Um Ltda')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Editar cadastro' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Suspender escola' })).not.toBeInTheDocument()
  })

  it('nova escola: erro por campo vindo do servidor', async () => {
    signIn('operacional')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /schools': { items: [] },
      'GET /organizations': { items: [{ id: 'org_1', name: 'Rede Alfa', status: 'active' }] },
      'POST /schools': () => new HttpError(409, 'CNPJ já cadastrado', 'conflict'),
    })
    renderRoutes(routes, '/escolas')
    await userEvent.click(await screen.findByRole('button', { name: 'Nova escola' }))
    const form = screen.getByRole('form', { name: 'Nova escola' })
    await userEvent.type(within(form).getByLabelText(/Nome da escola/), 'Colégio São José')
    expect(within(form).getByLabelText(/ID da escola/)).toHaveValue('sch_colegio-sao-jose')
    await userEvent.type(within(form).getByLabelText(/Razão social/), 'Colégio São José Ltda')
    await userEvent.type(within(form).getByLabelText(/CNPJ/), '11222333000181')
    await userEvent.type(within(form).getByLabelText(/CEP/), '01001000')
    await userEvent.type(within(form).getByLabelText(/Logradouro/), 'Rua A')
    await userEvent.type(within(form).getByLabelText(/^Número/), '10')
    await userEvent.type(within(form).getByLabelText(/Bairro/), 'Centro')
    await userEvent.type(within(form).getByLabelText(/Cidade/), 'São Paulo')
    fireEvent.change(within(form).getByLabelText(/^UF/), { target: { value: 'SP' } })
    await userEvent.type(within(form).getByLabelText(/Nome do responsável/), 'José')
    await userEvent.type(within(form).getByLabelText(/E-mail do responsável/), 'jose@escola.com')
    await userEvent.type(within(form).getByLabelText(/Telefone do responsável/), '11999998888')
    fireEvent.change(within(form).getByLabelText('Organização'), { target: { value: 'org_1' } })
    // A escola nasce sem recurso marcado: quem cadastra escolhe (DIDAX-COM-004).
    await userEvent.click(await within(form).findByRole('checkbox', { name: 'Redação ENEM' }))
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar escola' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/schools')
    expect(call?.body).toMatchObject({
      id: 'sch_colegio-sao-jose', cnpj: '11222333000181', organization_id: 'org_1', modules: ['redacao_enem'],
      address: { cep: '01001000', uf: 'SP' }, contact: { phone: '11999998888' },
    })
    expect(await screen.findByText(/CNPJ já cadastrado/)).toBeInTheDocument()
  })

  it('transferência exige organização e motivo e envia os dois', async () => {
    signIn('operacional')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /schools/sch_um': school(),
      'GET /schools/sch_um/organizations': { items: [{ organization_id: 'org_1', organization_name: 'Rede Alfa', started_at: '2026-01-01T00:00:00Z', by: 'ops@didax.com.br' }] },
      'GET /organizations': { items: [{ id: 'org_1', name: 'Rede Alfa', status: 'active' }, { id: 'org_2', name: 'Rede Beta', status: 'active' }] },
      'POST /schools/sch_um/transfer': { items: [] },
    })
    renderRoutes(routes, '/escolas/sch_um?aba=organizacao')
    await userEvent.click(await screen.findByRole('button', { name: 'Transferir' }))
    const dialog = screen.getByRole('dialog', { name: 'Transferir escola' })
    const confirm = within(dialog).getByRole('button', { name: 'Transferir' })
    expect(confirm).toBeDisabled()
    fireEvent.change(await within(dialog).findByLabelText(/Nova organização/), { target: { value: 'org_2' } })
    expect(confirm).toBeDisabled()
    await userEvent.type(within(dialog).getByLabelText(/Motivo/), 'fusão das redes')
    await userEvent.click(confirm)
    const call = api.calls.find((c) => c.path === '/schools/sch_um/transfer')
    expect(call?.body).toEqual({ organization_id: 'org_2', reason: 'fusão das redes' })
  })

  it('usuários: adicionar pessoa mostra o link de convite; financeiro não vê ações', async () => {
    signIn('operacional')
    const user = { id: 'usr_1', name: 'Bia Coord', role: 'coordenador', login: 'bia', email: 'bia@escola.com', status: 'active', classes: [], created_at: '2026-02-01T00:00:00Z' }
    const api = mockApi({
      'GET /auth/me': null,
      'GET /schools/sch_um': school(),
      'GET /schools/sch_um/users': { items: [user] },
      'POST /schools/sch_um/users': { login: 'carla.dir', name: 'Carla', link: 'https://app.didax.com.br/convite#token=abc', expires_at: '2026-12-28T00:00:00Z' },
    })
    renderRoutes(routes, '/escolas/sch_um?aba=usuarios')
    expect(await screen.findByText('Bia Coord')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Desativar Bia Coord' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Adicionar pessoa' }))
    const form = screen.getByRole('form', { name: 'Adicionar pessoa' })
    await userEvent.type(within(form).getByLabelText(/^Nome/), 'Carla')
    await userEvent.type(within(form).getByLabelText(/E-mail/), 'carla@escola.com')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar e gerar convite' }))
    expect(api.calls.find((c) => c.method === 'POST' && c.path === '/schools/sch_um/users')?.body).toEqual({ role: 'diretor', name: 'Carla', email: 'carla@escola.com' })
    expect(await screen.findByDisplayValue('https://app.didax.com.br/convite#token=abc')).toBeInTheDocument()
  })

  it('usuários: perfil só leitura não vê adicionar nem desativar', async () => {
    signIn('financeiro')
    mockApi({
      'GET /auth/me': null,
      'GET /schools/sch_um': school(),
      'GET /schools/sch_um/users': { items: [{ id: 'usr_1', name: 'Bia Coord', role: 'coordenador', login: 'bia', status: 'active', classes: [], created_at: '2026-02-01T00:00:00Z' }] },
    })
    renderRoutes(routes, '/escolas/sch_um?aba=usuarios')
    expect(await screen.findByText('Bia Coord')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Adicionar pessoa' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Desativar/ })).not.toBeInTheDocument()
  })

  const pack = (over: Record<string, unknown> = {}) => ({
    id: 'pk_1', offer_id: 'off_1', name: '1.000 correções', corrections: 1000, used: 950, remaining: 50, price_cents: 0,
    starts_at: '2026-01-10T00:00:00Z', expires_at: '2027-01-10T00:00:00Z', expired: false, note: 'pedido 42', created_by: 'ops@didax.com.br', ...over,
  })
  const packsView = (over: Record<string, unknown> = {}) => ({
    remaining: 50, next_expiry: '2027-01-10T00:00:00Z', next_expiry_remaining: 50, used_this_month: 120,
    packs: [pack(), pack({ id: 'pk_0', name: 'Piloto', corrections: 200, used: 120, remaining: 80, expired: true, starts_at: '2025-01-10T00:00:00Z', expires_at: '2026-01-10T00:00:00Z', note: '' })],
    ...over,
  })
  const offers = {
    offers: [
      { id: 'off_1', name: '1.000 correções', corrections: 1000, validity_months: 12, price_cents: 0, active: true, created_at: '', updated_at: '' },
      { id: 'off_2', name: '5.000 correções', corrections: 5000, validity_months: 12, price_cents: 250000, active: true, created_at: '', updated_at: '' },
      { id: 'off_3', name: 'Antigo', corrections: 300, validity_months: 6, price_cents: 0, active: false, created_at: '', updated_at: '' },
    ],
  }

  it('Letramento: saldo, pacotes e aviso de saldo baixo; sem a aba antiga', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /schools/sch_um': school({ modules: ['planejamento', 'avaliacoes', 'correcao', 'paineis', 'producao_textual', 'redacao_enem', 'fluencia_leitora'] }), 'GET /schools/sch_um/literacy-packs': packsView() })
    renderRoutes(routes, '/escolas/sch_um?aba=letramento')
    expect(await screen.findByText('Correções disponíveis')).toBeInTheDocument()
    expect(screen.getByText('120')).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('Restam 50 correções')
    expect(screen.getByText('50 correções vencem nessa data')).toBeInTheDocument()
    const table = within(screen.getByRole('table'))
    expect(table.getByText('pedido 42')).toBeInTheDocument()
    expect(table.getByText('Vencido')).toBeInTheDocument()
    expect(table.getAllByText('a definir')).toHaveLength(2)
    expect(screen.queryByRole('button', { name: 'Lançar pacote' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Cr[ée]ditos/ })).not.toBeInTheDocument()
    expect(screen.queryByText(/[Cc]r[ée]dito|[Ff]ranquia/)).not.toBeInTheDocument()
  })

  it('Letramento: sem saldo avisa que a correção fica na fila', async () => {
    signIn('operacional')
    mockApi({
      'GET /auth/me': null, 'GET /schools/sch_um': school({ modules: ['producao_textual', 'redacao_enem', 'fluencia_leitora'] }),
      'GET /schools/sch_um/literacy-packs': packsView({ remaining: 0, next_expiry: null, next_expiry_remaining: 0, packs: [] }),
    })
    renderRoutes(routes, '/escolas/sch_um?aba=letramento')
    expect(await screen.findByRole('alert')).toHaveTextContent(/ficam na fila/)
    expect(screen.getByText('Nenhum pacote lançado')).toBeInTheDocument()
  })

  it('Letramento: lançar pacote escolhe oferta ativa, confirma e envia oferta e observação', async () => {
    signIn('financeiro')
    const api = mockApi({
      'GET /auth/me': null, 'GET /schools/sch_um': school({ modules: ['producao_textual', 'redacao_enem', 'fluencia_leitora'] }),
      'GET /schools/sch_um/literacy-packs': packsView(),
      'GET /literacy/pack-offers': offers,
      'POST /schools/sch_um/literacy-packs': pack({ id: 'pk_2', used: 0, remaining: 5000 }),
    })
    renderRoutes(routes, '/escolas/sch_um?aba=letramento')
    await userEvent.click(await screen.findByRole('button', { name: 'Lançar pacote' }))
    const dialog = screen.getByRole('dialog', { name: 'Lançar pacote de correções' })
    const select = await within(dialog).findByLabelText(/^Pacote/)
    expect(within(select).queryByText(/Antigo/)).not.toBeInTheDocument()
    expect(within(select).getByText(/1\.000 correções · 12 meses · preço a definir/)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText('Escolha o pacote.')).toBeInTheDocument()
    fireEvent.change(select, { target: { value: 'off_2' } })
    await userEvent.type(within(dialog).getByLabelText(/Observação/), 'pedido 77')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revisar' }))
    expect(within(dialog).getByText(/5\.000 correções válidas por 12 meses/)).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)
    await userEvent.click(within(dialog).getByRole('button', { name: 'Lançar' }))
    const call = api.calls.find((c) => c.method === 'POST' && c.path === '/schools/sch_um/literacy-packs')
    expect(call?.body).toEqual({ offer_id: 'off_2', note: 'pedido 77' })
  })

  it('escola inexistente: erro com "Tentar de novo"', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /schools/sch_x': new HttpError(404, 'escola não encontrada') })
    renderRoutes(routes, '/escolas/sch_x')
    expect(await screen.findByText('escola não encontrada')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })
})
