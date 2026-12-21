import { fireEvent, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { emptyOrgProfile, type Organization } from '@/api/organizations'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { organizationsRoutes } from '../routes'

const org = (over: Partial<Organization> = {}): Organization => ({
  ...emptyOrgProfile(), id: 'org_1', name: 'Rede Alfa', cnpj: '11222333000181', status: 'active', created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z', schools: [{ id: 'sch_1', name: 'Escola Um', status: 'active', students: 120, teachers: 8, linked_at: '2026-01-02' }],
  schools_active: 1, schools_suspended: 0, teachers: 8, students: 120, monthly_cents: 99000, overdue_cents: 0, contract_ends_on: '2027-01-31',
  expiring: false, finance: 'em_dia', ...over,
})

const routes = [{ path: '/', children: organizationsRoutes }]

describe('Organizações (RF-002)', () => {
  it('lista, filtra por status e mostra a mensalidade', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /organizations': { items: [org(), org({ id: 'org_2', name: 'Lead Beta', status: 'prospect', schools: [], monthly_cents: 0 })] } })
    renderRoutes(routes, '/organizacoes')
    expect(await screen.findByText('Rede Alfa')).toBeInTheDocument()
    expect(screen.getByText('R$ 990,00')).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: 'Status' }), { target: { value: 'prospect' } })
    expect(screen.queryByText('Rede Alfa')).not.toBeInTheDocument()
    expect(screen.getByText('Lead Beta')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Nova organização' })).toBeInTheDocument()
  })

  it('Financeiro só consulta: sem "Nova organização" nem "Alterar status"', async () => {
    signIn('financeiro')
    mockApi({ 'GET /auth/me': null, 'GET /organizations': { items: [org()] }, 'GET /organizations/org_1': org() })
    renderRoutes(routes, '/organizacoes')
    await screen.findByText('Rede Alfa')
    expect(screen.queryByRole('button', { name: 'Nova organização' })).not.toBeInTheDocument()
    renderRoutes(routes, '/organizacoes/org_1')
    await screen.findAllByText('Rede Alfa')
    expect(screen.queryByRole('button', { name: 'Alterar status' })).not.toBeInTheDocument()
  })

  it('suspender exige motivo e envia status + motivo', async () => {
    signIn('operacional')
    const api = mockApi({
      'GET /auth/me': null,
      'GET /organizations/org_1': org(),
      'POST /organizations/org_1/status': org({ status: 'suspended' }),
    })
    renderRoutes(routes, '/organizacoes/org_1')
    await userEvent.click(await screen.findByRole('button', { name: 'Alterar status' }))
    fireEvent.change(screen.getByLabelText('Novo status'), { target: { value: 'suspended' } })
    const confirm = screen.getByRole('button', { name: 'Confirmar' })
    expect(confirm).toBeDisabled()
    await userEvent.type(screen.getByLabelText(/Motivo/), 'inadimplência')
    await userEvent.click(confirm)
    const call = api.calls.find((c) => c.path === '/organizations/org_1/status')
    expect(call?.body).toEqual({ status: 'suspended', reason: 'inadimplência' })
    expect(await screen.findByText('Suspensa')).toBeInTheDocument()
  })

  it('erro do servidor aparece com "Tentar de novo"', async () => {
    signIn('operacional')
    mockApi({ 'GET /auth/me': null, 'GET /organizations': new HttpError(500, 'banco fora') })
    renderRoutes(routes, '/organizacoes')
    expect(await screen.findByText('banco fora')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument()
  })
})
