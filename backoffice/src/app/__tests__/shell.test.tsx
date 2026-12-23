import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { routes } from '@/app/routes'
import { mockApi, renderRoutes, signIn } from '@/test/utils'
import { activeArea } from '../navigation'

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

describe('activeArea', () => {
  it('casa pelo início do caminho e não confunde prefixos', () => {
    expect(activeArea('/negocio/contratos')?.label).toBe('Negócio')
    expect(activeArea('/negociox')).toBeUndefined()
    expect(activeArea('/')).toBeUndefined()
  })
})
