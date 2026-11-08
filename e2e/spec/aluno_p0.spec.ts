import { expect } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi, publishedMaterial } from './screenplay/mock/DidaxApi'

// Aluna das contas mock (factories.ts).
const STU = 'stu_e582edf5eced3b15'

describe('Aluno P0', () => {
  it('P0-1: aluna vê só a própria frequência, nunca a dos colegas @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedClass('cls_9a', '9º ano A', 'usr_ana', [
      { id: STU, name: 'Ana Beatriz' },
      { id: 'stu_pedro', name: 'Pedro Faltoso' },
    ])
    api.seedAttendance('cls_9a', [
      { id: 'att_1', date: '2026-11-05', marks: [{ student_id: STU, present: true }, { student_id: 'stu_pedro', present: false }] },
      { id: 'att_2', date: '2026-11-06', marks: [{ student_id: STU, present: false }, { student_id: 'stu_pedro', present: false }] },
    ])
    await api.install(page)

    await actor.attemptsTo(Authenticate.asStudent())
    await page.goto('/aluno/turmas/cls_9a')
    const tabs = page.getByRole('navigation', { name: 'Seções da turma' })
    await expect(tabs.getByRole('button', { name: 'Uso de IA' })).toHaveCount(0)
    await tabs.getByRole('button', { name: 'Minha frequência' }).click()
    await expect(page.getByTestId('my-attendance-summary')).toHaveText('1 presença(s) e 1 falta(s) em 2 aula(s).')
    const panel = page.locator('.class-panel')
    await expect(panel).not.toContainText('Pedro')
    await expect(panel).not.toContainText('de 2 presentes')
    await expect(panel.getByRole('checkbox')).toHaveCount(0)
  })

  it('P0-2: aluna da 2ª turma de uma prova envia sem erro (sem forçar a 1ª turma) @smoke @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedClass('cls_outra', '9º ano B', 'usr_ana', [{ id: 'stu_x', name: 'Outro' }])
    api.seedClass('cls_9a', '9º ano A', 'usr_ana', [{ id: STU, name: 'Ana Beatriz' }])
    api.seedAssessment({
      id: 'asm_multi', title: 'Prova de frações', subject: 'Matemática', grade: '9º ano',
      class_ids: ['cls_outra', 'cls_9a'], status: 'published', origin: 'manual', rubric: '',
      items: [{ prompt: 'Quanto é 1/2 + 1/2?', type: 'open', points: 10 }],
      created_at: '2026-11-07T12:00:00Z', updated_at: '2026-11-07T12:00:00Z',
    })
    await api.install(page)

    await actor.attemptsTo(Authenticate.asStudent())
    await page.goto('/aluno/avaliacoes/asm_multi')
    await page.locator('textarea.qcard__answer-input').fill('1')
    await page.getByRole('button', { name: 'Enviar prova' }).click()
    await expect(page.getByText('Prova enviada. Aguarde a correção do professor.')).toBeVisible()
    expect(api.submissions).toHaveLength(1)
    expect(api.submissions[0]).toMatchObject({ assessment_id: 'asm_multi', class_id: '' })
  })

  it('P0-3: aluna abre o material publicado a partir de "O que tenho para hoje" @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const material = publishedMaterial('Slides da Revolução Francesa')
    api.seedMaterial(material)
    await api.install(page)

    await actor.attemptsTo(Authenticate.asStudent())
    await page.getByRole('link', { name: /Slides da Revolução Francesa/ }).click()
    await expect(page).toHaveURL(new RegExp(`/aluno/materiais/${material.id}$`))
    await expect(page.getByRole('heading', { name: 'Slides da Revolução Francesa', level: 1 })).toBeVisible()
    await expect(page.getByText('Slides · História · 9º ano')).toBeVisible()
    await expect(page.locator('.student-material__body')).toHaveText('Revolução Francesa')
    await expect(page.locator('.student-material__outline')).toContainText('Introdução')
  })
})
