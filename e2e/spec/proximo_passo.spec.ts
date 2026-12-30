import { expect, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi } from './screenplay/mock/DidaxApi'

const SKILL = 'EF06MA03'
const json = (body: unknown, status = 200) => ({ status, contentType: 'application/json', body: JSON.stringify(body) })
const student = (id: string, name: string) => ({ student_id: id, student_name: name, class_id: 'cls_6a', class_name: '6º ano A', subject: 'Matemática', percent: 20, questions: 4, assessments: 2, confidence: 'medium' })
const row = (id: string, name: string, step: unknown, over = {}) => ({
  class_id: id, class_name: name, grade: '6º ano', subject: 'Matemática', students: 2, published_in_period: 1, graded_in_period: 1,
  students_waiting: 0, step, others: [], snoozed: [], ...over,
})

/**
 * O servidor da F-03 em memória: uma prova por corrigir e dois alunos com
 * dificuldade. A regra de verdade é testada no backend; aqui, a tela.
 */
async function mockSteps(page: Page) {
  const s = { ungraded: 1, uncovered: true, snoozed: false, created: [] as Record<string, unknown>[] }
  const exam = {
    id: 'asm_1', title: 'Prova de frações', subject: 'Matemática', grade: '6º ano', class_ids: ['cls_6a'], status: 'published', kind: 'prova',
    items: [{ type: 'open', prompt: 'Quanto é 1/2 + 1/4?', points: 10, skill_codes: [SKILL] }],
  }
  const sub = () => ({ id: 'sub_1', assessment_id: 'asm_1', student_id: 's1', student_name: 'Camila Duarte', status: s.ungraded ? 'pending' : 'graded', score: s.ungraded ? undefined : 2, answers: [{ item_index: 0, text: '2/6' }], item_scores: [] })
  await page.route(/\/v1\/next-steps/, async (route) => {
    const req = route.request()
    if (req.method() === 'POST') { s.snoozed = true; return route.fulfill(json({ ...req.postDataJSON(), until: '2027-01-06T12:00:00Z' })) }
    if (req.method() === 'DELETE') { s.snoozed = false; return route.fulfill({ status: 204 }) }
    const intervene = {
      kind: 'intervene', students_total: 2,
      skill: { skill_code: SKILL, description: 'Resolver problemas', students: [student('s1', 'Camila Duarte'), student('s2', 'Diego Fernandes')] },
    }
    const queue: { kind: string }[] = []
    if (s.ungraded) queue.push({ kind: 'correct', ungraded: 1, assessments: [{ id: 'asm_1', title: exam.title, kind: 'prova', ungraded: 1 }] } as never)
    if (s.uncovered && !s.snoozed) queue.push(intervene)
    const later = s.uncovered && s.snoozed ? [{ ...intervene, until: '2027-01-06T12:00:00Z' }] : []
    const first = queue.shift() ?? { kind: later.length ? 'snoozed' : 'clear' }
    return route.fulfill(json({
      period: { id: '2026-4', name: '4º bimestre' }, criteria: { difficulty_below: 50 },
      items: [row('cls_6a', '6º ano A', first, { others: queue, snoozed: later }), row('cls_6b', '6º ano B', { kind: 'clear' })],
    }))
  })
  await page.route(/\/v1\/classes(\?|$)/, (route) => route.fulfill(json({ items: [{ id: 'cls_6a', name: '6º ano A', grade: '6º ano', subjects: ['Matemática'], my_subjects: ['Matemática'] }] })))
  await page.route(/\/v1\/interventions(\?|$)/, (route) => {
    if (route.request().method() !== 'POST') return route.fulfill(json({ items: [] }))
    s.created.push(route.request().postDataJSON())
    s.uncovered = false
    return route.fulfill(json({ id: 'itv_1', students: [{ id: 's1' }, { id: 's2' }] }, 201))
  })
  await page.route(/\/v1\/assessments\/asm_1$/, (route) => route.fulfill(json(exam)))
  await page.route(/\/v1\/assessments\/asm_1\/correction/, (route) => route.fulfill(json({
    counts: { received: 1, students: 1, graded: s.ungraded ? 0 : 1 }, students: [{ student_id: 's1', student_name: 'Camila Duarte', submission_id: 'sub_1', status: sub().status, score: sub().score }],
  })))
  await page.route(/\/v1\/assessments\/asm_1\/scan-batches/, (route) => route.fulfill(json({ items: [] })))
  await page.route(/\/v1\/corrections\/sub_1$/, (route) => route.fulfill(json(sub())))
  await page.route(/\/v1\/corrections\/sub_1\/grade$/, (route) => { s.ungraded = 0; return route.fulfill(json(sub())) })
  return s
}

describe('Próximo passo de cada turma (F-03)', () => {
  it('corrigir a última prova muda o passo da turma; criar a intervenção a deixa em dia @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)
    const state = await mockSteps(page)
    await actor.attemptsTo(Authenticate.asProfessorSeeded())

    const line = page.locator('[data-class="cls_6a"]')
    await expect(line).toHaveAttribute('data-step', 'correct')
    await expect(line.locator('.nxt__step')).toHaveText('1 prova para corrigir')
    // Correção não pode ser adiada; a outra pendência pode.
    await expect(line.getByRole('button', { name: /^Adiar/ })).toHaveCount(0)
    await line.getByRole('button', { name: 'mais 1 pendência em 6º ano A · Matemática' }).click()
    await expect(line.getByRole('list', { name: /Outras pendências/ })).toContainText(`2 alunos com dificuldade em ${SKILL}`)
    // Turma em dia fica recolhida.
    await expect(page.locator('[data-class="cls_6b"]')).toBeHidden()

    await line.getByRole('link', { name: 'Corrigir: 6º ano A · Matemática' }).click()
    await expect(page).toHaveURL(/\/correcoes\/asm_1\?turma=cls_6a$/)
    await page.getByRole('button', { name: 'Abrir', exact: true }).click()
    const dialog = page.getByRole('dialog')
    await dialog.getByRole('spinbutton', { name: 'Pontos da questão 1' }).fill('2')
    await dialog.getByRole('button', { name: 'Salvar correção' }).click()
    await expect(page.getByText('Correção salva.')).toBeVisible()

    await page.goto('/')
    await expect(line.locator('.nxt__step')).toHaveText(`2 alunos com dificuldade em ${SKILL}`)
    await line.getByRole('button', { name: /^Por quê/ }).click()
    await expect(line.getByTestId('next-step-why')).toContainText('Camila Duarte (20%)')

    await line.getByRole('button', { name: 'Criar intervenção: 6º ano A · Matemática' }).click()
    await expect(page.getByTestId('intervention-dialog').getByRole('checkbox', { checked: true })).toHaveCount(2)
    await page.getByRole('button', { name: 'Registrar' }).click()
    await expect(page.getByText('Nada pendente nas suas turmas.')).toBeVisible()
    await expect(page.getByText('Em dia (2)')).toBeVisible()
    expect(state.created).toHaveLength(1)
    expect(state.created[0]).toMatchObject({ class_id: 'cls_6a', subject: 'Matemática', skill_codes: [SKILL], student_ids: ['s1', 's2'] })
  })

  it('adiar tira o passo da frente sem chamar a turma de em dia; desfazer o traz de volta', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)
    const state = await mockSteps(page)
    state.ungraded = 0
    await actor.attemptsTo(Authenticate.asProfessorSeeded())

    const line = page.locator('[data-class="cls_6a"]')
    await line.getByRole('button', { name: /^Adiar 7 dias/ }).click()
    await expect(page.getByText(/adiado até 06\/01\./)).toBeVisible()
    await expect(page.getByTestId('next-steps-snoozed')).toContainText('Adiados (1)')
    await expect(page.getByTestId('next-steps-clear')).toContainText('Em dia (1)')
    await expect(page.getByRole('heading', { name: 'Próximo passo das turmas' })).toBeFocused()
    await page.getByRole('button', { name: 'Desfazer' }).click()
    await expect(line).toHaveAttribute('data-step', 'intervene')
  })

  it('erro no próximo passo não derruba o início, e dá para tentar de novo', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)
    await mockSteps(page)
    let fail = true
    await page.route(/\/v1\/next-steps$/, (route) => (fail ? route.fulfill(json({ error: { code: 'internal', message: 'falhou', retryable: true } }, 500)) : route.fallback()))
    await actor.attemptsTo(Authenticate.asProfessorSeeded())

    const card = page.getByTestId('next-steps')
    await expect(card.getByRole('alert')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Recentes' })).toBeVisible()
    fail = false
    await card.getByRole('button', { name: 'Tentar novamente' }).click()
    await expect(page.locator('[data-class="cls_6a"]')).toBeVisible()
  })
})
