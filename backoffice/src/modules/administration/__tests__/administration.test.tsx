import { ACTION_LABELS } from '../types'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { PERMISSION_LABELS, ROLE_MATRIX } from '@/permissions/permissions'
import { HttpError, mockApi, operatorFor, renderRoutes, signIn } from '@/test/utils'
import type { Permission, Role } from '@/types/auth'
import { administrationRoutes } from '../routes'
import type { AdminOperator, AuditEntry } from '../types'

const ME: AdminOperator = {
  id: 'opr_1',
  email: 'ops@didax.com.br',
  name: 'Ops',
  role: 'super_admin',
  status: 'active',
  created_at: '2026-01-01T10:00:00Z',
  last_login_at: '2026-12-17T10:00:00Z',
}
const OTHER: AdminOperator = { ...ME, id: 'opr_2', email: 'ana@didax.com.br', name: 'Ana', last_login_at: null }

function render(path: string) {
  return renderRoutes([{ path: '/', children: administrationRoutes }], path)
}

describe('administradores', () => {
  it('cadastra com perfil e mostra a senha temporária uma única vez', async () => {
    signIn()
    const api = mockApi({
      'GET /auth/me': operatorFor(),
      'GET /operators': { items: [ME] },
      'POST /operators': {
        operator: { ...OTHER, id: 'opr_9', email: 'fin@didax.com.br', name: 'Fin', role: 'financeiro' },
        temporary_password: 'Tmp-Senha-123',
      },
    })
    render('/admin/administradores')
    await screen.findByText('ops@didax.com.br')
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar administrador' }))

    // Sem dados: valida no cliente e não chama a API.
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    expect(screen.getByText('Informe o e-mail.')).toBeInTheDocument()
    expect(screen.getByText('Escolha o perfil.')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText(/E-mail/), 'fin-invalido')
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    expect(screen.getByText('E-mail inválido.')).toBeInTheDocument()
    expect(api.calls.some((c) => c.method === 'POST')).toBe(false)

    await userEvent.clear(screen.getByLabelText(/E-mail/))
    await userEvent.type(screen.getByLabelText(/E-mail/), 'Fin@Didax.com.br')
    await userEvent.type(screen.getByLabelText(/Nome/), 'Fin')
    await userEvent.selectOptions(screen.getByLabelText(/Perfil/), 'financeiro')
    await userEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))

    const post = await waitFor(() => {
      const c = api.calls.find((x) => x.method === 'POST' && x.path === '/operators')
      expect(c).toBeDefined()
      return c!
    })
    expect(post.body).toEqual({ email: 'fin@didax.com.br', name: 'Fin', role: 'financeiro' })

    expect(await screen.findByTestId('temporary-password')).toHaveTextContent('Tmp-Senha-123')
    expect(screen.getByText(/uma única vez/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Já copiei, fechar' }))
    expect(screen.queryByText('Tmp-Senha-123')).not.toBeInTheDocument()
    expect(screen.queryByTestId('temporary-password')).not.toBeInTheDocument()
  })

  it('não deixa desativar a própria conta', async () => {
    signIn()
    mockApi({ 'GET /auth/me': operatorFor(), 'GET /operators': { items: [ME, OTHER] } })
    render('/admin/administradores')
    expect(await screen.findByRole('button', { name: 'Desativar Ops' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Desativar Ana' })).toBeEnabled()
  })

  it('409 do último Super Admin mostra a mensagem do backend', async () => {
    signIn()
    const api = mockApi({
      'GET /auth/me': operatorFor(),
      'GET /operators': { items: [ME, OTHER] },
      'POST /operators/opr_2/disable': new HttpError(409, 'é preciso manter ao menos um Super Admin ativo', 'conflict'),
    })
    render('/admin/administradores')
    await userEvent.click(await screen.findByRole('button', { name: 'Desativar Ana' }))
    const dialog = screen.getByText('Desativar administrador').closest('dialog') as HTMLElement
    await userEvent.click(within(dialog).getByRole('button', { name: 'Desativar' }))
    expect(await screen.findByText('é preciso manter ao menos um Super Admin ativo')).toBeInTheDocument()
    expect(api.calls.some((c) => c.path === '/operators/opr_2/disable')).toBe(true)
  })

  it('troca o perfil com PATCH', async () => {
    signIn()
    const api = mockApi({
      'GET /auth/me': operatorFor(),
      'GET /operators': { items: [ME, OTHER] },
      'PATCH /operators/opr_2/role': { ...OTHER, role: 'operacional' },
    })
    render('/admin/administradores')
    await userEvent.click(await screen.findByRole('button', { name: 'Trocar perfil de Ana' }))
    const dialog = screen.getByText('Trocar perfil', { selector: 'h2' }).closest('dialog') as HTMLElement
    await userEvent.selectOptions(within(dialog).getByLabelText('Novo perfil'), 'operacional')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Salvar perfil' }))
    await waitFor(() => expect(api.calls.find((c) => c.method === 'PATCH')?.body).toEqual({ role: 'operacional' }))
  })

  it('link de atividades leva à auditoria filtrada pelo administrador', async () => {
    signIn()
    mockApi({ 'GET /auth/me': operatorFor(), 'GET /operators': { items: [ME, OTHER] } })
    render('/admin/administradores')
    const links = await screen.findAllByRole('link', { name: 'Atividades' })
    expect(links[1]).toHaveAttribute('href', '/admin/auditoria?operator_id=opr_2')
  })

  it('perfil sem administracao não vê a tela', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': operatorFor('operacional') })
    render('/admin/administradores')
    expect(await screen.findByText('Acesso negado')).toBeInTheDocument()
  })
})

describe('auditoria', () => {
  const ENTRIES: AuditEntry[] = [
    { at: '2026-12-17T10:00:00Z', operator_email: 'ana@didax.com.br', action: 'escola.editar', school_id: 'sch_a', target: 'sch_a', detail: 'nome: A → B', origin: '10.0.0.1', result: 'sucesso' },
    { at: '2026-12-17T11:00:00Z', operator_email: 'fin@didax.com.br', action: 'acesso.negado', target: 'GET /v1/backoffice/operators', detail: 'perfil=financeiro', result: 'negado' },
  ]

  it('filtra no servidor pelo administrador da URL, filtra resultado e destaca negado', async () => {
    signIn()
    const api = mockApi({ 'GET /auth/me': operatorFor(), 'GET /operators': { items: [ME, OTHER] }, 'GET /audit': { items: ENTRIES } })
    render('/admin/auditoria?operator_id=opr_2')
    await screen.findByText('nome: A → B')
    const req = api.calls.find((c) => c.path === '/audit')!
    expect(req.url.searchParams.get('operator_id')).toBe('opr_2')

    const denied = screen.getByText('Negado', { selector: 'strong' }).closest('.badge')
    expect(denied).toHaveClass('badge--danger')
    const table = screen.getByRole('table')
    expect(within(table).getByText('Tentou acessar área sem permissão')).toBeInTheDocument()
    expect(within(table).getByText('Editou dados da escola')).toBeInTheDocument()

    await userEvent.selectOptions(screen.getByLabelText('Resultado'), 'negado')
    expect(screen.queryByText('nome: A → B')).not.toBeInTheDocument()
    expect(screen.getByText('perfil=financeiro')).toBeInTheDocument()

    await userEvent.selectOptions(screen.getByLabelText('Ação'), 'escola.editar')
    await waitFor(() => expect(api.calls.filter((c) => c.path === '/audit').at(-1)!.url.searchParams.get('action')).toBe('escola.editar'))
  })

  // Falsificação do achado do QA RF-001 (TC-08): ação nova no backend sem
  // rótulo aparecia como código cru e ficava fora do filtro "Ação".
  it('toda ação auditada pelo backend tem rótulo e entra no filtro', async () => {
    const { readFileSync } = await import('node:fs')
    const { resolve } = await import('node:path')
    const go = readFileSync(resolve(__dirname, '../../../../../backend/internal/domain/operator/operator.go'), 'utf8')
    const consts = [...go.matchAll(/^\s+Action\w+\s*=\s*"([^"]+)"/gm)].map((m) => m[1])
    expect(consts.length).toBeGreaterThan(30)
    expect(consts.filter((a) => !ACTION_LABELS[a])).toEqual([])
  })

  it('erro da API mostra ErrorState', async () => {
    signIn()
    mockApi({ 'GET /auth/me': operatorFor(), 'GET /operators': { items: [] }, 'GET /audit': new HttpError(500, 'falhou') })
    render('/admin/auditoria')
    expect(await screen.findByText('falhou')).toBeInTheDocument()
  })
})

describe('permissões', () => {
  it('a matriz da tela bate com ROLE_MATRIX', async () => {
    signIn()
    mockApi({ 'GET /auth/me': operatorFor() })
    render('/admin/permissoes')
    await screen.findByRole('table', { name: 'Matriz de permissões' })
    for (const role of Object.keys(ROLE_MATRIX) as Role[]) {
      for (const perm of Object.keys(PERMISSION_LABELS) as Permission[]) {
        expect(screen.getByTestId(`perm-${role}-${perm}`)).toHaveAttribute('data-allowed', String(ROLE_MATRIX[role].includes(perm)))
      }
    }
    expect(screen.getByText(/aplicado no backend/)).toBeInTheDocument()
  })
})

describe('configurações', () => {
  it('altera o limite de uso justo após confirmação', async () => {
    signIn()
    const api = mockApi({
      'GET /auth/me': operatorFor(),
      'GET /fair-use': { period: '2026-12', threshold_micro_usd: 15_000_000 },
      'PUT /fair-use/threshold': { period: '2026-12', threshold_micro_usd: 20_500_000 },
    })
    render('/admin/configuracoes')
    expect(await screen.findByTestId('fair-use-current')).toHaveTextContent('15,00')
    await userEvent.type(screen.getByLabelText(/Novo limite/), '20,5')
    await userEvent.click(screen.getByRole('button', { name: 'Salvar limite' }))
    expect(api.calls.some((c) => c.method === 'PUT')).toBe(false)
    const dialog = screen.getByText('Alterar limite de uso justo', { selector: 'h2' }).closest('dialog') as HTMLElement
    await userEvent.click(within(dialog).getByRole('button', { name: 'Alterar limite' }))
    await waitFor(() => expect(api.calls.find((c) => c.method === 'PUT')?.body).toEqual({ threshold_usd: 20.5 }))
    await waitFor(() => expect(screen.getByTestId('fair-use-current')).toHaveTextContent('20,50'))
    expect(screen.getByText(/Demais configurações críticas/)).toBeInTheDocument()
  })
})
