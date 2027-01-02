import { expect, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi } from './screenplay/mock/DidaxApi'

const SKILL = 'EF06MA03'
const student = (id: string, name: string) => ({
  student_id: id, student_name: name, class_id: 'cls_6a', class_name: '6º ano A', subject: 'Matemática',
  percent: 20, questions: 4, assessments: 2, confidence: 'medium', had_intervention: false,
})

/** O servidor da F-02 em memória: criar a intervenção tira os alunos da lista. */
async function mockPending(page: Page) {
  let open = [student('s1', 'Camila Duarte'), student('s2', 'Diego Fernandes')]
  const created: Record<string, unknown>[] = []
  const json = (body: unknown, status = 200) => ({ status, contentType: 'application/json', body: JSON.stringify(body) })
  await page.route(/\/v1\/interventions(\/|\?|$)/, async (route) => {
    const req = route.request()
    const path = new URL(req.url()).pathname
    if (req.method() === 'POST' && path.endsWith('/interventions')) {
      const body = req.postDataJSON()
      created.push(body)
      open = open.filter((st) => !body.student_ids.includes(st.student_id))
      return route.fulfill(json({ id: 'itv_1', students: body.student_ids.map((id: string) => ({ id })) }, 201))
    }
    if (path.endsWith('/pending/total')) {
      return route.fulfill(json({ state: 'pending', students: open.length, students_conclusive: 6, students_enrolled: 6 }))
    }
    if (path.endsWith('/pending')) {
      return route.fulfill(json({
        state: open.length ? 'pending' : 'clear', students: open.length, students_in_difficulty: 2, students_waiting: 0,
        students_conclusive: 6, students_enrolled: 6, criteria: { difficulty_below: 50 }, can_create: true,
        skills: open.length ? [{ skill_code: SKILL, description: 'Resolver problemas', students: open }] : [],
        classes: open.length ? [{ class_id: 'cls_6a', class_name: '6º ano A', students: open.length }] : [],
        awaiting_evaluation: [], hypotheses: [],
      }))
    }
    return route.fulfill(json({ items: [] }))
  })
  await page.route(/\/v1\/classes(\?|$)/, (route) => route.fulfill(json({
    items: [{ id: 'cls_6a', name: '6º ano A', grade: '6º ano', subjects: ['Matemática'], my_subjects: ['Matemática'], teachers: [] }],
  })))
  return created
}

describe('Alunos com dificuldade sem intervenção (F-02)', () => {
  it('a coordenação vê a pendência, cria a intervenção e o aluno sai da lista @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('celia@escola.didax')
    await api.install(page)
    const created = await mockPending(page)
    await actor.attemptsTo(Authenticate.asCoordinatorSeeded())

    const card = page.getByTestId('pending-interventions')
    await expect(card.locator('.pend__number')).toHaveText('2')
    await card.getByRole('link', { name: 'Ver a lista' }).click()
    await expect(page.getByTestId('pending-summary')).toContainText('2 alunos sem intervenção')

    await page.getByRole('button', { name: `Criar intervenção em ${SKILL} para 6º ano A` }).click()
    const dialog = page.getByTestId('intervention-dialog')
    await expect(dialog.getByRole('checkbox')).toHaveCount(2)
    // Tira o Diego: ele tem de continuar pendente.
    await dialog.getByRole('checkbox', { name: /Diego/ }).uncheck()
    await page.getByRole('button', { name: 'Registrar' }).click()

    await expect(page.getByText(`Intervenção registrada em ${SKILL} para 1 aluno de 6º ano A.`)).toBeVisible()
    await expect(page.getByTestId('pending-summary')).toContainText('1 aluno sem intervenção')
    await expect(page.getByTestId('pending-list')).not.toContainText('Camila Duarte')
    await expect(page.getByTestId('pending-list')).toContainText('Diego Fernandes')
    expect(created).toHaveLength(1)
    expect(created[0]).toMatchObject({ class_id: 'cls_6a', subject: 'Matemática', skill_codes: [SKILL], student_ids: ['s1'] })

    await page.goto('/coordenador')
    await expect(card.locator('.pend__number')).toHaveText('1')
  })

  it('o formulário prende o foco e o devolve ao botão que o abriu @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('celia@escola.didax')
    await api.install(page)
    await mockPending(page)
    await actor.attemptsTo(Authenticate.asCoordinatorSeeded())
    await page.goto('/coordenador/radar/intervencoes/sem-intervencao')

    const button = page.getByRole('button', { name: `Criar intervenção em ${SKILL} para 6º ano A` })
    await button.focus()
    await page.keyboard.press('Enter')
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeFocused()
    // Mais Tabs do que controles: dá a volta sem sair do diálogo.
    for (let i = 0; i < 12; i++) {
      await page.keyboard.press(i < 6 ? 'Shift+Tab' : 'Tab')
      expect(await dialog.evaluate((el) => el.contains(document.activeElement))).toBe(true)
    }
    await page.keyboard.press('Escape')
    await expect(dialog).toHaveCount(0)
    await expect(button).toBeFocused()
  })

  it('sem o Gestão, só o total: nem nomes, nem link, nem lista @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules([])
    api.seedSession('celia@escola.didax')
    await api.install(page)
    await mockPending(page)
    await actor.attemptsTo(Authenticate.asCoordinatorSeeded())

    const card = page.getByTestId('pending-interventions')
    await expect(card.locator('.pend__number')).toHaveText('2')
    await expect(card.getByRole('link')).toHaveCount(0)
    await expect(card).not.toContainText(SKILL)
    await page.goto('/coordenador/radar/intervencoes/sem-intervencao')
    await expect(page.getByRole('heading', { name: 'Recurso fora do plano da escola' })).toBeVisible()
  })
})
