import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { SkillLink } from '@/api/pedagogy'
import { HttpError, mockApi, renderRoutes, signIn } from '@/test/utils'
import { pedagogyRoutes } from '../routes'

const routes = [{ path: '/', children: pedagogyRoutes }]
const link = (over: Partial<SkillLink>): SkillLink => ({
  id: 'lnk_1', skill: 'EF06MA03', skill_description: 'Resolver problemas com as quatro operações', requires: 'EF05MA08', requires_description: 'Multiplicação e divisão',
  type: 'prerequisite', justification: 'Divisão usa multiplicação.', status: 'suggested', origin: 'seed', version: 1, ...over,
})
const items = [link({}), link({ id: 'lnk_2', skill: 'EF07MA04', status: 'approved', reviewed_by: 'ana', reviewed_at: '2026-12-29T12:00:00Z' })]
const base = { 'GET /auth/me': null, 'GET /skill-links': { items } }

describe('Pré-requisitos BNCC (Radar)', () => {
  it('abre no que falta revisar e aprova com o tipo e a justificativa editados', async () => {
    signIn('operacional')
    const api = mockApi({ ...base, 'POST /skill-links/lnk_1/review': link({ status: 'approved' }) })
    renderRoutes(routes, '/pre-requisitos')
    expect(await screen.findByText('EF06MA03')).toBeInTheDocument()
    expect(screen.queryByText('EF07MA04')).not.toBeInTheDocument()
    expect(screen.getByTestId('links-summary')).toHaveTextContent('1 aprovada · 1 a revisar · 0 recusadas')
    await userEvent.click(screen.getByRole('button', { name: 'Revisar EF06MA03 e EF05MA08' }))
    const dialog = within(screen.getByRole('dialog'))
    const why = dialog.getByLabelText('Justificativa')
    await userEvent.clear(why)
    expect(dialog.getByRole('button', { name: 'Aprovar' })).toBeDisabled()
    await userEvent.type(why, 'Precisa dividir.')
    await userEvent.click(dialog.getByRole('button', { name: 'Aprovar' }))
    expect(await screen.findByText('Ligação aprovada.')).toBeInTheDocument()
    expect(api.calls.find((c) => c.method === 'POST')?.body).toEqual({ status: 'approved', type: 'prerequisite', justification: 'Precisa dividir.' })
  })

  it('perfil só de leitura vê, mas não decide', async () => {
    signIn('financeiro')
    mockApi(base)
    renderRoutes(routes, '/pre-requisitos')
    await userEvent.click(await screen.findByRole('button', { name: 'Ver EF06MA03 e EF05MA08' }))
    expect(screen.queryByRole('button', { name: 'Aprovar' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Nova ligação' })).not.toBeInTheDocument()
  })

  it('a IA só é chamada com uma habilidade que existe; a recusa do servidor aparece', async () => {
    signIn('super_admin')
    const api = mockApi({
      ...base,
      'GET /skill-links/skills': (url: URL) => ({ items: url.searchParams.get('q') === 'EF06MA03' ? [{ code: 'EF06MA03', description: 'Quatro operações' }] : [] }),
      'POST /skill-links/suggest': new HttpError(503, 'IA indisponível'),
    })
    renderRoutes(routes, '/pre-requisitos')
    await userEvent.click(await screen.findByRole('button', { name: 'Pedir sugestão à IA' }))
    const dialog = within(screen.getByRole('dialog'))
    const field = dialog.getByLabelText(/Habilidade/)
    await userEvent.type(field, 'ef06ma99')
    expect(await dialog.findByText('Habilidade não encontrada na BNCC.')).toBeInTheDocument()
    expect(dialog.getByRole('button', { name: 'Pedir sugestão' })).toBeDisabled()
    await userEvent.clear(field)
    await userEvent.type(field, 'ef06ma03')
    expect(await dialog.findByText('Quatro operações')).toBeInTheDocument()
    await userEvent.click(dialog.getByRole('button', { name: 'Pedir sugestão' }))
    expect(await dialog.findByRole('alert')).toBeInTheDocument()
    expect(api.calls.filter((c) => c.method === 'POST')).toHaveLength(1)
  })
})
