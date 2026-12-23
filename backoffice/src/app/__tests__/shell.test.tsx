import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { routes } from '@/app/routes'
import { mockApi, renderRoutes, signIn } from '@/test/utils'
import { activeArea, activeSubTab, activeTab, AREAS } from '../navigation'

function menu() {
  return within(screen.getByRole('complementary', { name: 'Menu principal' }))
}

describe('backoffice', () => {
  it('sem sessão, qualquer rota leva ao login', () => {
    mockApi({})
    renderRoutes(routes, '/negocio')
    expect(screen.getByRole('heading', { name: 'Bem-vindo de volta' })).toBeInTheDocument()
  })

  it('login abre a Operação', async () => {
    mockApi({
      'POST /auth/login': {
        access_token: 'tok',
        expires_at: new Date(Date.now() + 30 * 60_000).toISOString(),
        operator: { id: 'opr_1', email: 'ops@didax.com.br', name: 'Ops', role: 'super_admin', permissions: ['dashboard'] },
      },
    })
    renderRoutes(routes, '/')
    await userEvent.type(screen.getByLabelText(/E-mail/), 'ops@didax.com.br')
    await userEvent.type(screen.getByLabelText(/Senha/), 'segredo')
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    expect(await screen.findByRole('heading', { name: 'Operação' })).toBeInTheDocument()
  })

  it('menu tem só Operação, Negócio e Tecnologia', () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/')
    const links = menu().getAllByRole('link').map((l) => l.textContent)
    expect(links).toEqual(['Operação', 'Negócio', 'Tecnologia'])
    expect(menu().getByRole('link', { name: 'Operação' })).toHaveAttribute('aria-current', 'page')
  })

  it('clicar numa área abre a página dela', async () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/')
    await userEvent.click(menu().getByRole('link', { name: 'Tecnologia' }))
    expect(screen.getByRole('heading', { name: 'Tecnologia' })).toBeInTheDocument()
    expect(menu().getByRole('link', { name: 'Tecnologia' })).toHaveAttribute('aria-current', 'page')
  })
})

describe('abas de Negócio', () => {
  function tabs() {
    return within(screen.getByRole('navigation', { name: 'Abas de Negócio' }))
  }

  it('Negócio abre em Contratos, com as quatro abas na ordem', async () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/negocio')
    expect(tabs().getAllByRole('link').map((l) => l.textContent)).toEqual(['Contratos', 'Financeiro', 'Planos', 'Analytics'])
    expect(await screen.findByText('A aba Contratos das escolas está sendo redesenhada.')).toBeInTheDocument()
    expect(tabs().getByRole('link', { name: 'Contratos' })).toHaveAttribute('aria-current', 'page')
  })

  it('clicar numa aba troca o conteúdo e mantém Negócio ativo no menu', async () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/negocio/contratos')
    await userEvent.click(tabs().getByRole('link', { name: 'Planos' }))
    expect(screen.getByText('A aba Planos está sendo redesenhada.')).toBeInTheDocument()
    expect(tabs().getByRole('link', { name: 'Planos' })).toHaveAttribute('aria-current', 'page')
    expect(menu().getByRole('link', { name: 'Negócio' })).toHaveAttribute('aria-current', 'page')
  })

  it('aba inexistente não finge ser outra', () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/negocio/xyz')
    expect(screen.getByText('Página não encontrada')).toBeInTheDocument()
    expect(tabs().queryByRole('link', { current: 'page' })).not.toBeInTheDocument()
  })

  it('Contratos abre em Contratos das escolas e tem Propostas ao lado', () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/negocio/contratos')
    const sub = within(screen.getByRole('navigation', { name: 'Abas de Contratos' }))
    expect(sub.getAllByRole('link').map((l) => l.textContent)).toEqual(['Contratos das escolas', 'Propostas'])
    expect(sub.getByRole('link', { name: 'Contratos das escolas' })).toHaveAttribute('aria-current', 'page')
    expect(sub.getByRole('link', { name: 'Propostas' })).not.toHaveAttribute('aria-current')
  })

  it('Propostas mantém a aba Contratos ativa em cima', async () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/negocio/contratos')
    const sub = within(screen.getByRole('navigation', { name: 'Abas de Contratos' }))
    await userEvent.click(sub.getByRole('link', { name: 'Propostas' }))
    expect(screen.getByText('A aba Propostas está sendo redesenhada.')).toBeInTheDocument()
    expect(sub.getByRole('link', { name: 'Propostas' })).toHaveAttribute('aria-current', 'page')
    expect(sub.getByRole('link', { name: 'Contratos das escolas' })).not.toHaveAttribute('aria-current')
    expect(tabs().getByRole('link', { name: 'Contratos' })).toHaveAttribute('aria-current', 'page')
  })

  it('sub-aba inexistente mostra "Página não encontrada"', () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/negocio/contratos/xyz')
    expect(screen.getByText('Página não encontrada')).toBeInTheDocument()
  })

  it('Financeiro não tem sub-abas', () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/negocio/financeiro')
    expect(screen.queryByRole('navigation', { name: 'Abas de Financeiro' })).not.toBeInTheDocument()
  })

  it('Operação e Tecnologia continuam sem abas', () => {
    signIn()
    mockApi({})
    renderRoutes(routes, '/tecnologia')
    expect(screen.queryByRole('navigation', { name: /Abas de/ })).not.toBeInTheDocument()
  })
})

describe('activeArea', () => {
  it('activeTab lê o segmento logo depois da área', () => {
    const negocio = AREAS.find((a) => a.label === 'Negócio')!
    expect(activeTab(negocio, '/negocio/financeiro/x')?.label).toBe('Financeiro')
    expect(activeTab(negocio, '/negocio')).toBeUndefined()
    const contratos = activeTab(negocio, '/negocio/contratos')!
    expect(activeSubTab(negocio, contratos, '/negocio/contratos')?.label).toBe('Contratos das escolas')
    expect(activeSubTab(negocio, contratos, '/negocio/contratos/propostas/p1')?.label).toBe('Propostas')
  })

  it('casa pelo início do caminho e não confunde prefixos', () => {
    expect(activeArea('/negocio/contratos')?.label).toBe('Negócio')
    expect(activeArea('/negociox')).toBeUndefined()
    expect(activeArea('/')).toBeUndefined()
  })
})
