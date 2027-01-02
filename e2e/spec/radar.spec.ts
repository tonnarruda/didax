import { expect, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { Modules } from './screenplay/Modules'
import { DidaxApi } from './screenplay/mock/DidaxApi'

const json = (body: unknown, status = 200) => ({ status, contentType: 'application/json', body: JSON.stringify(body) })
const sections = (page: Page) => page.getByRole('navigation', { name: 'Seções do Radar' }).getByRole('link')

/** Duas questões no servidor em memória; `drop` derruba o próximo envio. */
async function mockActivity(page: Page) {
  const questions = [
    { id: 'q1', prompt: 'Quanto é 12 ÷ 3?', choices: ['3', '4', '5', '6'] },
    { id: 'q2', prompt: 'Quanto é 3 × 4?', choices: ['7', '9', '12', '16'] },
  ]
  const server = { answers: [] as { question_id: string; choice: number }[], drop: false }
  const view = () => {
    const n = server.answers.length
    const q = questions[n]
    return { id: 'inv_1', subject: 'Matemática', teacher: 'Prof. Ana', status: q ? 'open' : 'finished', answered: n, max: 2, ...(q ? { question: { ...q, number: n + 1 } } : {}) }
  }
  await page.route(/\/v1\/my-activities(\/|\?|$)/, async (route) => {
    const req = route.request()
    const path = new URL(req.url()).pathname
    if (path.endsWith('/answers')) {
      if (server.drop) {
        server.drop = false
        return route.abort('connectionfailed')
      }
      server.answers.push(req.postDataJSON())
      return route.fulfill(json(view()))
    }
    return route.fulfill(json(path.endsWith('/my-activities') ? { items: [view()] } : view()))
  })
  return server
}

describe('Radar: um módulo no lugar de Gestão, Diagnóstico e Intervenções', () => {
  it('professor: um item no menu, cinco seções, e os endereços antigos com os filtros @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessorSeeded(), Modules.seesMenuItem('Radar'), Modules.clicksMenuItem('Radar'))

    await expect(page.getByRole('heading', { level: 1, name: 'Radar pedagógico' })).toBeVisible()
    await expect(sections(page)).toHaveText(['Visão geral', 'Diagnóstico', 'Investigações', 'Intervenções', 'Evolução histórica'])
    for (const [from, to] of [
      ['/diagnostico?turma=cls_6a&habilidade=EF06MA03', '/radar/diagnostico?turma=cls_6a&habilidade=EF06MA03'],
      ['/intervencoes', '/radar/intervencoes'],
      ['/intervencoes/sem-intervencao', '/radar/intervencoes/sem-intervencao'],
      ['/intervencoes/itv_1', '/radar/intervencoes/itv_1'],
    ]) {
      await page.goto(from)
      await expect.poll(() => new URL(page.url()).pathname + new URL(page.url()).search, { message: from }).toBe(to)
    }
  })

  it('coordenação: Gestão virou a Visão geral do Radar @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('celia@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asCoordinatorSeeded(), Modules.seesMenuItem('Radar'), Modules.doesNotSeeMenuItem('Gestão'))
    await page.goto('/coordenador/gestao')
    await expect(page).toHaveURL(/\/coordenador\/radar$/)
    await expect(sections(page)).toHaveText(['Visão geral', 'Diagnóstico', 'Investigações', 'Intervenções', 'Evolução histórica'])
  })

  it('coordenação de escola só com o Core: Radar abre só a Visão geral @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules([])
    api.seedSession('celia@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asCoordinatorSeeded(), Modules.seesMenuItem('Radar'))
    await page.goto('/coordenador/radar')
    await expect(page.getByRole('heading', { level: 1, name: 'Radar pedagógico' })).toBeVisible()
    await actor.attemptsTo(Modules.opensOutOfPlan('/coordenador/radar/diagnostico'), Modules.opensOutOfPlan('/coordenador/radar/investigacoes'))
  })

  it('aluno: faz a atividade pelo teclado, a conexão cai e a resposta não se perde nem duplica @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana.beatriz@aluno.didax')
    await api.install(page)
    const server = await mockActivity(page)
    await actor.attemptsTo(Authenticate.asStudentSeeded(), Modules.doesNotSeeMenuItem('Radar'))

    await page.getByTestId('my-activities').getByRole('link', { name: 'Começar a atividade de Matemática' }).click()
    const activity = page.getByTestId('activity')
    await expect(activity).toContainText('Questão 1 de até 2')
    await expect(page.getByRole('button', { name: 'Responder' })).toBeDisabled()

    server.drop = true
    await page.getByRole('radio', { name: /3$/ }).focus()
    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('Enter')
    await expect(activity.getByRole('alert')).toBeVisible()
    await expect(page.getByRole('radio', { name: 'B) 4' })).toBeChecked()

    await page.getByRole('button', { name: 'Responder' }).click()
    await expect(activity).toContainText('Questão 2 de até 2')
    await expect(page.getByRole('heading', { name: 'Quanto é 3 × 4?' })).toBeFocused()
    await expect(page.getByRole('radio', { checked: true })).toHaveCount(0)
    await page.getByRole('radio', { name: 'A) 7' }).check()
    await page.getByRole('button', { name: 'Responder' }).click()

    // Errou a segunda: a tela agradece sem dizer acerto, habilidade nem conclusão.
    const done = page.getByTestId('activity-done')
    await expect(done).toContainText('Pronto, você terminou!')
    await expect(done).not.toContainText(/acert|err|dificuldade|EF\d{2}/i)
    expect(server.answers).toEqual([{ question_id: 'q1', choice: 1 }, { question_id: 'q2', choice: 0 }])
  })

  it('aluno de escola sem o Radar: atividade fora do plano', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules([])
    api.seedSession('ana.beatriz@aluno.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asStudentSeeded(), Modules.opensOutOfPlan('/aluno/atividades/inv_1'))
  })
})
